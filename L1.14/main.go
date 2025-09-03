package main

import "fmt"

func main() {
	testCases := []interface{}{
		42,
		"Hello, World!",
		true,
		make(chan int),
		3.14,
		[]int{1, 2, 3},
	}

	for _, test := range testCases {
		GetType(test)
	}
}

func GetType(val interface{}) {
	switch v := val.(type) {
	case int:
		fmt.Println("int", v)
	case float64:
		fmt.Println("float", v)
	case string:
		fmt.Println("string", v)
	case bool:
		fmt.Println("bool", v)
	case chan int:
		fmt.Println("chan", v)
	default:
		fmt.Println("неизвестный тип")
	}
}