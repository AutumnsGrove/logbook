package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AutumnsGrove/logbook/internal/config"
)

func from(m map[string]string) (config.Config, error) {
	return config.From(func(k string) string { return m[k] })
}

func TestDefaults(t *testing.T) {
	c, err := from(nil)
	if err != nil || c.Addr != "127.0.0.1:8906" || len(c.FrameOrigins) != 0 {
		t.Fatalf("got %+v %v", c, err)
	}
}

func TestLists(t *testing.T) {
	c, err := from(map[string]string{
		"LOGBOOK_ALLOWED_HOSTS": " Box.ts.net , ",
		"LOGBOOK_FRAME_ORIGINS": "https://box.ts.net:8903",
	})
	if err != nil || len(c.AllowedHosts) != 1 || c.AllowedHosts[0] != "box.ts.net" || len(c.FrameOrigins) != 1 {
		t.Fatalf("got %+v %v", c, err)
	}
}

func TestVAPIDKey(t *testing.T) {
	if c, err := from(nil); err != nil || c.VAPIDKey != "" {
		t.Fatalf("default key %q, %v", c.VAPIDKey, err)
	}
	c, err := from(map[string]string{"LOGBOOK_VAPID_KEY": " abc "})
	if err != nil || c.VAPIDKey != "abc" {
		t.Fatalf("got %q, %v", c.VAPIDKey, err)
	}
}

func TestRefuses(t *testing.T) {
	for name, m := range map[string]map[string]string{
		"all interfaces":  {"LOGBOOK_ADDR": "0.0.0.0:1"},
		"empty host":      {"LOGBOOK_ADDR": ":1"},
		"not an address":  {"LOGBOOK_ADDR": "nonsense"},
		"wildcard origin": {"LOGBOOK_FRAME_ORIGINS": "https://*.ts.net"},
		"header trick":    {"LOGBOOK_FRAME_ORIGINS": "https://a; script-src *"},
		"plain http":      {"LOGBOOK_FRAME_ORIGINS": "http://box"},
	} {
		if _, err := from(m); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestWithFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), ".env")
	// Notepad may save a byte order mark and Windows line endings.
	body := "\ufeff# a comment\r\nLOGBOOK_ALLOWED_HOSTS=box.ts.net\r\n\r\n LOGBOOK_DATA_DIR = \"C:\\Program Data\\data\" \r\nLOGBOOK_LOG_FILE=from-file\r\n"
	if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	get, err := config.WithFile(func(k string) string {
		return map[string]string{"LOGBOOK_LOG_FILE": "from-environment"}[k]
	}, file)
	if err != nil {
		t.Fatal(err)
	}
	c, err := config.From(get)
	if err != nil || c.DataDir != `C:\Program Data\data` || len(c.AllowedHosts) != 1 || c.LogFile != "from-environment" {
		t.Fatalf("got %+v %v", c, err)
	}
}

func TestWithFileRefuses(t *testing.T) {
	dir := t.TempDir()
	if _, err := config.WithFile(os.Getenv, filepath.Join(dir, "missing")); err == nil {
		t.Error("a missing file was accepted")
	}
	bad := filepath.Join(dir, "bad")
	if err := os.WriteFile(bad, []byte("SECRET-without-equals\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := config.WithFile(os.Getenv, bad)
	// The line may hold a secret, so the error names its number only.
	if err == nil || strings.Contains(err.Error(), "SECRET") || !strings.Contains(err.Error(), "line 1") {
		t.Errorf("got %v", err)
	}
}

func TestModelSettings(t *testing.T) {
	c, err := from(nil)
	if err != nil || c.ModelKey != "" || c.ModelCapUSD != 5 || !c.ModelZDR ||
		c.DecisionModel != "typesafe/jev-1.16" || c.ChatModel != "deepseek/deepseek-v4.1-flash-1214" ||
		c.ModelBaseURL != "https://openrouter.ai/api/v1" {
		t.Fatalf("got %+v %v", c, err)
	}
	c, err = from(map[string]string{
		"LOGBOOK_MODEL_KEY": " k ", "LOGBOOK_MODEL_CAP_USD": "1.5", "LOGBOOK_MODEL_ZDR": "false",
		"LOGBOOK_DECISION_MODEL": "a/b", "LOGBOOK_CHAT_MODEL": "c/d", "LOGBOOK_MODEL_URL": "http://127.0.0.1:1/api/v1",
	})
	if err != nil || c.ModelKey != "k" || c.ModelCapUSD != 1.5 || c.ModelZDR || c.DecisionModel != "a/b" || c.ChatModel != "c/d" {
		t.Fatalf("got %+v %v", c, err)
	}
	for key, bad := range map[string]string{
		"LOGBOOK_MODEL_CAP_USD": "lots", "LOGBOOK_MODEL_ZDR": "maybe",
		// The key and everything typed go to this address, so it is never plain http off this machine.
		"LOGBOOK_MODEL_URL": "http://example.com/api/v1",
	} {
		if _, err := from(map[string]string{key: bad}); err == nil {
			t.Errorf("accepted %s=%s", key, bad)
		}
	}
	for _, bad := range []string{"-1", "NaN", "Inf"} {
		if _, err := from(map[string]string{"LOGBOOK_MODEL_CAP_USD": bad}); err == nil {
			t.Errorf("accepted cap %s", bad)
		}
	}
}
