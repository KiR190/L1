package main

import (
	"fmt"
	"sync"
	"math/rand/v2"
)

type SafeMap struct {
    values  map[int]int
	sync.Mutex
}

func (sm *SafeMap) Set(key int, value int) {
    sm.Lock() 
	fmt.Println("Пишем", key, "-", value)
    sm.values[key] = value
	sm.Unlock()
}

func (sm *SafeMap) Get(key int) int {
    sm.Lock()
	defer sm.Unlock()
    return sm.values[key]
}

func main() {
	data := SafeMap{ values: make(map[int]int) }

	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
        wg.Add(1)
        go func(k int) {
            defer wg.Done()
            data.Set(k, rand.IntN(100))
        }(i)
    }
    
    wg.Wait()
    
    for i := 0; i < 10; i++ {
        fmt.Printf("%d: %d\n", i, data.Get(i))
    }
}