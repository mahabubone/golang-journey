// Package main explores context: cancellation, deadlines, and request values.
package main

import (
	"context"
	"fmt"
	"time"
)

type userKey struct{}

// withUser stores a request-scoped value under a private key type.
func withUser(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, userKey{}, id)
}

// userFrom reads the value back with a safe type assertion.
func userFrom(ctx context.Context) string {
	id, _ := ctx.Value(userKey{}).(string)
	return id
}

// worker squares jobs until the context is canceled or the jobs run out.
// Every blocking operation also listens for ctx.Done().
func worker(ctx context.Context, jobs <-chan int, out chan<- int, delay time.Duration) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case job, ok := <-jobs:
			if !ok {
				return nil
			}

			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return ctx.Err()
			}

			select {
			case out <- job * job:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
}

// run wires a job feeder and a worker together, stopping when ctx is done.
func run(ctx context.Context, delay time.Duration, jobs ...int) ([]int, error) {
	jobCh := make(chan int)
	out := make(chan int)

	go func() {
		defer close(jobCh)

		for _, job := range jobs {
			select {
			case jobCh <- job:
			case <-ctx.Done():
				return
			}
		}
	}()

	go func() {
		defer close(out)
		_ = worker(ctx, jobCh, out, delay)
	}()

	var results []int
	for {
		select {
		case <-ctx.Done():
			return results, ctx.Err()
		case value, ok := <-out:
			if !ok {
				return results, nil
			}

			results = append(results, value)
		}
	}
}

func main() {
	results, err := run(context.Background(), 0, 1, 2, 3, 4)
	fmt.Println("complete:", results, err)

	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	results, err = run(cancelCtx, 0, 1, 2, 3)
	fmt.Println("canceled:", results, err)

	timeoutCtx, stop := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer stop()
	results, err = run(timeoutCtx, 20*time.Millisecond, 1, 2, 3, 4, 5)
	fmt.Println("timeout:", results, err)

	fmt.Println("user:", userFrom(withUser(context.Background(), "ada")))
}
