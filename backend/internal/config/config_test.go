package config

import (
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
	want := Config{Addr: ":8080", MaxNameLength: 64, ReadTimeout: 10 * time.Second}
	if cfg != want {
		t.Fatalf("got %+v, want %+v", cfg, want)
	}
}

func TestValuesFromTheEnvironment(t *testing.T) {
	cfg, err := Load(env(map[string]string{"PORT": "9000", "MAX_NAME_LENGTH": "5", "READ_TIMEOUT_SECONDS": "2"}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":9000" || cfg.MaxNameLength != 5 || cfg.ReadTimeout != 2*time.Second {
		t.Fatalf("got %+v", cfg)
	}
}

func TestLimitsCannotBeTurnedOff(t *testing.T) {
	for _, bad := range []map[string]string{
		{"PORT": "0"}, {"PORT": "x"}, {"MAX_NAME_LENGTH": "0"}, {"MAX_NAME_LENGTH": "-1"},
		{"READ_TIMEOUT_SECONDS": "0"}, {"READ_TIMEOUT_SECONDS": "100000"},
	} {
		if _, err := Load(env(bad)); err == nil {
			t.Errorf("%v was accepted", bad)
		}
	}
}
