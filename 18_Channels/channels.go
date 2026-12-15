package main

import "fmt"

func main() {
	jobs := make(chan int, 5)

	go func() {
		for i := 1; i <= 3; i++ {
			jobs <- i
		}
		close(jobs)
	}()

	for j := range jobs {

		fmt.Println("received job", j)

	}

}
