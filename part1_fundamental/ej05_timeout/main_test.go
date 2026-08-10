package main

import (
	"testing"
	"time"
)

func TestWithTimeout(t *testing.T) {
	work := make(chan string, 1)

	go func() {
		time.Sleep(200 * time.Millisecond)
		work <- "result"
	}()

	result, err := withTimeout(work, 20*time.Millisecond)
	if err == nil {
		t.Fatal("expected a timeout error")
	}

	if result != "" {
		t.Fatalf("expected an empty result, got %q", result)
	}
}

func TestWithTimeoutReturnsResult(t *testing.T) {
	work := make(chan string, 1)
	work <- "result"

	result, err := withTimeout(work, time.Second)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result != "result" {
		t.Fatalf("expected %q, got %q", "result", result)
	}
}
