package concurrency

import (
	"fmt"
	"sync"
)

func RunDemo() {
	jobs := make(chan int, 5)
	results := make(chan int, 5)

	var waitGroup sync.WaitGroup
	var mutex sync.Mutex
	completed := 0

	for worker := 1; worker <= 3; worker++ {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			for number := range jobs {
				result := number * 2

				mutex.Lock()
				completed++
				mutex.Unlock()

				results <- result
			}
		}()
	}

	for number := 1; number <= 5; number++ {
		jobs <- number
	}
	close(jobs)

	waitGroup.Wait()
	close(results)

	for result := range results {
		fmt.Println("Result:", result)
	}

	fmt.Println("Completed jobs:", completed)
}
