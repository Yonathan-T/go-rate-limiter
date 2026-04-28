package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	url := "http://127.0.0.1:8080/"

	for i := 1; i <= 50; i++ {
		res, err := http.Get(url)
		if err != nil {
			log.Println(err)
			return
		}

		color := "\033[32m" // Green for success
		if res.StatusCode == http.StatusTooManyRequests {
			color = "\033[31m" // Red for rejected
		}
		fmt.Printf("Request %2d: %sStatus %d\033[0m\n", i, color, res.StatusCode)
		time.Sleep(200 * time.Millisecond)
	}
}
