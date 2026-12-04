package main

import "fmt"

func main() {
	a := 2
	if a%2 == 0 {
		fmt.Println("a is even")

	} else {
		fmt.Println("a is odd")
	}

	i := 2
	switch i {
	case 1:
		fmt.Println("this is one")
	case 2:
		fmt.Println("this is 2")
	default:
		fmt.Println("no value found")

	}

	whatAmI := func(i any) {

		switch t := i.(type) {
		case int:
			fmt.Println("int")
		default:
			fmt.Println("no value found", t)

		}
	}

	whatAmI(1)

}
