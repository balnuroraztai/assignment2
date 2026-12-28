package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/balnuroraztai/assignment2/internal/model"
)

func main() {
	const workers = 50
	const requestsPerWorker = 20

	var wg sync.WaitGroup
	var sent atomic.Int64
	var successful atomic.Int64

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			for j := 0; j < requestsPerWorker; j++ {
				pair := model.Pair{
					Key:   fmt.Sprintf("key-%d-%d", id, j),
					Value: fmt.Sprintf("value-%d-%d", id, j),
				}

				body, err := json.Marshal(pair)
				if err != nil {
					log.Println(err)
					continue
				}

				sent.Add(1)

				resp, err := client.Post(
					"http://localhost:8080/data",
					"application/json",
					bytes.NewReader(body),
				)

				if err != nil {
					log.Println(err)
					continue
				}

				if resp.StatusCode == http.StatusCreated {
					successful.Add(1)
				}

				resp.Body.Close()
			}
		}(i)
	}

	wg.Wait()

	fmt.Println("Requests sent:", sent.Load())
	fmt.Println("Successful requests:", successful.Load())

	resp, err := client.Get("http://localhost:8080/stats")
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	var stats model.Stats

	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Server reports:", stats.Requests)
	fmt.Println("Keys:", stats.Keys)
	fmt.Println("Uptime:", stats.UptimeSeconds)
}
