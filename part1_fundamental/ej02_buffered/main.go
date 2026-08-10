package main

import (
	"log"
	"time"
)

func producer(out chan<- int) {
	for i := 1; i <= 10; i++ {
		log.Printf("producer: attempting to send %d", i)
		out <- i
		log.Printf("producer: sent %d", i)
	}
	close(out)
}

func consumer(in <-chan int) {
	for {
		time.Sleep(time.Second)
		number, ok := <-in
		if !ok {
			return
		}
		log.Printf("consumer received %d", number)
	}
}

func demoBuffered(size int) {
	log.Printf("--- buffer size=%d ---", size)
	ch := make(chan int, size) // producer owns and closes ch.
	go producer(ch)
	consumer(ch)
}

func main() {
	demoBuffered(0)
	demoBuffered(3)
}
