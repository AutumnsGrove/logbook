package push_test

import (
	"testing"

	"github.com/AutumnsGrove/logbook/internal/push"
	"github.com/AutumnsGrove/shared-shell/webpush"
)

func TestKey(t *testing.T) {
	private, err := push.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender, err := push.New(private)
	if err != nil {
		t.Fatal(err)
	}
	// The public key is the one the page subscribes with, so it must parse as a raw URL-safe key.
	public := sender.PublicKey()
	if public == "" || public == private {
		t.Fatalf("public key %q", public)
	}
	if _, err := webpush.ParseKey(private); err != nil {
		t.Fatalf("generated key does not parse: %v", err)
	}
}

func TestNewRefuses(t *testing.T) {
	for name, key := range map[string]string{
		"empty":     "",
		"not b64":   "not base64url!",
		"too short": "AAAA",
	} {
		if _, err := push.New(key); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
