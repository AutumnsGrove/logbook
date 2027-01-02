package main

import (
	"os"
	"strings"
	"testing"
)

func deployEnv(over map[string]string) func(string) string {
	env := map[string]string{
		"LOGBOOK_WORKER_NAME": "worker-name",
		"LOGBOOK_D1_NAME":     "database-name",
		"LOGBOOK_D1_ID":       "11111111-2222-3333-4444-555555555555",
		"LOGBOOK_HOSTNAME":    "logbook.example.test",
		"LOGBOOK_R2_BUCKET":   "bucket-name",
	}
	for k, v := range over {
		env[k] = v
	}
	return func(k string) string { return env[k] }
}

func TestDeployConfig(t *testing.T) {
	body, err := os.ReadFile("../../worker/wrangler.jsonc")
	if err != nil {
		t.Fatal(err)
	}
	t.Run("happy fills every placeholder", func(t *testing.T) {
		got, err := deployConfig(string(body), deployEnv(nil), "r7.abc1234")
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{
			`"name": "worker-name"`,
			`"database_name": "database-name"`,
			`"database_id": "11111111-2222-3333-4444-555555555555"`,
			`"routes": [{ "pattern": "logbook.example.test", "custom_domain": true }]`,
			`"VERSION": "r7.abc1234"`,
			`"bucket_name": "bucket-name"`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("missing %s", want)
			}
		}
		if strings.Contains(got, "00000000-0000-0000-0000-000000000000") || strings.Contains(got, "logbook-hosted") {
			t.Error("a placeholder is left")
		}
	})
	t.Run("bad refuses a missing value and names it", func(t *testing.T) {
		_, err := deployConfig(string(body), deployEnv(map[string]string{"LOGBOOK_D1_ID": ""}), "r1.a")
		if err == nil || !strings.Contains(err.Error(), "LOGBOOK_D1_ID") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("bad quotes a value so it cannot add settings", func(t *testing.T) {
		got, err := deployConfig(string(body), deployEnv(map[string]string{"LOGBOOK_HOSTNAME": `x", "y": "z`}), "r1.a")
		if err != nil || !strings.Contains(got, `"x\", \"y\": \"z"`) {
			t.Fatalf("not escaped: %v", err)
		}
	})
	t.Run("sad refuses a config that lost its placeholder", func(t *testing.T) {
		if _, err := deployConfig("{}", deployEnv(nil), "r1.a"); err == nil {
			t.Fatal("want an error")
		}
	})
}
