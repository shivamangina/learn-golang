package main

import "fmt"

type occupation struct {
	location string
	job      string
}

type user struct {
	name string
	age  int32
	occupation
}

type rect struct {
	height int32
	length int32
}

func (r *rect) area() int {
	return int(r.height) * int(r.length)
}

func newPerson(name string) *user {
	person := user{
		name:       name,
		age:        25,
		occupation: occupation{location: "bangalore", job: "software engineer"},
	}
	return &person
}

func main() {
	s := newPerson("shiva")
	k := newPerson("kumar")

	s.name = "mac"

	t := s

	t.name = "book"

	fmt.Println(s.occupation.location)
	fmt.Println(k)

	fmt.Println(user{name: "Fred"})

	rectangle := rect{height: 10, length: 20}

	area := rectangle.area()
	fmt.Println(area)

}
