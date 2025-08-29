package main

import "fmt"

// Функция для определения диапазона температуры
func getTemperatureRange(temp float64) int {
    return int(temp) / 10 * 10
}

func main() {
    temperatures := []float64{-25.4, -27.0, 13.0, -30.1, 19.0, 15.5, 24.5, -21.0, 32.5}
    
    result := make(map[int][]float64)
    
    for _, temp := range temperatures {
        // Определяем диапазон
        rangeKey := getTemperatureRange(temp)
        
        // Добавляем температуру в соответствующий диапазон
        result[rangeKey] = append(result[rangeKey], temp)
    }
    
	for key, value := range result {
        fmt.Printf("%d:", key)
		fmt.Print("{")
        for i, num := range value {
			if i > 0 {
                fmt.Print(", ")
            }
            fmt.Printf("%.1f", num)
        }
		fmt.Print("} ")
    }
}
