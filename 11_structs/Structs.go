package main

import "fmt"

type user struct {
	name string
	age  int32
}

func newPerson(name string) *user {
	person := user{name, 25}

	return &person

}

func main() {
	s := newPerson("shiva")
	k := newPerson("kumar")

	s.name = "mac"

	t := s

	t.name = "book"

	fmt.Println(s)
	fmt.Println(k)

	fmt.Println(user{name: "Fred"})

}
