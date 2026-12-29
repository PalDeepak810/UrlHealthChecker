package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

type Result struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	err        error
}

func checkAll(ctx context.Context, client *http.Client, urls []string, workers int) []Result{
	jobs := make(chan string, len(urls))
	resultsCh := make(chan Result, len(urls))

	var wg sync.WaitGroup

	for range(workers){
		wg.Add(1)
		go func() {
			defer wg.Done()
			for url := range jobs{
				resultsCh <- checkURL(ctx, client, url)
			}
		}()
	}

	for _, u := range urls{
		jobs <- u
	}

	close(jobs)
	wg.Wait()
	close(resultsCh)

	results := make([]Result, 0, len(urls))

	for res := range resultsCh{
		results = append(results, res)
	}

	return results
}

func checkURL(ctx context.Context, client *http.Client, url string) Result {
	startTime := time.Now()
	result := Result{URL: url}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		result.Duration = time.Since(startTime)
		result.err = err
		return result
	}

	resp, err := client.Do(req)
	result.Duration = time.Since(startTime)
	if err != nil {
		result.err = err
		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode
	return result
}


func runCheck(parentCtx context.Context, client *http.Client, urls []string, workers int, timeout time.Duration){
	ctx, cancel := context.WithTimeout(parentCtx, timeout)
	defer cancel()

	startTime := time.Now()
	fmt.Printf("\n[%s] Running health checks...\n", startTime.Format(time.RFC3339))


	results := checkAll(ctx, client, urls, workers)
	for _, res := range results{
		fmt.Printf("URL: %s\n StatusCode: %v\n Duration: %v\n Error: %v\n", res.URL, res.StatusCode, res.Duration.Round(time.Millisecond), res.err)
	}

	fmt.Printf("time after processing urls: %v\n", time.Since(startTime).Round(time.Millisecond))
}

func main() {
	urls := []string{"https://go.dev", "https://example.com", "https://httpbin.org/status/200", "https://httpbin.org/status/404"}
	
	const(
		workers = 3
		timeout = 5*time.Second
		interval = 10*time.Second
	)

	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client := &http.Client{}


	//Run once immediately on startup.
	runCheck(shutdownCtx, client, urls, workers, timeout)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for{
		select{
		case <-ticker.C:
			runCheck(shutdownCtx, client, urls, workers, timeout)

		case <-shutdownCtx.Done():
			fmt.Println("\nShutdown signal received, existing cleanly.")
			return
		}
	}
}
