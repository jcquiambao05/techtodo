// Command techtodo runs the TechTodo application.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/jcquiambao05/techtodo/content"
	"github.com/jcquiambao05/techtodo/internal/question"
	"github.com/jcquiambao05/techtodo/internal/server"
	"github.com/jcquiambao05/techtodo/internal/store"
	"github.com/jcquiambao05/techtodo/web"
)

// addr uses 127.0.0.1, so only this computer can reach the app.
const addr = "127.0.0.1:7070"

func main() {
	dbPath := flag.String("db", "", "database file (default: techtodo/techtodo.db in the user data directory)")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *dbPath); err != nil {
		log.Fatal(err)
	}
}

// run serves the app until ctx is cancelled.
func run(ctx context.Context, dbPath string) (err error) {
	if dbPath == "" {
		if dbPath, err = defaultDBPath(); err != nil {
			return err
		}
	}
	questions, err := question.Load(content.Files)
	if err != nil {
		return err
	}
	answers, err := store.Open(dbPath)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, answers.Close()) }()

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Handler:           server.New(web.Files(), questions, answers),
		ReadHeaderTimeout: 5 * time.Second,
	}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(listener) }()
	log.Printf("TechTodo is running at http://%s (database: %s)", addr, dbPath)

	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}
	// ctx is already cancelled, so open requests get a new time limit.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func defaultDBPath() (string, error) {
	dir := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dir, "techtodo", "techtodo.db"), nil
}
