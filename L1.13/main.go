package main

import "fmt"

func main() {
	a, b := 7, 3

	fmt.Println("До обмена:")
	fmt.Printf("a = %d, b = %d\n", a, b)

	a = a ^ b
	b = a ^ b
	a = a ^ b

	fmt.Println("После обмена:")
	fmt.Printf("a = %d, b = %d\n", a, b)
}
