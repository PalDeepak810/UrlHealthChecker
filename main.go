package main

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type Result struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	err        error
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

func main() {
	urls := []string{"https://go.dev", "https://example.com", "https://httpbin.org/status/200", "https://httpbin.org/status/404"}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client := &http.Client{}
	startTime := time.Now()

	urlResult := make(chan Result, len(urls))
	for _, u := range urls {
		go func() {
			urlResult <- checkURL(ctx, client, u)
		}()
	}

	for range len(urls) {
		res := <-urlResult
		fmt.Printf("URL: %s\n StatusCode: %v\n Duration: %v\n Error: %v\n", res.URL, res.StatusCode, res.Duration, res.err)
	}

	fmt.Printf("time after processing urls: %v\n", time.Since(startTime).Round(time.Millisecond))
}
