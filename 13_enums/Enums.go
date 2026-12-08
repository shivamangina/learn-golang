package main

import "fmt"

type OrderStatus int

const (
	created OrderStatus = iota
	completed
	failed
)

func (s OrderStatus) String() string {
	switch s {
	case created:
		return "created"
	case completed:
		return "completed"
	case failed:
		return "failed"
	}
	return "unknown"
}

func main() {
	fmt.Println(completed)
}
