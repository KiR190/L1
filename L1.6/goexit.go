package main

import (
    "fmt"
    "runtime"
    "time"
)

func worker() {
    fmt.Println("Горутина работает...")
	runtime.Goexit()
	fmt.Println("Потерянное сообщенние")
}

func main() {
    go worker()
    time.Sleep(2 * time.Second)
    fmt.Println("Программа завершёна")
}
