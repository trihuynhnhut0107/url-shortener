package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

const (
	apiEndpoint   = "http://localhost:8080/shorten"
	apiKey        = "super-secret-key-123"
	totalRequests = 5000
	concurrency   = 20
	timeout       = 10 * time.Second
)

type RequestBody struct {
	URL string `json:"url"`
}

func main() {
	client := &http.Client{
		Timeout: timeout,
	}

	jobs := make(chan int, totalRequests)
	var wg sync.WaitGroup

	fmt.Printf("Starting realistic seed process: %d verified URLs requested...\n", totalRequests)

	for w := 0; w < concurrency; w++ {
		wg.Add(1)
		go worker(client, jobs, &wg)
	}

	for i := 0; i < totalRequests; i++ {
		jobs <- i
	}
	close(jobs)

	wg.Wait()
	fmt.Println("\nSeed process completed!")
}

func worker(client *http.Client, jobs <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	for i := range jobs {
		var validURL string

		for {
			u := generateRealisticURL(i)
			if isAccessible(client, u) {
				validURL = u
				break
			}
			time.Sleep(50 * time.Millisecond)
		}

		body := RequestBody{URL: validURL}
		payload, _ := json.Marshal(body)

		req, _ := http.NewRequest("POST", apiEndpoint, bytes.NewBuffer(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-API-KEY", apiKey)

		resp, err := client.Do(req)
		if err != nil {
			log.Printf("API error (i=%d): %v\n", i, err)
			continue
		}
		resp.Body.Close()

		if i%100 == 0 && i != 0 {
			fmt.Printf("Progress: %d/%d valid URLs seeded...\n", i, totalRequests)
		}
	}
}

func isAccessible(client *http.Client, targetURL string) bool {
	// Using a User-Agent makes requests to Wikipedia/YouTube more reliable
	req, _ := http.NewRequest("GET", targetURL, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

func generateRealisticURL(i int) string {
	// Selection of patterns that allow for infinite variations
	patterns := []func(int) string{
		// 1. Google Search
		func(id int) string {
			return fmt.Sprintf("https://www.google.com/search?q=%s+%d", randomWord(), id)
		},
		// 2. Wikipedia (using random string as a plausible page title)
		func(id int) string {
			return fmt.Sprintf("https://en.wikipedia.org/wiki/%s_%d", randomWord(), id)
		},
		// 3. YouTube Results
		func(id int) string {
			return fmt.Sprintf("https://www.youtube.com/results?search_query=%s+%d", randomWord(), id)
		},
		// 4. GitHub Search
		func(id int) string {
			return fmt.Sprintf("https://github.com/search?q=%s&type=repositories&s=%d", randomWord(), id)
		},
	}

	fn := patterns[rand.Intn(len(patterns))]
	return fn(i)
}

func randomWord() string {
	words := []string{"golang", "docker", "postgres", "microservices", "backend", "concurrency", "distributed", "systems", "api", "rest", "grpc", "scalability", "cloud", "devops", "kubernetes"}
	return words[rand.Intn(len(words))]
}

var letters = []rune("abcdefghijklmnopqrstuvwxyz0123456789")

func randomString(n int) string {
	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}
