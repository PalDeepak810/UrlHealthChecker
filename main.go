package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)


func main(){
	 url := "https://leetcode.com/problemset/"

	 resp, err := http.Get(url)
	 if err != nil{
		log.Fatal(err)
	 }

	 defer resp.Body.Close()

	 body, err := io.ReadAll(resp.Body)
	 if err != nil{
		log.Fatal(err)
	 }

	fmt.Printf("whole page response: %s\nStatus: %s\nURL: %s\n", string(body), resp.Status, resp.Request.URL)
}