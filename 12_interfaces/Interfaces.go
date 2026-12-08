package main

import "fmt"

type geometry interface {
	area() float64
	peri() float64
}

type rect struct {
	length int32
	height int32
}

type circle struct {
	radius int32
}

func (r *rect) area() float64 {
	return float64(r.height * r.length)

}

func (c *circle) area() float64 {
	return 3.14 * float64(c.radius) * float64(c.radius)
}

func (r *rect) peri() float64 {
	return 2 * float64(r.height+r.length)

}

func (c *circle) peri() float64 {
	return 2 * 3.14 * float64(c.radius)
}

func measure(g geometry) {
	fmt.Println(g)
	fmt.Println(g.area())
	fmt.Println(g.peri())
}

func main() {

	r := rect{12, 23}
	c := circle{2}

	measure(&c)
	measure(&r)

	// fmt.Println(c_res, r_res)

}
