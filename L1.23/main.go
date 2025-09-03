package main

import (
	"fmt"
)

func cutSlice[T any](slice []T, i int) []T {
	copy(slice[i:], slice[i+1:])
	return slice[:len(slice)-1]
}

func main() {
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	characters := []string{"a", "b", "c", "d", "e"}

	fmt.Println("Исходные данные:")
	fmt.Println(numbers)
	fmt.Println(characters)

	indexToRemove := 0
	numbers = cutSlice([]int{1, 2, 3, 4, 5, 6, 7, 8, 9}, indexToRemove)
	characters = cutSlice([]string{"a", "b", "c", "d", "e"}, indexToRemove)

	fmt.Println("После удаления:")
    fmt.Println(numbers)
	fmt.Println(characters)
}