package main

import "fmt"

func zeroval(ival int) {
	ival = 0

}

func zeropoint(iptr *int) {
	*iptr = 0
}

func main() {
	i := 1
	fmt.Println("initial:", i)

	zeroval(i)
	fmt.Println("zeroval:", i)

	zeropoint(&i)
	fmt.Println("zeroptr:", i)
	fmt.Println("pointer:", &i)

	p := new(42)
	fmt.Println("value at *p:", *p)

	zeropoint(p)
	fmt.Println("value at *p:", *p)

}
