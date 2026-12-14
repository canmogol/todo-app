// Package config is the one place that reads the environment. Every limit has a default here and can be changed,
// never turned off.
package config

import (
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// DefaultHost is where the server listens unless HOST says otherwise (D-007).
const DefaultHost = "127.0.0.1"

// DefaultPort is the default PORT.
const DefaultPort = 8080

// DefaultAllowedOrigins are the Vite dev and preview origins (D-009).
const DefaultAllowedOrigins = "http://localhost:5173,http://localhost:4173"

// MaxAllowedOrigins bounds the ALLOWED_ORIGINS list.
const MaxAllowedOrigins = 16

// DefaultAllowedHosts are the loopback names a client on this machine sends in Host (spec 005). HOST is added when
// it names one address or host, not every interface.
var DefaultAllowedHosts = []string{"localhost", "127.0.0.1", "::1"}

// MaxAllowedHosts bounds the ALLOWED_HOSTS list.
const MaxAllowedHosts = 16

// NoDataFile is the DATA_FILE value that keeps the to-dos in memory only.
const NoDataFile = "none"

// Config holds the server's settings.
type Config struct {
	// Addr is the address the server listens on, from HOST (default 127.0.0.1) and PORT (default 8080).
	Addr string
	// ReadTimeout bounds reading a request's headers and body, from READ_TIMEOUT_SECONDS (default 10).
	ReadTimeout time.Duration
	// WriteTimeout bounds handling a request and writing its answer, from WRITE_TIMEOUT_SECONDS (default 10).
	WriteTimeout time.Duration
	// IdleTimeout bounds how long a kept-alive connection waits for its next request, from IDLE_TIMEOUT_SECONDS
	// (default 60).
	IdleTimeout time.Duration
	// Limits bound what a request may hold and how many to-dos the store keeps.
	Limits Limits
	// AllowedOrigins are the browser origins that get CORS answers, from ALLOWED_ORIGINS; empty for `none`.
	AllowedOrigins []string
	// AllowedHosts are the host names and addresses the Host header may name, without a port, from ALLOWED_HOSTS
	// (default the loopback names plus HOST); any other Host is refused, against DNS rebinding.
	AllowedHosts []string
	// DataFile is the absolute path of the file that keeps the to-dos, from DATA_FILE (default
	// $XDG_DATA_HOME/todo/todos.json, else $HOME/.local/share/todo/todos.json); empty for `none`, in memory only.
	DataFile string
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

// Lookup reads one setting: its value, and whether it is set at all (os.LookupEnv).
type Lookup func(key string) (string, bool)

// FromEnv reads the settings from the process environment.
func FromEnv() (Config, error) {
	return Load(os.LookupEnv)
}

// Load reads the settings through lookup, so tests can pass their own values. An unset setting takes its default; a
// setting that is set but empty is refused, so HOST=$TYPO doesn't quietly mean the default.
func Load(lookup Lookup) (Config, error) {
	host, err := hostSetting(lookup)
	if err != nil {
		return Config{}, err
	}
	var port, readTimeout, writeTimeout, idleTimeout, title, body, todos int
	for _, n := range []struct {
		key                       string
		fallback, lowest, highest int
		to                        *int
	}{
		{"PORT", DefaultPort, 1, 65535, &port},
		{"READ_TIMEOUT_SECONDS", 10, 1, 300, &readTimeout},
		{"WRITE_TIMEOUT_SECONDS", 10, 1, 300, &writeTimeout},
		{"IDLE_TIMEOUT_SECONDS", 60, 1, 3600, &idleTimeout},
		{"MAX_TITLE_LENGTH", 200, 1, 1000, &title},
		{"MAX_BODY_BYTES", 4096, 256, 65536, &body},
		{"MAX_TODOS", 1000, 1, 100000, &todos},
	} {
		if *n.to, err = number(lookup, n.key, n.fallback, n.lowest, n.highest); err != nil {
			return Config{}, err
		}
	}
	origins, err := originsSetting(lookup)
	if err != nil {
		return Config{}, err
	}
	hosts, err := hostsSetting(lookup, host)
	if err != nil {
		return Config{}, err
	}
	dataFile, err := dataFileSetting(lookup)
	if err != nil {
		return Config{}, err
	}
	return Config{
		Addr:           net.JoinHostPort(host, strconv.Itoa(port)),
		ReadTimeout:    time.Duration(readTimeout) * time.Second,
		WriteTimeout:   time.Duration(writeTimeout) * time.Second,
		IdleTimeout:    time.Duration(idleTimeout) * time.Second,
		Limits:         Limits{MaxTitleLength: title, MaxBodyBytes: int64(body), MaxTodos: todos},
		AllowedOrigins: origins,
		AllowedHosts:   hosts,
		DataFile:       dataFile,
	}, nil
}

// value is a setting's raw text, or ok false when it is unset; set and empty is an error.
func value(lookup Lookup, key string) (raw string, ok bool, err error) {
	raw, ok = lookup(key)
	if ok && raw == "" {
		return "", false, fmt.Errorf("%s is set but empty: unset it for the default, or give a value", key)
	}
	return raw, ok, nil
}

func number(lookup Lookup, key string, fallback, lowest, highest int) (int, error) {
	raw, ok, err := value(lookup, key)
	if err != nil || !ok {
		return fallback, err
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < lowest || n > highest {
		return 0, fmt.Errorf("%s=%q: want a whole number from %d to %d", key, raw, lowest, highest)
	}
	return n, nil
}

// hostName is one or more DNS labels (letters, digits, inner dashes) joined by dots.
var hostName = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`)

func hostSetting(lookup Lookup) (string, error) {
	raw, ok, err := value(lookup, "HOST")
	if err != nil || !ok {
		return DefaultHost, err
	}
	if !validHost(raw) {
		return "", fmt.Errorf("HOST=%q: want an IP address or a host name", raw)
	}
	return raw, nil
}

// validHost accepts an IP address without a zone, or a host name of DNS labels.
func validHost(raw string) bool {
	if addr, err := netip.ParseAddr(raw); err == nil {
		return addr.Zone() == ""
	}
	return len(raw) <= 253 && hostName.MatchString(raw)
}

// hostsSetting reads ALLOWED_HOSTS: host names (kept in lower case) or IP addresses, without ports. The default is
// the loopback names, plus host unless it is every interface (0.0.0.0 or ::), which names no one host.
func hostsSetting(lookup Lookup, host string) ([]string, error) {
	raw, ok, err := value(lookup, "ALLOWED_HOSTS")
	if err != nil {
		return nil, err
	}
	if !ok {
		hosts := slices.Clone(DefaultAllowedHosts)
		if addr, err := netip.ParseAddr(host); err != nil || !addr.IsUnspecified() {
			hosts = appendHost(hosts, host)
		}
		return hosts, nil
	}
	parts := strings.Split(raw, ",")
	if len(parts) > MaxAllowedHosts {
		return nil, fmt.Errorf("ALLOWED_HOSTS: %d hosts; want at most %d", len(parts), MaxAllowedHosts)
	}
	var hosts []string
	for _, part := range parts {
		h := strings.TrimSpace(part)
		if !validHost(h) {
			return nil, fmt.Errorf("ALLOWED_HOSTS: %q: want a host name or an IP address, without a port", h)
		}
		if addr, err := netip.ParseAddr(h); err == nil && addr.IsUnspecified() {
			return nil, fmt.Errorf("ALLOWED_HOSTS: %q names every address; list the names clients use", h)
		}
		hosts = appendHost(hosts, h)
	}
	return hosts, nil
}

// appendHost adds h in its canonical form (lower case; an IP address as netip prints it) unless it is there.
func appendHost(hosts []string, h string) []string {
	h = strings.ToLower(h)
	if addr, err := netip.ParseAddr(h); err == nil {
		h = addr.String()
	}
	if slices.Contains(hosts, h) {
		return hosts
	}
	return append(hosts, h)
}

// dataFileSetting reads DATA_FILE: an absolute path, `none`, or unset for the default under the XDG data folder.
func dataFileSetting(lookup Lookup) (string, error) {
	raw, ok, err := value(lookup, "DATA_FILE")
	if err != nil {
		return "", err
	}
	if ok {
		if raw == NoDataFile {
			return "", nil
		}
		if !filepath.IsAbs(raw) || strings.ContainsRune(raw, 0) {
			return "", fmt.Errorf("DATA_FILE=%q: want an absolute path, or %s to keep the to-dos in memory only", raw,
				NoDataFile)
		}
		return filepath.Clean(raw), nil
	}
	// The XDG base directory rules: a relative XDG_DATA_HOME is ignored.
	if dir, _ := lookup("XDG_DATA_HOME"); filepath.IsAbs(dir) {
		return filepath.Join(dir, "todo", "todos.json"), nil
	}
	if home, _ := lookup("HOME"); filepath.IsAbs(home) {
		return filepath.Join(home, ".local", "share", "todo", "todos.json"), nil
	}
	return "", fmt.Errorf("DATA_FILE is unset and so are XDG_DATA_HOME and HOME: set DATA_FILE to an absolute path, " +
		"or to " + NoDataFile)
}

func originsSetting(lookup Lookup) ([]string, error) {
	raw, ok, err := value(lookup, "ALLOWED_ORIGINS")
	if err != nil {
		return nil, err
	}
	if !ok {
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
