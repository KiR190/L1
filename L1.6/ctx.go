package main

import (
    "context"
    "fmt"
    "time"
)

func workerWithContext(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            fmt.Println("Контекст отменен")
            return
        default:
            fmt.Println("Ждём...")
			time.Sleep(500 * time.Millisecond)
        }
    }
}

func main() {
    ctx, cancel := context.WithCancel(context.Background())
    go workerWithContext(ctx)
    time.Sleep(5 * time.Second)
    cancel()

    time.Sleep(2 * time.Second)
}
