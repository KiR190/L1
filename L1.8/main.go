package main

import "fmt"

// Функция для установки i-го бита в значение val (0 или 1)
func setBit(num int64, i int, val int) int64 {
    i -= 1;
    
    if val == 1 {
        return num | (1 << i)
    } else {
        return num &^ (1 << i)
    }
}

func main() {
    var number int64 = 4  
    bitPosition := 4
    newValue := 1
    
    fmt.Printf("Исходное число: %d (двоичное: %b)\n", number, number)
    
    result := setBit(number, bitPosition, newValue)
    
    fmt.Printf("Результат: %d (двоичное: %b)\n", result, result)
}