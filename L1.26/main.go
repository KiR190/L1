package main

import (
	"fmt"
	"strings"
) 

func isUnique(str string) bool {
	runes := []rune(strings.ToLower(str))

	seen := make(map[rune]bool)
	for _, w := range runes {
		if seen[w] {
			return false
		} 
		seen[w] = true
	}
	return true
}

func main() {
	testCases := []string{
		"abcd",
		"abCdefAaf",
		"aabcd",
		"catdog",
		"AaBb",
		"123",
	}

	for _, test := range testCases {
		fmt.Printf("%v - %v\n", test, isUnique(test))
	}
}