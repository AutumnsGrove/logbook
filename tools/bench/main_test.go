package main

import (
	"strings"
	"testing"
)

func TestConfigRefusesAPlainHTTPModelAddress(t *testing.T) {
	_, err := loadConfig(func(name string) string {
		switch name {
		case "LOGBOOK_MODEL_KEY":
			return "test-key"
		case "LOGBOOK_MODEL_URL":
			return "http://example.com/api/v1"
		default:
			return ""
		}
	})
	if err == nil || !strings.Contains(err.Error(), "LOGBOOK_MODEL_URL") {
		t.Fatalf("err = %v", err)
	}
}

func TestConfigReadsTheModelSettings(t *testing.T) {
	get := func(name string) string {
		switch name {
		case "LOGBOOK_MODEL_KEY":
			return " test-key "
		case "LOGBOOK_DECISION_MODEL":
			return "vendor/model"
		case "LOGBOOK_MODEL_CAP_USD":
			return "3"
		default:
			return ""
		}
	}
	cfg, err := loadConfig(get)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ModelKey != "test-key" || cfg.DecisionModel != "vendor/model" || cfg.ModelCapUSD != 3 {
		t.Fatalf("got %+v", cfg)
	}
}
