package main

func stream(n int) <-chan int {
	ch := make(chan int, n) // The producer goroutine owns and closes ch.

	go func() {
		defer close(ch)
		for i := 1; i <= n; i++ {
			ch <- i
		}
	}()

	return ch
}

func main() {
	for range stream(10) {
	}
}
