package checker

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckURL_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	res := CheckURL(context.Background(), server.Client(), server.URL)

	if res.Err != nil {
		t.Fatalf("expected no error, got %v", res.Err)
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, res.StatusCode)
	}
	if res.URL != server.URL {
		t.Errorf("expected URL %q, got %q", server.URL, res.URL)
	}
}

func TestCheckURL_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	res := CheckURL(context.Background(), server.Client(), server.URL)

	if res.Err != nil {
		t.Fatalf("expected no error on 404 response, got %v", res.Err)
	}
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, res.StatusCode)
	}
}

func TestCheckURL_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	res := CheckURL(ctx, server.Client(), server.URL)

	if res.Err == nil {
		t.Fatal("expected timeout error, got nil")
	}
}

func TestCheckAll(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/missing", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	urls := []string{
		server.URL + "/ok",
		server.URL + "/missing",
		server.URL + "/ok",
	}

	expected := map[string]int{
		server.URL + "/ok":      http.StatusOK,
		server.URL + "/missing": http.StatusNotFound,
	}

	results := CheckAll(context.Background(), server.Client(), urls, 2)

	if len(results) != len(urls) {
		t.Fatalf("expected %d results, got %d", len(urls), len(results))
	}

	for _, res := range results {
		if res.Err != nil {
			t.Errorf("URL %q returned unexpected error: %v", res.URL, res.Err)
		}
		if want := expected[res.URL]; res.StatusCode != want {
			t.Errorf("URL %q: expected status %d, got %d", res.URL, want, res.StatusCode)
		}
	}
}

func BenchmarkCheckAll(b *testing.B) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	urls := []string{
		server.URL, server.URL, server.URL, server.URL,
		server.URL, server.URL, server.URL, server.URL,
	}
	client := server.Client()
	ctx := context.Background()

	// On Go 1.24+, for b.Loop() automatically handles setup timing
	// and prevents compiler dead-code elimination.
	for b.Loop() {
		CheckAll(ctx, client, urls, 3)
	}
}

func BenchmarkCheckAll_Workers(b *testing.B) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	urls := make([]string, 20)
	for i := range urls {
		urls[i] = server.URL
	}
	client := server.Client()
	ctx := context.Background()

	for _, workers := range []int{1, 3, 5, 10} {
		b.Run(fmt.Sprintf("workers_%d", workers), func(b *testing.B) {
			for b.Loop() {
				CheckAll(ctx, client, urls, workers)
			}
		})
	}
}
