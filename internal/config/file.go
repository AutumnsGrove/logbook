package config

import (
	"fmt"
	"os"
	"strings"
)

// WithFile adds the KEY=VALUE lines of a .env file under getenv: a variable already set wins. A
// Windows background task has no environment of its own, and there is no Compose to read the file.
func WithFile(getenv func(string) string, path string) (func(string) string, error) {
	body, err := os.ReadFile(path) //nolint:gosec // a path the operator typed
	if err != nil {
		return nil, fmt.Errorf("read settings file: %w", err)
	}
	values := map[string]string{}
	n := 0
	for line := range strings.Lines(strings.TrimPrefix(string(body), "\ufeff")) {
		n++
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			// The line itself may hold a secret, so it is not repeated.
			return nil, fmt.Errorf("settings file line %d is not KEY=VALUE", n)
		}
		value = strings.TrimSpace(value)
		if len(value) > 1 && value[0] == '"' && value[len(value)-1] == '"' {
			value = value[1 : len(value)-1]
		}
		values[strings.TrimSpace(key)] = value
	}
	return func(key string) string {
		if v := getenv(key); v != "" {
			return v
		}
		return values[key]
	}, nil
}
