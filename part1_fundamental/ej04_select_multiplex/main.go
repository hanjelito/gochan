package main

func merge(a, b <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		for a != nil || b != nil {
			select {
			case value, ok := <-a:
				if !ok {
					a = nil
					continue
				}
				out <- value
			case value, ok := <-b:
				if !ok {
					b = nil
					continue
				}
				out <- value
			}
		}
	}()

	return out
}

func tryReceive(ch <-chan int) (int, bool) {
	select {
	case value, ok := <-ch:
		return value, ok
	default:
		return 0, false
	}
}

func main() {
	a := make(chan int, 2) // main owns and closes a.
	b := make(chan int, 2) // main owns and closes b.

	a <- 1
	a <- 3
	b <- 2
	b <- 4
	close(a)
	close(b)

	for range merge(a, b) {
	}
}
