package config

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestDefaults(t *testing.T) {
	cfg, err := Load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		Addr:           "127.0.0.1:8080",
		ReadTimeout:    10 * time.Second,
		Limits:         Limits{MaxTitleLength: 200, MaxBodyBytes: 4096, MaxTodos: 1000},
		AllowedOrigins: []string{"http://localhost:5173", "http://localhost:4173"},
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Fatalf("got %+v, want %+v", cfg, want)
	}
}

func TestValuesFromTheEnvironment(t *testing.T) {
	cfg, err := Load(env(map[string]string{
		"HOST": "0.0.0.0", "PORT": "9000", "READ_TIMEOUT_SECONDS": "2",
		"MAX_TITLE_LENGTH": "5", "MAX_BODY_BYTES": "256", "MAX_TODOS": "3",
		"ALLOWED_ORIGINS": "https://todo.example.invalid, http://127.0.0.1:4173,http://[::1]:5173",
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		Addr:           "0.0.0.0:9000",
		ReadTimeout:    2 * time.Second,
		Limits:         Limits{MaxTitleLength: 5, MaxBodyBytes: 256, MaxTodos: 3},
		AllowedOrigins: []string{"https://todo.example.invalid", "http://127.0.0.1:4173", "http://[::1]:5173"},
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Fatalf("got %+v, want %+v", cfg, want)
	}
}

func TestRangeEnds(t *testing.T) {
	for _, ok := range []map[string]string{
		{"PORT": "1"}, {"PORT": "65535"}, {"MAX_TITLE_LENGTH": "1"}, {"MAX_TITLE_LENGTH": "1000"},
		{"MAX_BODY_BYTES": "256"}, {"MAX_BODY_BYTES": "65536"}, {"MAX_TODOS": "1"}, {"MAX_TODOS": "100000"},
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
		{"READ_TIMEOUT_SECONDS": "0"}, {"READ_TIMEOUT_SECONDS": "100000"},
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
