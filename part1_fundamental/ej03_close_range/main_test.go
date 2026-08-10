package main

import (
	"testing"
)

func TestStreamEmitsNValuesAndCloses(t *testing.T) {
	count := 0

	for value := range stream(3) {
		want := count + 1
		t.Logf("received value and want: %d:%d", value, want)
		if value != want {
			t.Fatalf("value %d: got %d, want %d", count, value, want)
		}
		count++
	}

	if count != 3 {
		t.Fatalf("stream emitted %d values, want 3", count)
	}
}

func TestReceiveFromClosedChannel(t *testing.T) {
	ch := stream(0)
	for range ch {
	}

	value, ok := <-ch
	if ok {
		t.Fatal("receive from closed channel returned ok=true")
	}
	if value != 0 {
		t.Fatalf("receive from closed channel returned %d, want zero value", value)
	}
}

func TestSendToClosedChannelPanics(t *testing.T) {
	ch := make(chan int) // This test owns and closes ch.
	close(ch)

	defer func() {
		if recover() == nil {
			t.Fatal("send to closed channel did not panic")
		}
	}()

	ch <- 1 //panic
}
