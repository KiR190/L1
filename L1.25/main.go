package main

import (
    "fmt"
    "time"
)

func sleep(duration time.Duration) {
    done := make(chan bool)
    
    go func() {
        <-time.After(duration)
        done <- true
    }()
    
    <-done
}

func main() {
    fmt.Println("Начало программы")
    
    fmt.Println("Ждем...")
    sleep(5 * time.Second)
    
    fmt.Println("Готово!")
}