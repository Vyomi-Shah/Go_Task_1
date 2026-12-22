package concurrency

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSimulatedDatabaseCallStopsOnTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()

	err := SimulatedDatabaseCall(ctx, time.Second)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
}

func TestCancelableWorkerStopsWhenContextIsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	jobs := make(chan int)
	results := make(chan int)
	done := make(chan struct{})

	cancel()
	go func() {
		RunCancelableWorker(ctx, jobs, results)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker did not stop after cancellation")
	}
}

func TestWaitForResultTimesOut(t *testing.T) {
	result := make(chan string)
	_, err := WaitForResult(result, 5*time.Millisecond)
	if err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestMutexAndChannelCounters(t *testing.T) {
	const increments = 100
	if got := CountWithMutex(increments); got != increments {
		t.Fatalf("mutex counter = %d, want %d", got, increments)
	}
	if got := CountWithChannel(increments); got != increments {
		t.Fatalf("channel counter = %d, want %d", got, increments)
	}
}
