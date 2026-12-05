package main

import (
	"fmt"
)

func main() {
	var a [5]int
	fmt.Println("emp:", a)

	a[4] = 100
	fmt.Println("len:", a, len(a))
	fmt.Println("emp:", a[4])

	var b = [5]int{1, 2, 3, 4, 5}
	fmt.Println(b)

	b = [...]int{100, 3: 400, 500}
	fmt.Println("idx:", b)

	//  slices
	var s []string
	fmt.Printf("%T", s)
	fmt.Println("")

	s = make([]string, 3)
	fmt.Println("emp:", s)
	fmt.Println("len:", len(s))
	fmt.Println("cap:", cap(s))

	l := []string{"1", "2", "3", "4", "5"}
	l = append(l, "7")
	l = append(l, "e", "f")

	fmt.Println(l, l[:6], l[6:])

	// Maps
	m := make(map[string]int)

	m["age"] = 52
	m["roomno"] = 104
	fmt.Println(m, len(m), m["age"])

	delete(m, "roomno")

	fmt.Println(m, len(m), m["age"])

}
