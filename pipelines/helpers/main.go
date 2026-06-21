package main

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"
)

func CancelOrSend[T any](ctx context.Context, ch chan<- T, val T) bool {
	select {
	case <-ctx.Done():
		return false
	case ch <- val:
		return true
	}
}

func CancelOrReceive[T any](ctx context.Context, in <-chan T) (val T, ok bool) {
	select {
	case <-ctx.Done():
		return
	case val, ok = <-in:
		return
	}
}

func RunStage[IN, OUT any](ctx context.Context, in <-chan IN, transform func(IN) OUT) <-chan OUT {
	out := make(chan OUT)

	go func() {
		defer close(out)
		for {
			val, ok := CancelOrReceive(ctx, in)
			if !ok {
				return
			}

			newVal := transform(val)

			if !CancelOrSend(ctx, out, newVal) {
				return
			}
		}
	}()

	return out
}

func Generate(ctx context.Context) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case out <- rand.IntN(100):
			}
		}
	}()

	return out
}

func Square(n int) int {
	time.Sleep(500 * time.Millisecond)
	return n * n
}

func Double(n int) int {
	time.Sleep(500 * time.Millisecond)
	return n * 2
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	ch1 := Generate(ctx)
	ch2 := RunStage(ctx, ch1, Square)
	ch3 := RunStage(ctx, ch2, Double)

	for val := range ch3 {
		fmt.Println("Output: ", val)
	}
}
