package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)


func main(){
	 url := []string{"https://go.dev", "https://example.com", "https://httpbin.org/status/200", "https://httpbin.org/status/404"}

	 startTime := time.Now()
	 for _, u := range(url){
		resp, err := http.Get(u)
		if err != nil {
			log.Printf(err.Error())
			continue
		}
		fmt.Printf("Status: %s\nURL: %s\n", resp.Status, resp.Request.URL)
		defer resp.Body.Close()
	 }

	 fmt.Printf("time afetr processing urls: %v\n", startTime)
}