package main

import (
	"time"
)

type timeoutError struct{}

func (timeoutError) Error() string {
	return "timeout"
}

func withTimeout(work <-chan string, d time.Duration) (string, error) {
	select {
	case result := <-work:
		return result, nil
	case <-time.After(d):
		return "", timeoutError{}
	}
}

func main() {
	fastWork := make(chan string, 1)
	fastWork <- "work completed"

	result, err := withTimeout(fastWork, time.Second)
	if err != nil {
		println("Error:", err.Error())
	} else {
		println("Result:", result)
	}

	slowWork := make(chan string, 1)
	go func() {
		time.Sleep(200 * time.Millisecond)
		slowWork <- "work completed"
	}()

	result, err = withTimeout(slowWork, 20*time.Millisecond)
	if err != nil {
		println("Error:", err.Error())
	} else {
		println("Result:", result)
	}
}
