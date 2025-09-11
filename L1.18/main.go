package main

import (
	"fmt"
	"sync"
)

type Counter struct {
	sync.Mutex
	value int
}

// Функция инкремент
func (c *Counter) Inc() {
	c.Lock()
	defer c.Unlock()
	c.value++
}

// Функция получения значения
func (c *Counter) Get() int {
	c.Lock()
	defer c.Unlock()
	return c.value
}

func main() {
	x := Counter{ value: 0 }

	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			x.Inc()
		}()
	}
	wg.Wait()

	fmt.Printf("Счётчик: %d\n", x.Get())
}
