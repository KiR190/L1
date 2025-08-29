package main

import (
    "fmt"
    "time"
)

func workerWithChannel(quit chan bool) {
    for {
        select {
        case <-quit:
            fmt.Println("Получен сигнал остановки через канал")
            return
        default:
            fmt.Println("Ждём...")
			time.Sleep(500 * time.Millisecond)
        }
    }
}

func main() {
    quit := make(chan bool)
    go workerWithChannel(quit)
    time.Sleep(5 * time.Second)
    quit <- true
    close(quit)
}
