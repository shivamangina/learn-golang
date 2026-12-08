package main

import "fmt"

type user struct {
	name string
	age  int32
}

type rect struct {
	height int32
	length int32
}

func (r *rect) area() int {
	return int(r.height) * int(r.length)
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

	rectangle := rect{height: 10, length: 20}

	area := rectangle.area()
	fmt.Println(area)

}
