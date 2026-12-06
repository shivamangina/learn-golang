package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {

	str := "€macbook"

	fmt.Printf("%x", str)

	fmt.Println("Rune count:", utf8.RuneCountInString(str))

	r := []rune(str)

	fmt.Println(string(str[0]), str[0])
	fmt.Println(string(r[0]), r[0])

}
