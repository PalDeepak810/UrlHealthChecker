package main

import (
	"context"
	"fmt"
	"net/http"
	"time"
	"sync"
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

func main() {
	urls := []string{"https://go.dev", "https://example.com", "https://httpbin.org/status/200", "https://httpbin.org/status/404"}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client := &http.Client{}
	startTime := time.Now()

	results := checkAll(ctx, client, urls, 3)

	for _, res := range results {
		fmt.Printf("URL: %s\n StatusCode: %v\n Duration: %v\n Error: %v\n",
			res.URL, res.StatusCode, res.Duration.Round(time.Millisecond), res.err)
	}

	fmt.Printf("time after processing urls: %v\n", time.Since(startTime).Round(time.Millisecond))
}
