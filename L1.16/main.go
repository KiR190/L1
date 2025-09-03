package main

import (
	"fmt"
	"math/rand/v2"
)

func createArr(sizeArr int) (arr []int) {
	arr = make([]int, sizeArr)	
	for i := 0; i < sizeArr; i++ {
		arr[i] = rand.IntN(sizeArr)
	}
	return
}

func quickSort(arr []int) []int {
	if len(arr) < 2 {
		return arr
	}
	pivot := arr[0]
	var less, greater []int
	for _, num := range arr[1:] {
		if num <= pivot {
			less = append(less, num)			
		} else {
			greater = append(greater, num)
		}
	}
	result := append(quickSort(less), pivot)
	result = append(result, quickSort(greater)...)
	return result
}

func main() {
	fmt.Printf("QuickSort: %v\n", quickSort(createArr(100)))
}