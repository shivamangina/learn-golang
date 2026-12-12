// // Goroutines
// // Channels
// // Channel Buffering
// // Channel Synchronization
// // Channel Directions
// // Select

// package main

// import (
// 	"fmt"
// 	"time"
// )

// func runner(env string) {
// 	for i := 0; i < 3; i++ {
// 		fmt.Println(env, i)
// 	}
// }

// func main() {
// 	runner("direct")

// 	go runner("goroutine")

// 	go func(env string) {
// 		for i := 0; i < 3; i++ {
// 			fmt.Println(env, i)
// 		}
// 	}("anon")

// 	time.Sleep(time.Second)
// 	fmt.Println("done")

// 	messages := make(chan string, 2)

// 	go func() {
// 		messages <- "ping"
// 		messages <- "buffered"
// 	}()

// 	msg := <-messages
// 	msg2 := <-messages

// 	fmt.Println(msg)
// 	fmt.Println(msg2)

// }
