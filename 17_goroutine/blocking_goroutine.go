// Goroutines
// Channels
// Channel Buffering
// Channel Synchronization
// Channel Directions
// Select

package main

import (
	"fmt"
)

func ping(pings chan<- string, msg string) {
	pings <- msg
}

func pong(pings <-chan string, pongs chan<- string) {
	msg := <-pings
	pongs <- msg
}

func runner(env string, done chan string) {
	for i := 0; i < 3; i++ {
		fmt.Println(env, i)
	}

	done <- "done"
}

func main() {
	// done := make(chan string, 1)
	// go runner("prod", done)

	// <-done

	pings := make(chan string, 1)
	pongs := make(chan string, 1)

	ping(pings, "passed message")
	pong(pings, pongs)
	fmt.Println(<-pongs)

}
