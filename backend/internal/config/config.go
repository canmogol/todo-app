// Package config is the one place that reads the environment. Every limit has a default here and can be changed,
// never turned off.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds the server's settings.
type Config struct {
	// Addr is the address the server listens on, from PORT (default 8080).
	Addr string
	// MaxNameLength is the longest name /api/hello accepts, in characters, from MAX_NAME_LENGTH (default 64).
	MaxNameLength int
	// ReadTimeout bounds reading a whole request, from READ_TIMEOUT_SECONDS (default 10).
	ReadTimeout time.Duration
}

// FromEnv reads the settings from the process environment.
func FromEnv() (Config, error) {
	return Load(os.Getenv)
}

// Load reads the settings through getenv, so tests can pass their own values.
func Load(getenv func(string) string) (Config, error) {
	port, err := number(getenv, "PORT", 8080, 1, 65535)
	if err != nil {
		return Config{}, err
	}
	maxName, err := number(getenv, "MAX_NAME_LENGTH", 64, 1, 1024)
	if err != nil {
		return Config{}, err
	}
	timeout, err := number(getenv, "READ_TIMEOUT_SECONDS", 10, 1, 300)
	if err != nil {
		return Config{}, err
	}
	return Config{
		Addr:          fmt.Sprintf(":%d", port),
		MaxNameLength: maxName,
		ReadTimeout:   time.Duration(timeout) * time.Second,
	}, nil
}

func number(getenv func(string) string, key string, fallback, lowest, highest int) (int, error) {
	raw := getenv(key)
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < lowest || n > highest {
		return 0, fmt.Errorf("%s=%q: want a whole number from %d to %d", key, raw, lowest, highest)
	}
	return n, nil
}
