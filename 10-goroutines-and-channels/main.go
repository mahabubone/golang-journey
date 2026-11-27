// Package main explores goroutines, channels, pipelines, and select.
package main

import (
	"fmt"
	"time"
)

// generate sends the numbers in its own goroutine and closes the channel when
// it is done. Receiving with range stops only after the close.
func generate(nums ...int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		for _, n := range nums {
			out <- n
		}
	}()

	return out
}

// square is a pipeline stage: it reads from in and writes to its own channel.
// The directional types document which side may send and which may receive.
func square(in <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		for n := range in {
			out <- n * n
		}
	}()

	return out
}

// collect drains a channel into a slice.
func collect(in <-chan int) []int {
	var values []int

	for n := range in {
		values = append(values, n)
	}

	return values
}

// sum drains a channel into a single number.
func sum(in <-chan int) int {
	total := 0

	for n := range in {
		total += n
	}

	return total
}

// pipeline wires three stages together.
func pipeline(nums ...int) int {
	return sum(square(generate(nums...)))
}

// buffered shows the point of buffering: two sends complete before anyone
// receives. A third send would block until a receiver made room.
func buffered() []int {
	ch := make(chan int, 2)

	ch <- 1
	ch <- 2
	close(ch)

	return collect(ch)
}

// trySend uses select with default so a full channel does not block.
func trySend(ch chan<- int, value int) bool {
	select {
	case ch <- value:
		return true
	default:
		return false
	}
}

// firstValue takes the first available value from either channel, or gives up
// after a timeout. Without the time case, select would wait forever.
func firstValue(a, b <-chan int) (int, bool) {
	select {
	case v := <-a:
		return v, true
	case v := <-b:
		return v, true
	case <-time.After(50 * time.Millisecond):
		return 0, false
	}
}

func main() {
	fmt.Println("generated:", collect(generate(1, 2, 3)))
	fmt.Println("squared:", collect(square(generate(2, 3, 4))))
	fmt.Println("pipeline sum of squares:", pipeline(1, 2, 3, 4))

	fmt.Println("buffered:", buffered())

	ch := make(chan int, 1)
	fmt.Println("trySend first:", trySend(ch, 10))
	fmt.Println("trySend second:", trySend(ch, 20))
	fmt.Println("received:", <-ch)

	a := make(chan int, 1)
	b := make(chan int, 1)
	a <- 7
	got, ok := firstValue(a, b)
	fmt.Println("firstValue:", got, ok)

	emptyA := make(chan int)
	emptyB := make(chan int)
	got, ok = firstValue(emptyA, emptyB)
	fmt.Println("firstValue timeout:", got, ok)
}
