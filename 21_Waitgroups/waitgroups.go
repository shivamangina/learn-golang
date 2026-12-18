package main

import (
	"fmt"
	"sync"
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
	var wg sync.WaitGroup
	const numJobs = 3
	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	for w := 1; w <= 3; w++ {
		wg.Go(func() {
			worker(w, jobs, results)
		})
	}

	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs) // lets each worker's range loop end, so the worker can finish

	wg.Wait() // waits until every worker has returned
	close(results)

	for r := range results {
		fmt.Println("result:", r)
	}

}
