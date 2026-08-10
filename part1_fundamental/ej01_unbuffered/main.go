package main

import "fmt"

func producer(out chan<- int) {
	for i := 1; i <= 10; i++ {
		out <- i
	}
	close(out)
}

func consumer(in <-chan int) {
	for number := range in {
		fmt.Println(number)
	}
}

func main() {
	ch := make(chan int)
	go producer(ch)
	consumer(ch)
}
