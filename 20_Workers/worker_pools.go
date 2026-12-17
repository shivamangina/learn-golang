package main

import (
	"fmt"
	"time"
)

func worker(id int, jobs <-chan int, results chan<- int) {

	for i := range jobs {
		fmt.Println("worker: ", i, "started")
		time.Sleep(time.Second)
		fmt.Println("worker: ", i, " ended")

		results <- i * 2
	}

}

func main() {
	const numJobs = 3
	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	for i := 0; i <= 3; i++ {
		go worker(i, jobs, results)

	}

	for i := 0; i <= 3; i++ {
		jobs <- i

	}
	close(jobs)

	for a := 1; a <= 3; a++ {
		<-results
	}

}
