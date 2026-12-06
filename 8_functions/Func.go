package main

import (
	"fmt"
)

func add(nums ...int) int {
	total := 0
	for _, num := range nums {
		total = total + num
	}
	return total

}

func div(a int, b int) (int, int) {
	return a / b, a % b

}

func seq() func() int {
	i := 0

	return func() int {
		i++
		return i
	}
}

func rec(a int) {

	fmt.Println(a)
	if a != 0 {
		rec(a - 1)
	}

}

func main() {

	// l := []int{1, 2, 3, 4, 5}

	// val := add(l...)
	// fmt.Println(val)

	// // q, r := div(12, 5)

	// // closure
	// next := seq()
	// fmt.Println(next())
	// fmt.Println(next())
	// fmt.Println(next())

	rec(10)

}
