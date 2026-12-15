// Goroutines
// Channels
// Channel Buffering
// Channel Synchronization
// Channel Directions
// Select

package main

import (
	"fmt"
	"time"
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

	// pings := make(chan string, 1)
	// pongs := make(chan string, 1)

	// ping(pings, "passed message")
	// pong(pings, pongs)
	// fmt.Println(<-pongs)

	c1 := make(chan string)
	c2 := make(chan string)

	go func() {
		time.Sleep(1 * time.Second)
		c1 <- "one"
	}()
	go func() {
		time.Sleep(4 * time.Second)
		c2 <- "two"
	}()

	for range 2 {

		select {
		case msg := <-c1:
			fmt.Println(msg)
		case msg := <-c2:
			fmt.Println(msg)
		case <-time.After(3 * time.Second):
			fmt.Println("timeout 2")
		default:
			fmt.Println("No activity")

		}

	}

	fmt.Println("Last line")

}
