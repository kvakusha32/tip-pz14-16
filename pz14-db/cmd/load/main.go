package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"sync"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run ./cmd/load URL [requests] [concurrency]")
		return
	}
	url := os.Args[1]
	total := 200
	workers := 10
	if len(os.Args) > 2 {
		total, _ = strconv.Atoi(os.Args[2])
	}
	if len(os.Args) > 3 {
		workers, _ = strconv.Atoi(os.Args[3])
	}
	if total < 1 || workers < 1 {
		panic("requests and concurrency must be positive")
	}
	jobs := make(chan int)
	lat := make(chan time.Duration, total)
	var wg sync.WaitGroup
	var mu sync.Mutex
	fails := 0
	client := &http.Client{Timeout: 30 * time.Second}
	start := time.Now()
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				t := time.Now()
				resp, e := client.Get(url)
				if e == nil {
					_, e = io.Copy(io.Discard, resp.Body)
					resp.Body.Close()
					if resp.StatusCode != 200 {
						e = fmt.Errorf("HTTP %d", resp.StatusCode)
					}
				}
				if e != nil {
					mu.Lock()
					fails++
					mu.Unlock()
				}
				lat <- time.Since(t)
			}
		}()
	}
	for i := 0; i < total; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	elapsed := time.Since(start)
	close(lat)
	values := []time.Duration{}
	for v := range lat {
		values = append(values, v)
	}
	sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
	p := func(pct int) time.Duration { return values[(len(values)*pct+99)/100-1] }
	fmt.Printf("requests=%d concurrency=%d elapsed=%s RPS=%.2f p95=%s p99=%s errors=%d error_rate=%.2f%%\n", total, workers, elapsed, float64(total)/elapsed.Seconds(), p(95), p(99), fails, float64(fails)*100/float64(total))
}
