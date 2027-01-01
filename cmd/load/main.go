package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

func main() {
	const workers = 50
	const perWorker = 20

	var wg sync.WaitGroup
	client := &http.Client{}

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < perWorker; j++ {
				body := fmt.Sprintf(`{"key":"k-%d-%d","value":"v-%d-%d"}`, id, j, id, j)
				resp, err := client.Post("http://localhost:8080/data", "application/json", bytes.NewBufferString(body))
				if err != nil {
					fmt.Printf("post error: %v\n", err)
					continue
				}
				_ = resp.Body.Close()
			}
		}(i)
	}

	wg.Wait()
	sent := workers * perWorker

	resp, err := client.Get("http://localhost:8080/stats")
	if err != nil {
		fmt.Printf("stats error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var stats struct {
		Requests int64 `json:"requests"`
		Keys     int   `json:"keys"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		fmt.Printf("decode error: %v\n", err)
		return
	}

	fmt.Printf("Requests sent: %d\n", sent)
	fmt.Printf("/stats reports: %d requests, %d keys\n", stats.Requests, stats.Keys)
}
