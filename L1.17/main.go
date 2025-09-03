package main

import "fmt"

func BinarySearch(arr []int, target int) int {
	l := 0
	r := len(arr) - 1

	for l <= r {
		i := (l + r) / 2
		if arr[i] == target {
			return i
		} else if arr[i] < target {
			l = i + 1
		} else {
			r = i
		}
	}
	return -1
}

func main() {
	arr := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	target := 2

	fmt.Printf("%d", BinarySearch(arr, target))
}