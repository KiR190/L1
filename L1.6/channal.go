package main

import (
    "fmt"
    "time"
)

func workerWithDataChannel(data chan int) {
    for val := range data {
        fmt.Printf("Получено значение: %d\n", val)    
    }
    fmt.Println("Канал закрыт, завершаем работу")
}

func main() {
    data := make(chan int)
    go workerWithDataChannel(data)

    data <- 1
    data <- 2
    close(data)

    time.Sleep(2 * time.Second)
}