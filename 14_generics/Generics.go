package main

import "fmt"

// create a sliceIndex function
// for all the types

type Number interface {
	~int | ~int32 | ~int64 | ~float32 | ~float64
}

func filter[T Number](a []T, start int, end int) []T {
	part := a[start:end]
	return part

}

func main() {
	arr := []int{1, 2, 3, 4, 5}
	floatArr := []float32{1.0, 3.0, 5.0, 6.0}

	fil := filter(floatArr, 2, 4)
	fil2 := filter(arr, 2, 4)

	fmt.Println(fil, fil2)

}
