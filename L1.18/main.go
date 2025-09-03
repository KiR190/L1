/* L1.18. Конкурентный счётчик
Ключевые моменты:
·	При работе из нескольких горутин важно защитить доступ к переменной.
·	Варианты:
1.	sync.Mutex → Lock()/Unlock().
2.	sync/atomic → atomic.AddInt64.
Подсказка:
·	Сделай структуру Counter с полем value int и mu sync.Mutex.
·	Метод Inc() инкрементирует значение с защитой.
·	Запусти много горутин, которые увеличивают счётчик.
*/

package main

import (
	"fmt"
	"sync"
)

type Counter struct {
	sync.Mutex
	value int
}

func (c *Counter) Inc() {
	c.Lock() 
	c.value++
	c.Unlock()
}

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