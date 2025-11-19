package channel

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

func rateLimiter(ctx context.Context, limit int) <-chan struct{}{
	tokens := make(chan struct{}, limit)

	go func(){
		ticker := time.NewTicker(time.Second / time.Duration(limit))
		defer ticker.Stop()

		for{
			select{
			case <- ctx.Done():
				close(tokens)
				return
			case <- ticker.C:
				tokens <- struct{}{}
			}
		}
	}()
	return tokens
}

func worker(ctx context.Context, id int, jobs <-chan string, tokens <-chan struct{}, results chan<- string, wg *sync.WaitGroup){
	defer wg.Done()

	for{
		select{
		case <-ctx.Done():
			fmt.Printf("[Worker %d] Cancelled\n", id)
			return
		case url, ok := <-jobs:
			if !ok{
				return
			}

			select{
			case <-ctx.Done():
				return
			case _, ok := <-tokens:
				if !ok{
					return
				}
			}

			fmt.Printf("[Worker %d] Downloading %s\n", id, url)

			err := downloadImage(url)
			if err != nil{
				results <- fmt.Sprintf("Failed: %s (%v)", url, url)
			}

			results <- fmt.Sprintf("Sucess: %s", url)
		}
	}
}

func downloadImage(url string)error{
	resp, err := http.Get(url)
	if err != nil{
		return err
	}
	defer resp.Body.Close()

	parts := strings.Split(url, "/")
	filename := parts[len(parts)-1]
	if !strings.Contains(filename, ".") {
		filename += ".jpeg"
	}

	file, err := os.Create(filename)
	if err != nil{
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	return err
}

func MainBufferedChannel(){
	urls := []string{
		"https://picsum.photos/200",
		"https://picsum.photos/300",
		"https://picsum.photos/400",
		"https://picsum.photos/500",
		"https://picsum.photos/200",
		"https://picsum.photos/200",
		"https://picsum.photos/200",
		"https://picsum.photos/200",
	}

	// Cancel in 5 seconds
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	jobs := make(chan string, len(urls))
	results := make(chan string, len(urls))

	var wg sync.WaitGroup

	// Create rate limiter → 2 downloads per second
	tokens := rateLimiter(ctx, 2)

	// Spawn workers
	numWorkers := 3
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go worker(ctx, i, jobs, tokens, results, &wg)
	}

	// Send URLs
	for _, url := range urls {
		jobs <- url
	}
	close(jobs)

	// Close results after workers done
	go func() {
		wg.Wait()
		close(results)
	}()

	// Read results
	for r := range results {
		fmt.Println(r)
	}

	fmt.Println("All operations completed")
}