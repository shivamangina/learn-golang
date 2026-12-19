package main

import (
	"fmt"
	"sync"
)

type incOp struct {
	name string
	done chan struct{}
}

type readOp struct {
	resp chan map[string]int
}

func main() {
	incs := make(chan incOp)
	reads := make(chan readOp)

	var wg sync.WaitGroup

	go func() {
		counters := map[string]int{"a": 0, "b": 0}

		for {
			select {
			case op := <-incs:
				counters[op.name]++
				close(op.done)

			case op := <-reads:
				snapshot := make(map[string]int, len(counters))
				for k, v := range counters {
					snapshot[k] = v
				}

				op.resp <- snapshot
			}
		}

	}()

	doIncrement := func(name string, n int) {

		for range n {
			op := incOp{name: name, done: make(chan struct{})}
			incs <- op
			<-op.done
		}
	}

	wg.Go(func() { doIncrement("a", 1000) })
	wg.Go(func() {
		doIncrement("a", 10000)
	})
	wg.Go(func() {
		doIncrement("b", 10000)
	})

	wg.Wait()

	read := readOp{resp: make(chan map[string]int)}
	reads <- read
	fmt.Println(<-read.resp)

}
