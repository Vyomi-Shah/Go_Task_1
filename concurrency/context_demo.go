package concurrency

import (
	"context"
	"errors"
	"time"
)

func SimulatedDatabaseCall(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func RunCancelableWorker(ctx context.Context, jobs <-chan int, results chan<- int) {
	for {
		select {
		case <-ctx.Done():
			return
		case job, open := <-jobs:
			if !open {
				return
			}
			select {
			case results <- job * 2:
			case <-ctx.Done():
				return
			}
		}
	}
}

func WaitForResult(result <-chan string, timeout time.Duration) (string, error) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case value := <-result:
		return value, nil
	case <-timer.C:
		return "", errors.New("operation timed out")
	}
}
