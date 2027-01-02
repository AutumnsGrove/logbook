package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The hosted copy's Worker (docs/HOSTED.md) lives in worker/ with its own packages.
const workerDir = "worker"

func workerInstall(ctx context.Context) error {
	return sh(ctx, workerDir, "pnpm", "install", "--frozen-lockfile")
}

// workerCheck is the Worker's typecheck and tests. The tests need no web build.
func workerCheck(ctx context.Context) error {
	if err := workerInstall(ctx); err != nil {
		return err
	}
	for _, script := range []string{"check", "test"} {
		if err := sh(ctx, workerDir, "pnpm", "run", script); err != nil {
			return err
		}
	}
	return nil
}

// workerDryRun bundles the Worker as a deploy would, without an account. It needs web/build.
func workerDryRun(ctx context.Context) error {
	if err := workerInstall(ctx); err != nil {
		return err
	}
	return sh(ctx, workerDir, "pnpm", "run", "dry-run")
}

// deployConfig fills the placeholders of wrangler.jsonc, so that no real name, id or hostname is
// ever in the repo. Each value is quoted as JSON, and each placeholder must be there exactly once.
func deployConfig(config string, env func(string) string, version string) (string, error) {
	var missing []string
	value := func(key string) string {
		v := strings.TrimSpace(env(key))
		if v == "" {
			missing = append(missing, key)
		}
		return quoted(v)
	}
	swaps := [][2]string{
		{`"name": "logbook-hosted"`, `"name": ` + value("LOGBOOK_WORKER_NAME")},
		{`"database_name": "logbook-hosted"`, `"database_name": ` + value("LOGBOOK_D1_NAME")},
		{`"database_id": "00000000-0000-0000-0000-000000000000"`, `"database_id": ` + value("LOGBOOK_D1_ID")},
		{
			`"workers_dev": false,`,
			`"workers_dev": false,` + "\n  " + `"routes": [{ "pattern": ` + value("LOGBOOK_HOSTNAME") + `, "custom_domain": true }],`,
		},
		{`"bucket_name": "logbook-hosted-backups"`, `"bucket_name": ` + value("LOGBOOK_R2_BUCKET")},
		{`"VERSION": "dev"`, `"VERSION": ` + quoted(version)},
	}
	if len(missing) > 0 {
		return "", fmt.Errorf("set these first (docs/HOSTED-SETUP.md): %s", strings.Join(missing, ", "))
	}
	for _, s := range swaps {
		if n := strings.Count(config, s[0]); n != 1 {
			return "", fmt.Errorf("wrangler.jsonc has %q %d times, want once", s[0], n)
		}
		config = strings.Replace(config, s[0], s[1], 1)
	}
	return config, nil
}

// quoted is s as a JSON string. Marshalling a string cannot fail.
func quoted(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// workerDeployConfig writes worker/wrangler.deploy.jsonc, which git ignores, for the deploy workflow.
func workerDeployConfig(ctx context.Context) error {
	body, err := os.ReadFile(filepath.Join(workerDir, "wrangler.jsonc"))
	if err != nil {
		return fmt.Errorf("read the Worker config: %w", err)
	}
	version, err := buildVersion(ctx)
	if err != nil {
		return err
	}
	out, err := deployConfig(string(body), os.Getenv, version)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(workerDir, "wrangler.deploy.jsonc"), []byte(out), 0o600); err != nil { //nolint:gosec // a fixed path inside the repo
		return fmt.Errorf("write the deploy config: %w", err)
	}
	return nil
}
