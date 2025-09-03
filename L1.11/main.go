package main

import (
    "fmt"
)

func intersection(a, b []int) []int {
    set := make(map[int]bool)
    result := []int{}

    // Добавляем элементы первого слайса в map
    for _, num := range a {
        set[num] = true
    }

    // Проверяем элементы второго слайса
    for _, num := range b {
        if set[num] {
            result = append(result, num)
            delete(set, num) // Чтобы избежать дубликатов
        }
    }

    return result
}

func main() {
    a := []int{1, 2, 3, 4}
    b := []int{2, 3, 4, 2}
    
    fmt.Println("Множество A:", a)
    fmt.Println("Множество B:", b)
    fmt.Println("Пересечение:", intersection(a, b))
}
