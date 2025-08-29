package main

import (
    "fmt"
    "time"
)

func workerWithFlag(done *bool) {
    for {
		fmt.Println("Ждём...")
		time.Sleep(500 * time.Millisecond)
		if *done {
			fmt.Println("Получен сигнал остановки")
			return
		}
    }
}

func main() {
    var done bool
    go workerWithFlag(&done)
    time.Sleep(5 * time.Second)
    done = true
    time.Sleep(2 * time.Second)
}
