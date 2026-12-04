package main

import "fmt"

func main() {
	//
	for i := 0; i < 3; i++ {
		fmt.Print(i)
	}

	// range
	for i := range 5 {
		fmt.Print(i)
	}

	// while
	for true {
		fmt.Println("looping")
		break
	}

	i := 0
	for i < 3 {
		fmt.Println(i)
		i++
	}

}
