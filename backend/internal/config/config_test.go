package config

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

// env is a Lookup over values; HOME is set unless values names it, so the data file has its default.
func env(values map[string]string) Lookup {
	return func(key string) (string, bool) {
		v, ok := values[key]
		if !ok && key == "HOME" {
			return "/home/u", true
		}
		return v, ok
	}
}

func TestDefaults(t *testing.T) {
	cfg, err := Load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		Addr:           "127.0.0.1:8080",
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		IdleTimeout:    60 * time.Second,
		Limits:         Limits{MaxTitleLength: 200, MaxBodyBytes: 4096, MaxTodos: 1000},
		AllowedOrigins: []string{"http://localhost:5173", "http://localhost:4173"},
		AllowedHosts:   []string{"localhost", "127.0.0.1", "::1"},
		DataFile:       "/home/u/.local/share/todo/todos.json",
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Fatalf("got %+v, want %+v", cfg, want)
	}
}

func TestValuesFromTheEnvironment(t *testing.T) {
	cfg, err := Load(env(map[string]string{
		"HOST": "0.0.0.0", "PORT": "9000", "READ_TIMEOUT_SECONDS": "2", "WRITE_TIMEOUT_SECONDS": "3",
		"IDLE_TIMEOUT_SECONDS": "4", "MAX_TITLE_LENGTH": "5", "MAX_BODY_BYTES": "256", "MAX_TODOS": "3",
		"ALLOWED_ORIGINS": "https://todo.example.invalid, http://127.0.0.1:4173,http://[::1]:5173",
		"ALLOWED_HOSTS":   "Todo.Example.invalid, 192.0.2.7,0:0::1,localhost",
		"DATA_FILE":       "/var/lib/todo/../todo/todos.json",
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		Addr:           "0.0.0.0:9000",
		ReadTimeout:    2 * time.Second,
		WriteTimeout:   3 * time.Second,
		IdleTimeout:    4 * time.Second,
		Limits:         Limits{MaxTitleLength: 5, MaxBodyBytes: 256, MaxTodos: 3},
		AllowedOrigins: []string{"https://todo.example.invalid", "http://127.0.0.1:4173", "http://[::1]:5173"},
		AllowedHosts:   []string{"todo.example.invalid", "192.0.2.7", "::1", "localhost"},
		DataFile:       "/var/lib/todo/todos.json",
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Fatalf("got %+v, want %+v", cfg, want)
	}
}

func TestRangeEnds(t *testing.T) {
	for _, ok := range []map[string]string{
		{"PORT": "1"}, {"PORT": "65535"}, {"MAX_TITLE_LENGTH": "1"}, {"MAX_TITLE_LENGTH": "1000"},
		{"MAX_BODY_BYTES": "256"}, {"MAX_BODY_BYTES": "65536"}, {"MAX_TODOS": "1"}, {"MAX_TODOS": "100000"},
		{"READ_TIMEOUT_SECONDS": "1"}, {"READ_TIMEOUT_SECONDS": "300"}, {"WRITE_TIMEOUT_SECONDS": "1"},
		{"WRITE_TIMEOUT_SECONDS": "300"}, {"IDLE_TIMEOUT_SECONDS": "1"}, {"IDLE_TIMEOUT_SECONDS": "3600"},
		{"ALLOWED_HOSTS": strings.TrimSuffix(strings.Repeat("a.invalid,", MaxAllowedHosts), ",")},
		{"ALLOWED_ORIGINS": strings.TrimSuffix(strings.Repeat("http://a.invalid,", MaxAllowedOrigins), ",")},
	} {
		if _, err := Load(env(ok)); err != nil {
			t.Errorf("%v: %v", ok, err)
		}
	}
}

func TestHosts(t *testing.T) {
	for host, addr := range map[string]string{
		"localhost": "localhost:8080", "::1": "[::1]:8080", "::": "[::]:8080",
		"todo-1.example.invalid": "todo-1.example.invalid:8080",
	} {
		cfg, err := Load(env(map[string]string{"HOST": host}))
		if err != nil || cfg.Addr != addr {
			t.Errorf("HOST=%q: %q %v, want %q", host, cfg.Addr, err, addr)
		}
	}
}

func TestOriginsNone(t *testing.T) {
	cfg, err := Load(env(map[string]string{"ALLOWED_ORIGINS": "none"}))
	if err != nil || len(cfg.AllowedOrigins) != 0 {
		t.Fatalf("%v %v", cfg.AllowedOrigins, err)
	}
}

func TestLimitsCannotBeTurnedOff(t *testing.T) {
	tooMany := strings.TrimSuffix(strings.Repeat("http://a.invalid,", MaxAllowedOrigins+1), ",")
	for _, bad := range []map[string]string{
		{"PORT": "0"}, {"PORT": "x"}, {"PORT": "65536"},
		{"READ_TIMEOUT_SECONDS": "0"}, {"READ_TIMEOUT_SECONDS": "301"}, {"WRITE_TIMEOUT_SECONDS": "0"},
		{"WRITE_TIMEOUT_SECONDS": "301"}, {"IDLE_TIMEOUT_SECONDS": "0"}, {"IDLE_TIMEOUT_SECONDS": "3601"},
		{"ALLOWED_HOSTS": "*"}, {"ALLOWED_HOSTS": "localhost:8080"}, {"ALLOWED_HOSTS": "0.0.0.0"},
		{"ALLOWED_HOSTS": "::"}, {"ALLOWED_HOSTS": "http://x"}, {"ALLOWED_HOSTS": "a,"}, {"ALLOWED_HOSTS": "a b"},
		{"ALLOWED_HOSTS": "[::1]"}, {"ALLOWED_HOSTS": "fe80::1%eth0"},
		{"ALLOWED_HOSTS": strings.TrimSuffix(strings.Repeat("a.invalid,", MaxAllowedHosts+1), ",")},
		{"DATA_FILE": "todos.json"}, {"DATA_FILE": "./todos.json"}, {"DATA_FILE": "/a\x00b"},
		{"MAX_TITLE_LENGTH": "0"}, {"MAX_TITLE_LENGTH": "-1"}, {"MAX_TITLE_LENGTH": "1001"},
		{"MAX_BODY_BYTES": "255"}, {"MAX_BODY_BYTES": "65537"}, {"MAX_BODY_BYTES": "4k"},
		{"MAX_TODOS": "0"}, {"MAX_TODOS": "100001"},
		{"HOST": "a b"}, {"HOST": "http://x"}, {"HOST": "-x"}, {"HOST": "x:80"}, {"HOST": "fe80::1%eth0"},
		{"HOST": strings.Repeat("a.", 127) + "a"},
		{"ALLOWED_ORIGINS": "*"}, {"ALLOWED_ORIGINS": "http://localhost:5173/"}, {"ALLOWED_ORIGINS": "localhost:5173"},
		{"ALLOWED_ORIGINS": "ftp://x"}, {"ALLOWED_ORIGINS": "http://u@x"}, {"ALLOWED_ORIGINS": "http://x?q"},
		{"ALLOWED_ORIGINS": "http://x#f"}, {"ALLOWED_ORIGINS": "http://X"}, {"ALLOWED_ORIGINS": "http://x:0"},
		{"ALLOWED_ORIGINS": "http://x:080"}, {"ALLOWED_ORIGINS": "http://x:"}, {"ALLOWED_ORIGINS": "http://x,"},
		{"ALLOWED_ORIGINS": "null"}, {"ALLOWED_ORIGINS": "http://x/path"}, {"ALLOWED_ORIGINS": "http://"},
		{"ALLOWED_ORIGINS": "http://a_b"}, {"ALLOWED_ORIGINS": tooMany},
	} {
		if _, err := Load(env(bad)); err == nil {
			t.Errorf("%v was accepted", bad)
		}
	}
}

func TestAnEmptySettingIsNotAnUnsetOne(t *testing.T) {
	for _, key := range []string{"HOST", "PORT", "READ_TIMEOUT_SECONDS", "WRITE_TIMEOUT_SECONDS", "IDLE_TIMEOUT_SECONDS",
		"MAX_TITLE_LENGTH", "MAX_BODY_BYTES", "MAX_TODOS", "ALLOWED_ORIGINS", "ALLOWED_HOSTS", "DATA_FILE"} {
		_, err := Load(env(map[string]string{key: ""}))
		if err == nil || !strings.Contains(err.Error(), key+" is set but empty") {
			t.Errorf("%s=\"\": got %v", key, err)
		}
	}
}

// AC-04: the Host allow-list follows HOST unless HOST is every interface.
func TestAllowedHostsFollowHost(t *testing.T) {
	for host, want := range map[string][]string{
		"0.0.0.0":                {"localhost", "127.0.0.1", "::1"},
		"::":                     {"localhost", "127.0.0.1", "::1"},
		"127.0.0.1":              {"localhost", "127.0.0.1", "::1"},
		"192.0.2.7":              {"localhost", "127.0.0.1", "::1", "192.0.2.7"},
		"Todo.Example.invalid":   {"localhost", "127.0.0.1", "::1", "todo.example.invalid"},
		"0000:0000::0001":        {"localhost", "127.0.0.1", "::1"},
		"todo-1.example.invalid": {"localhost", "127.0.0.1", "::1", "todo-1.example.invalid"},
	} {
		cfg, err := Load(env(map[string]string{"HOST": host}))
		if err != nil || !reflect.DeepEqual(cfg.AllowedHosts, want) {
			t.Errorf("HOST=%s: %v %v, want %v", host, cfg.AllowedHosts, err, want)
		}
	}
}

// AC-01: where the to-dos are kept.
func TestDataFile(t *testing.T) {
	for _, c := range []struct {
		values map[string]string
		want   string
	}{
		{map[string]string{"XDG_DATA_HOME": "/data"}, "/data/todo/todos.json"},
		{map[string]string{"XDG_DATA_HOME": "relative"}, "/home/u/.local/share/todo/todos.json"},
		{map[string]string{"XDG_DATA_HOME": "/data", "DATA_FILE": "/x/y.json"}, "/x/y.json"},
		{map[string]string{"DATA_FILE": "none"}, ""},
	} {
		cfg, err := Load(env(c.values))
		if err != nil || cfg.DataFile != c.want {
			t.Errorf("%v: %q %v, want %q", c.values, cfg.DataFile, err, c.want)
		}
	}
	if _, err := Load(func(string) (string, bool) { return "", false }); err == nil ||
		!strings.Contains(err.Error(), "set DATA_FILE") {
		t.Errorf("no HOME and no DATA_FILE: %v", err)
	}
}
