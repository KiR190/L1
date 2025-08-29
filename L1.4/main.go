package main

import (
    "context"
    "fmt"
    "os"
    "os/signal"
    "strconv"
    "syscall"
    "time"
	"sync"
    "math/rand/v2"
)

// Функция воркера, обрабатывающего данные из канала
func worker(ctx context.Context, dataChan <-chan string, workerID int) {
    defer fmt.Printf("Воркер %d завершает работу\n", workerID)
    
    for {
        select {
        case <-ctx.Done():
            fmt.Printf("Воркер %d получил сигнал остановки\n", workerID)
            return
        case data := <-dataChan:
            fmt.Printf("Воркер %d обрабатывает: %s\n", workerID, data)
        }
    }
}

func main() {
    // Получаем количество воркеров как аргумент
    if len(os.Args) != 2 {
        fmt.Println("Ошибка запуска! Введите количество воркеров")
        return
    }
    
    workersCount, err := strconv.Atoi(os.Args[1])
    if err != nil || workersCount <= 0 {
        fmt.Println("Некорректное количество воркеров")
        return
    }

    // Создаем канал для данных
    dataChan := make(chan string)
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    var wg sync.WaitGroup
    wg.Add(workersCount)

    for i := 0; i < workersCount; i++ {
        go func(id int) {
            defer wg.Done()
            worker(ctx, dataChan, id)
        }(i)
    }

    // Обрабатываем сигналы завершения
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

    // Запускаем запись данных в канал в отдельной горутине
    go func() {
        for {
            select {
            case <-ctx.Done():
                return
            default:
                dataChan <- fmt.Sprintf("Сообщение %d", rand.IntN(100))
                time.Sleep(500 * time.Millisecond)
            }
        }
    }()

    // Сигнал завершения
    <-sigChan
    fmt.Println("Получен сигнал завершения...")

    // Отменяем контекст для остановки всех воркеров
    cancel()
    close(dataChan)

    // Ждем завершения всех воркеров
    wg.Wait()
    fmt.Println("Программа завершена")
}
