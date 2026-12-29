package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"urlhealthchecker/internal/api"
	"urlhealthchecker/internal/checker"
)

func runCheck(parentCtx context.Context, client *http.Client, urls []string, workers int, timeout time.Duration) {
	ctx, cancel := context.WithTimeout(parentCtx, timeout)
	defer cancel()

	startTime := time.Now()
	fmt.Printf("\n[%s] Running health checks...\n", startTime.Format(time.RFC3339))

	results := checker.CheckAll(ctx, client, urls, workers)
	for _, res := range results {
		fmt.Printf("URL: %s\n StatusCode: %v\n Duration: %v\n Error: %v\n", res.URL, res.StatusCode, res.Duration.Round(time.Millisecond), res.Err)
	}

	fmt.Printf("time after processing urls: %v\n", time.Since(startTime).Round(time.Millisecond))
}

func main() {
	urls := []string{"https://go.dev", "https://example.com", "https://httpbin.org/status/200", "https://httpbin.org/status/404"}

	const (
		workers  = 3
		timeout  = 5 * time.Second
		interval = 10 * time.Second
	)

	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	//Start the HTTP server in the background
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           api.NewRouter(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		fmt.Println("HTTP server listening on http://localhost:8080")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		}
	}()

	client := &http.Client{}

	//Run once immediately on startup.
	runCheck(shutdownCtx, client, urls, workers, timeout)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			runCheck(shutdownCtx, client, urls, workers, timeout)

		case <-shutdownCtx.Done():
			fmt.Println("\nShutdown signal received, shutting down server...")
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			if err := srv.Shutdown(ctx); err != nil {
				fmt.Fprintf(os.Stderr, "graceful shutdown failed: %v\n", err)
			}
			fmt.Println("Exited cleanly.")
			return
		}
	}

}
