package main

import (
	"fmt"
)

// Adding this Error method makes argError implement the error interface.
type argError struct {
	arg     int
	message string
}

func (e *argError) Error() string {
	return fmt.Sprintf("%d - %s", e.arg, e.message)
}

func create(arg int) (int, error) {

	if arg < 0 {
		return 0, &argError{arg, "can't work with it"}
	}

	return arg + 3, nil
}

func main() {
	value, err := create(1)

	if err == nil {
		fmt.Println(value)

	} else {
		fmt.Print(err)
	}

}

// errors
// custom errors
