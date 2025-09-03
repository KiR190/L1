package main

import "fmt"

// Функция для определения диапазона температуры
func getTemperatureRange(temp float64) int {
    // Округляем вниз до ближайшего значения, кратного 10
    return int(temp) / 10 * 10
}

func main() {
    // Исходные данные
    temperatures := []float64{-25.4, -27.0, 13.0, -30.1, 19.0, 15.5, 24.5, -21.0, 32.5}
    
    // Карта для хранения результатов
    result := make(map[int][]float64)
    
    // Проходим по всем температурам
    for _, temp := range temperatures {
        // Определяем диапазон
        rangeKey := getTemperatureRange(temp)
        
        // Добавляем температуру в соответствующий диапазон
        result[rangeKey] = append(result[rangeKey], temp)
    }
    
    // Форматируем и выводим результат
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
