package main

import (

    "fmt"
    "os"
    "strconv"
    "time"
	"sync"
    "math/rand/v2"
)

// Функция воркера, обрабатывающего данные из канала
func worker(dataChan <-chan string, workerID int) {
    defer fmt.Printf("Воркер %d завершает работу\n", workerID)
    
    for data := range dataChan {        
        fmt.Printf("Воркер %d обрабатывает: %s\n", workerID, data)
    }
}

func main() {
    // Получаем количество воркеров из аргументов
    if len(os.Args) != 2 {
        fmt.Println("Ошибка запуска! Введите количество воркеров")
        return
    }
    
    workersCount, err := strconv.Atoi(os.Args[1])
    if err != nil || workersCount <= 0 {
        fmt.Println("Некорректное количество воркеров")
        return
    }

    dataChan := make(chan string)

    var wg sync.WaitGroup
    wg.Add(workersCount)

    // Запускаем указанное количество воркеров
    for i := 0; i < workersCount; i++ {
        go func(id int) {
            defer wg.Done()
            worker(dataChan, id)
        }(i)
    }

    go func() {
        for i := 0; i < workersCount; i++ {
            dataChan <- fmt.Sprintf("Сообщение %d", rand.IntN(100))
            time.Sleep(500 * time.Millisecond)
        }
        close(dataChan) // Закрываем канал после отправки всех данных
    }()

	wg.Wait()
}