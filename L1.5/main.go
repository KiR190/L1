package main

import (
    "context"
	"fmt"
	"time"
	"math/rand/v2"
)

func producer(ctx context.Context, ch chan<- int) {
    defer close(ch)	
    for {
        select {
		case <-ctx.Done():
			return
		default:
			ch <- rand.IntN(100)
            time.Sleep(500 * time.Millisecond)
        }
    }
}

func main() {
	timeout := 5 // секунд
	ch := make(chan int)

    ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout) * time.Second)
	defer cancel()

	go producer(ctx, ch)

    fmt.Printf("Программа будет работать %d секунд\n", timeout)
    fmt.Println("Получаем числа из канала:")
	for v := range ch {
        fmt.Printf("Получено значение: %d\n", v)
    }
    fmt.Println("Время истекло, завершаем программу")
}
