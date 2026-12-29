package checker

import (
	"time"
	"context"
	"net/http"
	"sync"
)

type Result struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Err        error
}



func CheckAll(ctx context.Context, client *http.Client, urls []string, workers int) []Result{
	jobs := make(chan string, len(urls))
	resultsCh := make(chan Result, len(urls))

	var wg sync.WaitGroup

	for range(workers){
		wg.Add(1)
		go func() {
			defer wg.Done()
			for url := range jobs{
				resultsCh <- CheckURL(ctx, client, url)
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


func CheckURL(ctx context.Context, client *http.Client, url string) Result {
	startTime := time.Now()
	result := Result{URL: url}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		result.Duration = time.Since(startTime)
		result.Err = err
		return result
	}

	resp, err := client.Do(req)
	result.Duration = time.Since(startTime)
	if err != nil {
		result.Err = err
		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode
	return result
}

