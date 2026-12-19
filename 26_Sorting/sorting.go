package main

import (
	"fmt"
	"slices"
)

func main() {

	s := []int{1, 2, 4, 5, 3, 2}

	// slices.Sort(s)

	fmt.Println(s)

	slices.SortFunc(s, func(a int, b int) int {
		return b - a
	})

	fmt.Println(s)

}
