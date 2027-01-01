// Package config reads the settings from the environment.
package config

import (
	"errors"
	"fmt"
	"math"
	"net"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
)

// Config is what the binary needs to run.
type Config struct {
	Addr      string
	DataDir   string
	UpdateDir string
	// LogFile takes the log when there is no console to read it from. Empty means standard error.
	LogFile string
	// AllowedHosts are names accepted besides loopback, without ports.
	AllowedHosts []string
	// FrameOrigins may show this app in a frame, for example Atrium. Empty means nobody.
	FrameOrigins []string
	// VAPIDKey is this install's private Web Push key, made by `logbook pushkey`. Empty means
	// notifications are off.
	VAPIDKey string
	// ModelKey is this install's own OpenRouter key. Empty means no model: the app works by its
	// own rules.
	ModelKey      string
	ModelBaseURL  string
	DecisionModel string
	ChatModel     string
	// ModelCapUSD is the most the models may cost in one month.
	ModelCapUSD float64
	// ModelZDR asks only for providers that keep nothing.
	ModelZDR bool
}

// DatabasePath is the one database file. The update watcher restores a snapshot over it.
func (c Config) DatabasePath() string { return filepath.Join(c.DataDir, "logbook.db") }

// From reads LOGBOOK_* variables and refuses to listen anywhere but loopback.
func From(getenv func(string) string) (Config, error) {
	or := func(key, fallback string) string {
		if v := getenv(key); v != "" {
			return v
		}
		return fallback
	}
	c := Config{
		Addr:      or("LOGBOOK_ADDR", "127.0.0.1:8906"),
		DataDir:   or("LOGBOOK_DATA_DIR", "data"),
		UpdateDir: or("LOGBOOK_UPDATE_DIR", "update-signal"),
		LogFile:   getenv("LOGBOOK_LOG_FILE"),
		VAPIDKey:  strings.TrimSpace(getenv("LOGBOOK_VAPID_KEY")),

		ModelKey:      strings.TrimSpace(getenv("LOGBOOK_MODEL_KEY")),
		ModelBaseURL:  or("LOGBOOK_MODEL_URL", "https://openrouter.ai/api/v1"),
		DecisionModel: or("LOGBOOK_DECISION_MODEL", "typesafe/jev-1.16"),
		ChatModel:     or("LOGBOOK_CHAT_MODEL", "deepseek/deepseek-v4.1-flash-1214"),
	}
	var err error
	c.ModelCapUSD, err = strconv.ParseFloat(or("LOGBOOK_MODEL_CAP_USD", "5"), 64)
	if err != nil || c.ModelCapUSD < 0 || math.IsNaN(c.ModelCapUSD) || math.IsInf(c.ModelCapUSD, 0) {
		return Config{}, errors.New("LOGBOOK_MODEL_CAP_USD: give a number of dollars, such as 5")
	}
	if c.ModelZDR, err = strconv.ParseBool(or("LOGBOOK_MODEL_ZDR", "true")); err != nil {
		return Config{}, errors.New("LOGBOOK_MODEL_ZDR is true or false")
	}
	if u, bad := url.Parse(c.ModelBaseURL); bad != nil || u.Host == "" ||
		(u.Scheme != "https" && (u.Scheme != "http" || !isLoopback(u.Hostname()))) {
		return Config{}, fmt.Errorf("LOGBOOK_MODEL_URL %q must be an https address", c.ModelBaseURL)
	}
	host, _, err := net.SplitHostPort(c.Addr)
	if err != nil || !isLoopback(host) {
		return Config{}, fmt.Errorf("LOGBOOK_ADDR %q must be a loopback address: tailscale serve is the way in", c.Addr)
	}
	for _, h := range list(getenv("LOGBOOK_ALLOWED_HOSTS")) {
		c.AllowedHosts = append(c.AllowedHosts, strings.ToLower(h))
	}
	for _, o := range list(getenv("LOGBOOK_FRAME_ORIGINS")) {
		// An origin goes into a response header, so only a plain https origin is accepted.
		if !strings.HasPrefix(o, "https://") || strings.ContainsAny(o[len("https://"):], "/;, '\"*") {
			return Config{}, fmt.Errorf("LOGBOOK_FRAME_ORIGINS: %q is not an https origin", o)
		}
		c.FrameOrigins = append(c.FrameOrigins, o)
	}
	return c, nil
}

func isLoopback(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || (ip != nil && ip.IsLoopback())
}

func list(s string) []string {
	var out []string
	for part := range strings.SplitSeq(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
