// Command task runs the repo's chores on Linux, Windows and macOS: go run ./tools/task <command>.
// It is the one definition of each check. The Makefile and the git hook only call it.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/AutumnsGrove/logbook/internal/store"
)

const (
	gofumpt     = "mvdan.cc/gofumpt@v0.12.0"
	staticcheck = "honnef.co/go/tools/cmd/staticcheck@v0.8.2"
	govulncheck = "golang.org/x/vuln/cmd/govulncheck@v1.9.0"

	embedDir = "internal/webui/dist"
	devData  = "data-dev"
	devAPI   = "127.0.0.1:18906"
	devUI    = "http://localhost:5180"
)

var goPackages = []string{"./cmd/...", "./internal/...", "./tools/..."}

const usage = `usage: go run ./tools/task <command>

  setup        set the git hook, install web packages, report missing tools
  check        everything CI requires
  check-fast   what the pre-commit hook runs
  e2e          browser tests with accessibility checks (needs Playwright browsers)
  e2e-hosted   the same journeys against the hosted copy's Worker
  dev          run the app locally with throwaway data [--from <snapshot.db>] [--no-open]
  build        build the web app and the binary into bin/
  fmt          format Go and web files
  fmt-check, vet, test, lint, vuln, web-check, web, guard, watcher-test, backup-test
  worker-check, worker-dry-run, worker-deploy-config (the hosted copy, docs/HOSTED.md)`

type step func(context.Context) error

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "task:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	cmd := ""
	if len(args) > 0 {
		cmd = args[0]
	}
	if err := chdirRoot(); err != nil {
		return err
	}
	if cmd == "dev" {
		return dev(ctx, args[1:])
	}
	steps, err := stepsFor(cmd)
	if err != nil {
		return err
	}
	for _, s := range steps {
		if err := s(ctx); err != nil {
			return err
		}
	}
	return nil
}

func stepsFor(cmd string) ([]step, error) {
	fast := []step{fmtCheck, vet, test, webCheck, workerCheck, guard, watcherTest, backupTest}
	all := map[string][]step{
		"setup":      {setup},
		"check":      append(append([]step{}, fast...), lint, vuln, build, workerDryRun),
		"check-fast": fast,
		"fmt":        {format},
		"fmt-check":  {fmtCheck},
		"vet":        {vet},
		"test":       {test},
		"lint":       {lint},
		"vuln":       {vuln},
		"web-check":  {webCheck},
		"web":        {web},
		// The hosted copy's Worker, and the config its deploy workflow writes.
		"worker-check":         {workerCheck},
		"worker-dry-run":       {workerDryRun},
		"worker-deploy-config": {workerDeployConfig},
		"guard":                {guard},
		"watcher-test":         {watcherTest},
		"backup-test":          {backupTest},
		"build":                {build},
		"e2e":                  {build, e2e},
		"e2e-hosted":           {web, workerInstall, e2eHosted},
	}
	steps, ok := all[cmd]
	if !ok {
		return nil, fmt.Errorf("unknown command %q\n%s", cmd, usage)
	}
	return steps, nil
}

// chdirRoot moves to the folder holding go.mod, so the command works from anywhere in the repo.
func chdirRoot() error {
	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("find working directory: %w", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return os.Chdir(dir)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return errors.New("run this inside the repository: no go.mod found")
		}
		dir = parent
	}
}

// command prepares a program run in dir with the terminal attached.
func command(ctx context.Context, dir, name string, args ...string) *exec.Cmd {
	c := exec.CommandContext(ctx, name, args...) //nolint:gosec // names are constants in this file
	c.Dir, c.Stdout, c.Stderr = dir, os.Stdout, os.Stderr
	return c
}

func sh(ctx context.Context, dir, name string, args ...string) error {
	fmt.Println("$", name, strings.Join(args, " "))
	if err := command(ctx, dir, name, args...).Run(); err != nil {
		return fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return nil
}

func goRun(ctx context.Context, args ...string) error { return sh(ctx, "", "go", args...) }

func pnpm(ctx context.Context, args ...string) error { return sh(ctx, "web", "pnpm", args...) }

func install(ctx context.Context) error { return pnpm(ctx, "install", "--frozen-lockfile") }

func format(ctx context.Context) error {
	if err := goRun(ctx, "run", gofumpt, "-w", "cmd", "internal", "tools"); err != nil {
		return err
	}
	return pnpm(ctx, "run", "format")
}

func fmtCheck(ctx context.Context) error {
	c := command(ctx, "", "go", "run", gofumpt, "-l", "cmd", "internal", "tools")
	c.Stdout = nil
	out, err := c.Output()
	if err != nil {
		return fmt.Errorf("gofumpt: %w", err)
	}
	if files := strings.TrimSpace(string(out)); files != "" {
		return fmt.Errorf("not gofumpt-clean, run `go run ./tools/task fmt`:\n%s", files)
	}
	return nil
}

func vet(ctx context.Context) error { return goRun(ctx, append([]string{"vet"}, goPackages...)...) }

// test runs with the race detector, which needs a C compiler. Windows often has none.
func test(ctx context.Context) error {
	args := []string{"test", "-shuffle=on", "-count=1"}
	_, noCC := exec.LookPath("gcc")
	if runtime.GOOS == "windows" && noCC != nil {
		fmt.Println("note: no gcc found, so tests run without -race. CI runs them with it.")
	} else {
		args = append(args, "-race")
	}
	c := command(ctx, "", "go", append(args, goPackages...)...)
	c.Env = append(os.Environ(), "CGO_ENABLED=1")
	fmt.Println("$ go", strings.Join(c.Args[1:], " "))
	if err := c.Run(); err != nil {
		return fmt.Errorf("go test: %w", err)
	}
	return nil
}

func lint(ctx context.Context) error {
	if err := goRun(ctx, append([]string{"run", staticcheck}, goPackages...)...); err != nil {
		return err
	}
	return sh(ctx, "", "golangci-lint", append([]string{"run"}, goPackages...)...)
}

func vuln(ctx context.Context) error {
	return goRun(ctx, append([]string{"run", govulncheck}, goPackages...)...)
}

func webCheck(ctx context.Context) error {
	if err := install(ctx); err != nil {
		return err
	}
	for _, script := range []string{"check", "lint", "format:check", "test:unit"} {
		if err := pnpm(ctx, "run", script); err != nil {
			return err
		}
	}
	return nil
}

func web(ctx context.Context) error {
	if err := install(ctx); err != nil {
		return err
	}
	if err := pnpm(ctx, "run", "build"); err != nil {
		return err
	}
	return copyDist("web/build", embedDir)
}

// copyDist replaces the embedded app with a fresh build, keeping the placeholder go:embed needs.
func copyDist(from, to string) error {
	if _, err := os.Stat(from); err != nil {
		return fmt.Errorf("no web build at %s: %w", from, err)
	}
	if err := os.RemoveAll(to); err != nil {
		return fmt.Errorf("clear %s: %w", to, err)
	}
	if err := os.CopyFS(to, os.DirFS(from)); err != nil {
		return fmt.Errorf("copy the web build: %w", err)
	}
	if err := os.WriteFile(filepath.Join(to, ".gitkeep"), nil, 0o600); err != nil {
		return fmt.Errorf("write placeholder: %w", err)
	}
	return nil
}

func exe(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func gitOutput(ctx context.Context, args ...string) (string, error) {
	c := command(ctx, "", "git", args...)
	c.Stdout = nil
	out, err := c.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}

// buildVersion names a build by its commit count and short sha, such as r105.b27bd72.
func buildVersion(ctx context.Context) (string, error) {
	count, err := gitOutput(ctx, "rev-list", "--count", "HEAD")
	if err != nil {
		return "", err
	}
	sha, err := gitOutput(ctx, "rev-parse", "--short", "HEAD")
	if err != nil {
		return "", err
	}
	return "r" + count + "." + sha, nil
}

func build(ctx context.Context) error {
	if err := web(ctx); err != nil {
		return err
	}
	version, err := buildVersion(ctx)
	if err != nil {
		return err
	}
	ldflags := "-s -w -X github.com/AutumnsGrove/logbook/internal/version.Version=" + version
	c := command(ctx, "", "go", "build", "-trimpath", "-buildvcs=false", "-ldflags", ldflags,
		"-o", filepath.Join("bin", exe("logbook")), "./cmd/logbook")
	c.Env = append(os.Environ(), "CGO_ENABLED=0")
	fmt.Println("$ go build ./cmd/logbook")
	if err := c.Run(); err != nil {
		return fmt.Errorf("go build: %w", err)
	}
	return nil
}

// e2e drives the built binary in a browser.
func e2e(ctx context.Context) error { return pnpm(ctx, "run", "test:e2e") }

func e2eHosted(ctx context.Context) error { return pnpm(ctx, "run", "test:e2e:hosted") }

// guard runs the repo's own rules, which live as tests.
func guard(ctx context.Context) error {
	return goRun(ctx, "test", "-count=1", "./internal/invariants")
}

// watcherTest covers the update script for this system: each one only ever runs on its own.
func watcherTest(ctx context.Context) error {
	switch runtime.GOOS {
	case "linux":
		return sh(ctx, "", "bash", "deploy/watcher/test.sh")
	case "windows":
		// The PowerShell that ships with Windows 11, which is what Task Scheduler runs.
		return sh(ctx, "", "powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "deploy/windows/test.ps1")
	default:
		fmt.Println("note: no update watcher to test on", runtime.GOOS)
		return nil
	}
}

// backupTest runs the nightly backup script's tests against fakes. It needs bash, so Windows skips it.
func backupTest(ctx context.Context) error {
	if runtime.GOOS == "windows" {
		fmt.Println("note: skipping the backup script test on windows (it needs bash)")
		return nil
	}
	return sh(ctx, "", "bash", "deploy/backup/test.sh")
}

func setup(ctx context.Context) error {
	var missing []string
	for _, tool := range []string{"git", "go", "node", "pnpm", "gh", "golangci-lint"} {
		if _, err := exec.LookPath(tool); err != nil {
			missing = append(missing, tool)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("install these first (docs/GETTING-STARTED.md): %s", strings.Join(missing, ", "))
	}
	if err := sh(ctx, "", "git", "config", "core.hooksPath", ".githooks"); err != nil {
		return err
	}
	for _, key := range []string{"user.name", "user.email"} {
		if v, err := gitOutput(ctx, "config", key); err != nil || v == "" {
			return fmt.Errorf("git %s is not set: see docs/GETTING-STARTED.md", key)
		}
	}
	if err := install(ctx); err != nil {
		return err
	}
	return workerInstall(ctx)
}

// seedDevData copies a snapshot over the dev database. It never opens the source, so a build with
// unmerged migrations cannot touch real data.
func seedDevData(from, to string) error {
	if _, err := os.Stat(from + "-wal"); err == nil { //nolint:gosec // the operator's own dev folder
		return fmt.Errorf("%s has a -wal file beside it: take a snapshot (logbook snapshot) and use that", from)
	}
	body, err := os.ReadFile(from) //nolint:gosec // a path the operator typed
	if err != nil {
		return fmt.Errorf("read snapshot: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		return fmt.Errorf("make dev data folder: %w", err)
	}
	for _, stale := range []string{to + "-wal", to + "-shm"} {
		if err := os.Remove(stale); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("clear %s: %w", stale, err)
		}
	}
	if err := os.WriteFile(to, body, 0o600); err != nil { //nolint:gosec // the operator's own dev folder
		return fmt.Errorf("write dev database: %w", err)
	}
	return nil
}

// sampleTodos, sampleHabits and the rest are stand-ins with the shape of real things
// (mockups/2026-12-30/NOTES.md). dueIn is days from today; nil means no date.
var sampleTodos = []struct {
	title  string
	dueIn  *int
	weight int
	pinned bool
	done   bool
}{
	{"Post the parcel", in(-2), 3, true, false},
	{"Ring the dentist", in(0), 2, false, false},
	{"Call the plumber", in(0), 2, false, false},
	{"Renew the car registration", in(15), 3, false, false},
	{"Sort the photo box", nil, 1, false, false},
	{"Buy the stamps", nil, 1, false, true},
	{"Order the new filters", nil, 1, false, true},
}

func in(days int) *int { return &days }

var sampleHabits = []struct {
	title   string
	perWeek int
	daysAgo []int
}{
	{"Drink water", 7, []int{2, 1, 0}},
	{"Brush teeth", 7, []int{1}},
	{"Stretch", 5, []int{2}},
}

var sampleLastDones = []struct {
	title     string
	usualDays int
	daysAgo   int
}{
	{"Water the plants", 5, 6},
	{"Change the bed sheets", 14, 9},
	{"Descale the kettle", 60, 41},
}

var sampleGoals = []struct {
	goal    store.NewGoal
	entries []struct {
		title   string
		daysAgo int
	}
}{
	{
		goal: store.NewGoal{Kind: "yearly", Title: "Bake more bread", Loop: []string{"Try a new loaf", "Bake it again"}},
		entries: []struct {
			title   string
			daysAgo int
		}{{"Tried a new recipe", 40}, {"Kneaded for 15 minutes", 9}, {"Try a new loaf", 2}},
	},
	{goal: store.NewGoal{Kind: "yearly", Title: "Read 12 books"}},
	{goal: store.NewGoal{Kind: "project", Title: "garden plans", Steps: []string{"Build the beds", "Pick the seeds"}}},
}

var sampleMoods = []struct {
	daysAgo int
	value   float64
}{{22, 2.5}, {16, 3.5}, {9, 3}, {4, 4.5}, {1, 4}}

// seedDev puts synthetic rows in the dev database the first time, so a fresh dev stack has something
// to show. A table that already has a row is left alone.
func seedDev(ctx context.Context, path string) error {
	s, err := store.Open(ctx, path)
	if err != nil {
		return err
	}
	defer func() { _ = s.Close() }()
	now := time.Now().UTC()
	day := func(ago int) string { return now.AddDate(0, 0, -ago).Format("2006-01-02") }
	for _, seed := range []func() error{
		func() error { return seedTodos(ctx, s, day) },
		func() error { return seedHabits(ctx, s, day) },
		func() error { return seedLastDones(ctx, s, day) },
		func() error { return seedGoals(ctx, s, now.Year(), day) },
		func() error { return seedMoods(ctx, s, day) },
	} {
		if err := seed(); err != nil {
			return err
		}
	}
	return nil
}

func seedTodos(ctx context.Context, s *store.Store, day func(int) string) error {
	todos, err := s.Todos(ctx)
	if err != nil || len(todos) > 0 {
		return err
	}
	for _, sample := range sampleTodos {
		fields := store.TodoFields{Title: &sample.title, Weight: &sample.weight, Pinned: &sample.pinned}
		if sample.dueIn != nil {
			due := day(-*sample.dueIn)
			fields.DueOn = &due
		}
		todo, err := s.CreateTodo(ctx, fields)
		if err != nil {
			return err
		}
		if sample.done {
			if _, err := s.SetDone(ctx, todo.ID, true); err != nil {
				return err
			}
		}
	}
	return nil
}

func seedHabits(ctx context.Context, s *store.Store, day func(int) string) error {
	habits, err := s.Habits(ctx)
	if err != nil || len(habits) > 0 {
		return err
	}
	for _, sample := range sampleHabits {
		habit, err := s.AddHabit(ctx, sample.title, sample.perWeek)
		if err != nil {
			return err
		}
		for _, ago := range sample.daysAgo {
			if _, err := s.SetHabitDay(ctx, habit.ID, day(ago), true); err != nil {
				return err
			}
		}
	}
	return nil
}

func seedLastDones(ctx context.Context, s *store.Store, day func(int) string) error {
	items, err := s.LastDones(ctx)
	if err != nil || len(items) > 0 {
		return err
	}
	for _, sample := range sampleLastDones {
		item, err := s.AddLastDone(ctx, sample.title, sample.usualDays)
		if err != nil {
			return err
		}
		if _, err := s.SetLastDoneDay(ctx, item.ID, day(sample.daysAgo), true); err != nil {
			return err
		}
	}
	return nil
}

func seedGoals(ctx context.Context, s *store.Store, year int, day func(int) string) error {
	goals, err := s.Goals(ctx)
	if err != nil || len(goals) > 0 {
		return err
	}
	for _, sample := range sampleGoals {
		in := sample.goal
		if in.Kind == "yearly" {
			in.Year = year
		}
		goal, err := s.AddGoal(ctx, in)
		if err != nil {
			return err
		}
		for _, entry := range sample.entries {
			if _, err := s.AddEntry(ctx, goal.ID, entry.title, day(entry.daysAgo)); err != nil {
				return err
			}
		}
	}
	return nil
}

func seedMoods(ctx context.Context, s *store.Store, day func(int) string) error {
	moods, err := s.Moods(ctx, "0001-01-01", "9999-12-31")
	if err != nil || len(moods) > 0 {
		return err
	}
	for _, sample := range sampleMoods {
		if _, err := s.AddMood(ctx, day(sample.daysAgo), sample.value); err != nil {
			return err
		}
	}
	return nil
}

// dev runs the Go server and the Vite dev server together until interrupted.
func dev(ctx context.Context, args []string) error {
	from, open := "", true
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--no-open":
			open = false
		case args[i] == "--from" && i+1 < len(args):
			i++
			from = args[i]
		default:
			return fmt.Errorf("unknown dev option %q\n%s", args[i], usage)
		}
	}
	devDB := filepath.Join(devData, "logbook.db")
	if from != "" {
		if err := seedDevData(from, devDB); err != nil {
			return err
		}
	}
	if err := seedDev(ctx, devDB); err != nil {
		return err
	}
	if err := install(ctx); err != nil {
		return err
	}
	bin := filepath.Join("bin", exe("logbook-dev"))
	if err := goRun(ctx, "build", "-o", bin, "./cmd/logbook"); err != nil {
		return err
	}
	abs, err := filepath.Abs(bin)
	if err != nil {
		return fmt.Errorf("find %s: %w", bin, err)
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	api := command(ctx, "", abs)
	api.Env = append(os.Environ(),
		"LOGBOOK_ADDR="+devAPI,
		"LOGBOOK_DATA_DIR="+devData,
		"LOGBOOK_UPDATE_DIR="+filepath.Join(devData, "update-signal"))
	// node runs Vite directly: a pnpm wrapper would leave it running on Windows after Ctrl-C.
	ui := command(ctx, "web", "node", filepath.Join("node_modules", "vite", "bin", "vite.js"), "dev")

	exited := make(chan error, 2)
	for _, c := range []*exec.Cmd{api, ui} {
		c.WaitDelay = 5 * time.Second
		if err := c.Start(); err != nil {
			return fmt.Errorf("start %s: %w", c.Path, err)
		}
		go func() { exited <- c.Wait() }()
	}
	go func() {
		if !waitFor(ctx, devUI) {
			return
		}
		fmt.Println("\nready:", devUI, "(data in "+devData+")")
		if open {
			if err := openBrowser(ctx, devUI); err != nil {
				fmt.Println("open the address yourself:", err)
			}
		}
	}()

	select {
	case <-ctx.Done():
		<-exited //nolint:errcheck // stopping on purpose, so the exit error is expected
		<-exited //nolint:errcheck // stopping on purpose, so the exit error is expected
		return nil
	case err := <-exited:
		cancel()
		<-exited //nolint:errcheck // stopping on purpose, so the exit error is expected
		return fmt.Errorf("a dev server stopped: %w", err)
	}
}

// waitFor polls until url answers or ctx ends.
func waitFor(ctx context.Context, url string) bool {
	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return false
		}
		if res, err := http.DefaultClient.Do(req); err == nil {
			_ = res.Body.Close()
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-tick.C:
		}
	}
}

func openBrowser(ctx context.Context, url string) error {
	name, args := "xdg-open", []string{url}
	switch runtime.GOOS {
	case "windows":
		name, args = "rundll32", []string{"url.dll,FileProtocolHandler", url}
	case "darwin":
		name = "open"
	}
	return sh(ctx, "", name, args...)
}
