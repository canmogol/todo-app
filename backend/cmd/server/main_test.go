package main

import (
	"bufio"
	"errors"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"backend/internal/config"
)

// serve runs newServer(cfg, handler) on a loopback port until the test ends and returns its address.
func serve(t *testing.T, cfg config.Config, handler http.Handler) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := newServer(cfg, handler)
	go func() { _ = server.Serve(ln) }()
	t.Cleanup(func() { _ = server.Close() })
	return ln.Addr().String()
}

func ok(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "ok") }

// limits is a Config with short timeouts, so each test waits well under a second.
func limits() config.Config {
	return config.Config{ReadTimeout: 200 * time.Millisecond, WriteTimeout: 200 * time.Millisecond,
		IdleTimeout: 200 * time.Millisecond}
}

// closedWithin reads from conn until the server closes it, and fails unless that happens within bound.
func closedWithin(t *testing.T, conn net.Conn, bound time.Duration) time.Duration {
	t.Helper()
	start := time.Now()
	_ = conn.SetReadDeadline(start.Add(bound))
	_, err := io.Copy(io.Discard, conn)
	var timeout net.Error
	if errors.As(err, &timeout) && timeout.Timeout() {
		t.Fatalf("the server kept the connection open for %v", bound)
	}
	return time.Since(start)
}

func TestTheServerTakesEveryLimitFromTheSettings(t *testing.T) {
	cfg := config.Config{Addr: "127.0.0.1:1", ReadTimeout: 1 * time.Second, WriteTimeout: 2 * time.Second,
		IdleTimeout: 3 * time.Second}
	s := newServer(cfg, http.NotFoundHandler())
	if s.Addr != cfg.Addr || s.ReadHeaderTimeout != time.Second || s.ReadTimeout != time.Second ||
		s.WriteTimeout != 2*time.Second || s.IdleTimeout != 3*time.Second || s.MaxHeaderBytes != 16<<10 {
		t.Fatalf("%+v", s)
	}
}

// AC-05: a client that sends its headers too slowly is cut off after the read timeout.
func TestASlowRequestIsCutOff(t *testing.T) {
	addr := serve(t, limits(), http.HandlerFunc(ok))
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := io.WriteString(conn, "GET / HTTP/1.1\r\nHost: 127.0.0.1\r\n"); err != nil { // never the blank line
		t.Fatal(err)
	}
	if took := closedWithin(t, conn, 3*time.Second); took < 150*time.Millisecond {
		t.Fatalf("closed after %v, before the read timeout", took)
	}
}

// AC-05: an answer that takes longer than the write timeout never reaches the client.
func TestASlowAnswerIsCutOff(t *testing.T) {
	addr := serve(t, limits(), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(400 * time.Millisecond) // twice the write timeout
		ok(w, r)
	}))
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := io.WriteString(conn, "GET / HTTP/1.1\r\nHost: 127.0.0.1\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	data, _ := io.ReadAll(conn)
	if strings.Contains(string(data), "ok") {
		t.Fatalf("the slow answer arrived: %q", data)
	}
}

// AC-05: a kept-alive connection with no next request is closed after the idle timeout.
func TestAnIdleConnectionIsClosed(t *testing.T) {
	addr := serve(t, limits(), http.HandlerFunc(ok))
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := io.WriteString(conn, "GET / HTTP/1.1\r\nHost: 127.0.0.1\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	res, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("%v %v", res, err)
	}
	_, _ = io.Copy(io.Discard, res.Body)
	if took := closedWithin(t, conn, 3*time.Second); took < 150*time.Millisecond {
		t.Fatalf("closed after %v, before the idle timeout", took)
	}
}

// AC-05: headers over 16 KiB are 431.
func TestLargeHeadersAre431(t *testing.T) {
	addr := serve(t, limits(), http.HandlerFunc(ok))
	req, _ := http.NewRequest("GET", "http://"+addr+"/", http.NoBody)
	req.Header.Set("X-Big", strings.Repeat("a", 20<<10))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusRequestHeaderFieldsTooLarge {
		t.Fatalf("status %d", res.StatusCode)
	}
}

// AC-01: DATA_FILE picks the file store, which keeps the list for the next server; none keeps it in memory.
func TestOpenStore(t *testing.T) {
	cfg := config.Config{Limits: config.Limits{MaxTitleLength: 10, MaxTodos: 5}}
	memory, closeMemory, err := openStore(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := memory.Create("a"); err != nil || closeMemory() != nil {
		t.Fatal(err)
	}
	cfg.DataFile = filepath.Join(t.TempDir(), "todos.json")
	first, closeFirst, err := openStore(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.Create("kept"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := openStore(cfg); err == nil {
		t.Fatal("a second server opened the same data file")
	}
	if err := closeFirst(); err != nil {
		t.Fatal(err)
	}
	second, closeSecond, err := openStore(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = closeSecond() }()
	if got := second.List(); len(got) != 1 || got[0].Title != "kept" {
		t.Fatalf("after a restart: %+v", got)
	}
}
