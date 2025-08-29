package main

import (
    "fmt"
    "sync"
    "time"
)

func workerWithWaitGroup(wg *sync.WaitGroup) {
    defer wg.Done()
    fmt.Println("Работаем...")
    time.Sleep(3 * time.Second)
    return
}

func main() {
    var wg sync.WaitGroup
    wg.Add(1)
    go workerWithWaitGroup(&wg)
    
    wg.Wait()
    fmt.Println("Завершаем работу")
}
