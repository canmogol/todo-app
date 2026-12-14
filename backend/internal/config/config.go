// Package config is the one place that reads the environment. Every limit has a default here and can be changed,
// never turned off.
package config

import (
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// DefaultAllowedOrigins are the Vite dev and preview origins (D-009).
const DefaultAllowedOrigins = "http://localhost:5173,http://localhost:4173"

// MaxAllowedOrigins bounds the ALLOWED_ORIGINS list.
const MaxAllowedOrigins = 16

// Config holds the server's settings.
type Config struct {
	// Addr is the address the server listens on, from HOST (default 127.0.0.1) and PORT (default 8080).
	Addr string
	// ReadTimeout bounds reading a whole request, from READ_TIMEOUT_SECONDS (default 10).
	ReadTimeout time.Duration
	// Limits bound what a request may hold and how many to-dos the store keeps.
	Limits Limits
	// AllowedOrigins are the browser origins that get CORS answers, from ALLOWED_ORIGINS; empty for `none`.
	AllowedOrigins []string
}

// Limits are the API's input limits (D-006).
type Limits struct {
	// MaxTitleLength is the longest title, in characters after trimming, from MAX_TITLE_LENGTH (default 200).
	MaxTitleLength int
	// MaxBodyBytes is the largest request body, from MAX_BODY_BYTES (default 4096).
	MaxBodyBytes int64
	// MaxTodos is the most to-dos the store keeps, from MAX_TODOS (default 1000).
	MaxTodos int
}

// FromEnv reads the settings from the process environment.
func FromEnv() (Config, error) {
	return Load(os.Getenv)
}

// Load reads the settings through getenv, so tests can pass their own values.
func Load(getenv func(string) string) (Config, error) {
	host, err := hostSetting(getenv("HOST"))
	if err != nil {
		return Config{}, err
	}
	port, err := number(getenv, "PORT", 8080, 1, 65535)
	if err != nil {
		return Config{}, err
	}
	timeout, err := number(getenv, "READ_TIMEOUT_SECONDS", 10, 1, 300)
	if err != nil {
		return Config{}, err
	}
	title, err := number(getenv, "MAX_TITLE_LENGTH", 200, 1, 1000)
	if err != nil {
		return Config{}, err
	}
	body, err := number(getenv, "MAX_BODY_BYTES", 4096, 256, 65536)
	if err != nil {
		return Config{}, err
	}
	todos, err := number(getenv, "MAX_TODOS", 1000, 1, 100000)
	if err != nil {
		return Config{}, err
	}
	origins, err := originsSetting(getenv("ALLOWED_ORIGINS"))
	if err != nil {
		return Config{}, err
	}
	return Config{
		Addr:           net.JoinHostPort(host, strconv.Itoa(port)),
		ReadTimeout:    time.Duration(timeout) * time.Second,
		Limits:         Limits{MaxTitleLength: title, MaxBodyBytes: int64(body), MaxTodos: todos},
		AllowedOrigins: origins,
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

// hostName is one or more DNS labels (letters, digits, inner dashes) joined by dots.
var hostName = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`)

func hostSetting(raw string) (string, error) {
	if raw == "" {
		return "127.0.0.1", nil
	}
	if addr, err := netip.ParseAddr(raw); err == nil && addr.Zone() == "" {
		return raw, nil
	}
	if len(raw) <= 253 && hostName.MatchString(raw) {
		return raw, nil
	}
	return "", fmt.Errorf("HOST=%q: want an IP address or a host name", raw)
}

func originsSetting(raw string) ([]string, error) {
	if raw == "" {
		raw = DefaultAllowedOrigins
	}
	if raw == "none" {
		return nil, nil
	}
	parts := strings.Split(raw, ",")
	if len(parts) > MaxAllowedOrigins {
		return nil, fmt.Errorf("ALLOWED_ORIGINS: %d origins; want at most %d", len(parts), MaxAllowedOrigins)
	}
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		origin := strings.TrimSpace(part)
		if !validOrigin(origin) {
			return nil, fmt.Errorf("ALLOWED_ORIGINS: %q: want http(s)://host[:port] with nothing after it, or none", origin)
		}
		origins = append(origins, origin)
	}
	return origins, nil
}

// validOrigin accepts an origin as a browser sends it: scheme, lower-case host and an optional port, nothing else.
func validOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.Opaque != "" {
		return false
	}
	if u.Scheme+"://"+u.Host != origin {
		return false // a path, query, fragment or anything else after the host
	}
	host := u.Hostname()
	if host == "" || host != strings.ToLower(host) {
		return false
	}
	if _, err := netip.ParseAddr(host); err != nil && !hostName.MatchString(host) {
		return false
	}
	if p := u.Port(); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 || strconv.Itoa(n) != p {
			return false
		}
	} else if strings.HasSuffix(u.Host, ":") {
		return false
	}
	return true
}
