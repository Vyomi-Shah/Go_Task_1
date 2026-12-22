package concurrency

import "sync"

func CountWithMutex(increments int) int {
	var mutex sync.Mutex
	count := 0
	var waitGroup sync.WaitGroup

	for i := 0; i < increments; i++ {
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			mutex.Lock()
			count++
			mutex.Unlock()
		}()
	}

	waitGroup.Wait()
	return count
}

func CountWithChannel(increments int) int {
	updates := make(chan int)
	done := make(chan int, 1)

	go func() {
		count := 0
		for update := range updates {
			count += update
		}
		done <- count
	}()

	for i := 0; i < increments; i++ {
		updates <- 1
	}
	close(updates)
	return <-done
}
