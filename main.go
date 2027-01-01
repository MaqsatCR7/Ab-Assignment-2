package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/MaqsatCR7/assignment2/internal/server"
	"github.com/MaqsatCR7/assignment2/internal/store"
	"github.com/MaqsatCR7/assignment2/internal/worker"
)

func main() {
	// D1 Catch SIGINT and SIGTERM signals
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Create store, server, and background worker
	kvStore := store.NewStore[string, string]()
	srv := server.New(kvStore)
	w := worker.New(5*time.Second, func() (int64, int) {
		return srv.Requests(), srv.KeysCount()
	})

	// Start the background worker in its own goroutine
	go w.Start()

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: srv.Handler(),
	}

	// Start HTTP server in a goroutine so main can wait for the OS signal
	go func() {
		fmt.Println("server listening on :8080")
		err := httpServer.ListenAndServe()
		// D3: ErrServerClosed is expected on graceful shutdown.
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Printf("server error: %v\n", err)
		}
	}()

	// Block until SIGINT or SIGTERM is received
	<-ctx.Done()
	fmt.Println("\nshutdown signal received, stopping...")

	// D2 Stop the worker and gracefully shut down the HTTP server
	w.Stop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		fmt.Printf("http shutdown error: %v\n", err)
	}

	fmt.Println("server stopped cleanly")
}
