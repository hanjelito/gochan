package main

import (
	"testing"
)

func TestMergeReceivesAllValuesAndCloses(t *testing.T) {
	a := make(chan int, 3) // This test owns and closes a.
	b := make(chan int, 2) // This test owns and closes b.

	a <- 1
	a <- 3
	a <- 5
	b <- 2
	b <- 4
	close(a)
	close(b)

	got := make(map[int]int)
	for value := range merge(a, b) {
		got[value]++
	}

	for value := 1; value <= 5; value++ {
		if got[value] != 1 {
			t.Errorf("value %d received %d times, want 1", value, got[value])
		}
	}
}

func TestMergeWithAlreadyClosedInput(t *testing.T) {
	a := make(chan int)    // This test owns and closes a.
	b := make(chan int, 1) // This test owns and closes b.
	close(a)
	b <- 42
	close(b)

	values := merge(a, b)
	value, ok := <-values
	t.Logf("received value=%d, channel open=%t", value, ok)
	if !ok || value != 42 {
		t.Fatalf("first receive = (%d, %t), want (42, true)", value, ok)
	}

	_, ok = <-values
	if ok {
		t.Fatal("merge output remains open after both inputs close")
	}
}

func TestTryReceive(t *testing.T) {
	ch := make(chan int, 1) // This test owns and closes ch.

	if _, ok := tryReceive(ch); ok {
		t.Fatal("tryReceive reported a value from an empty channel")
	}

	ch <- 7
	value, ok := tryReceive(ch)
	if !ok || value != 7 {
		t.Fatalf("tryReceive = (%d, %t), want (7, true)", value, ok)
	}

	close(ch)
}
