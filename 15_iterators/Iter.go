package main

import (
	"fmt"
	"iter"
)

func countTo(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := 1; i <= n; i++ {
			if !yield(i) { // hand i to the loop body
				return // the loop did `break`, so stop
			}
		}
	}
}

func main() {
	for n := range countTo(5) {
		if n == 4 {
			break
		}
		fmt.Println(n) // 1 2 3
	}
}
