package main

import (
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

func checkURL(url string) Result {
	startTime := time.Now()

	resp, err := http.Get(url)
	if err != nil {
		defer resp.Body.Close()
		return Result{URL: url, StatusCode: 0, Duration: time.Since(startTime), err: err}
	}

	return Result{URL: url, StatusCode: resp.StatusCode, Duration: time.Since(startTime), err: nil}
}

func main() {
	url := []string{"https://go.dev", "https://example.com", "https://httpbin.org/status/200", "https://httpbin.org/status/404"}

	startTime := time.Now()
	for _, u := range url {
		result := checkURL(u)
		fmt.Printf("URL: %s\n StatusCode: %v\n Duration: %v\n Error: %v\n", result.URL, result.StatusCode, result.Duration, result.err) 
	}

	fmt.Printf("time after processing urls: %v\n", time.Since(startTime).Round(time.Millisecond))
}
