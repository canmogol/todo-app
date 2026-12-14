// Command server runs the backend until it gets SIGINT or SIGTERM.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"backend/internal/api"
	"backend/internal/config"
	"backend/internal/filestore"
	"backend/internal/store"
)

// maxHeaderBytes bounds a request's headers (431 past it).
const maxHeaderBytes = 16 << 10

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	todos, closeStore, err := openStore(cfg)
	if err != nil {
		return err
	}
	defer func() {
		if err := closeStore(); err != nil {
			logger.Error("closing the data file", "error", err)
		}
	}()
	server := newServer(cfg, api.New(api.Options{
		Store:          todos,
		Limits:         cfg.Limits,
		AllowedOrigins: cfg.AllowedOrigins,
		AllowedHosts:   cfg.AllowedHosts,
	}))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			logger.Error("shutdown", "error", err)
		}
	}()
	dataFile := cfg.DataFile
	if dataFile == "" {
		dataFile = "none (in memory)"
	}
	logger.Info("listening", "addr", cfg.Addr, "allowedOrigins", cfg.AllowedOrigins, "allowedHosts", cfg.AllowedHosts,
		"dataFile", dataFile)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	<-stopped // every request has its answer, so no save is cut short when the data file is let go
	return nil
}

// openStore picks the store: in memory for DATA_FILE=none, else the data file, read at start and rewritten on every
// change. The returned function lets another server take the file.
func openStore(cfg config.Config) (store.Store, func() error, error) {
	if cfg.DataFile == "" {
		return store.NewMemory(cfg.Limits.MaxTodos, time.Now), func() error { return nil }, nil
	}
	file, state, err := filestore.Open(cfg.DataFile, filestore.Limits{MaxTodos: cfg.Limits.MaxTodos,
		MaxTitleLength: cfg.Limits.MaxTitleLength})
	if err != nil {
		return nil, nil, err
	}
	saved, err := store.NewSaved(cfg.Limits.MaxTodos, time.Now, state, file.Save)
	if err != nil {
		_ = file.Close()
		return nil, nil, fmt.Errorf("data file %s: %w; nothing was changed", cfg.DataFile, err)
	}
	return saved, file.Close, nil
}

// newServer is the HTTP server with every limit from the settings: reading a request, writing its answer, an idle
// connection and the size of the headers are each bounded.
func newServer(cfg config.Config, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: cfg.ReadTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
	}
}
