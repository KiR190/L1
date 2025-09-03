package main

import (
	"fmt"
	"math/big"
)

func main() {
	// Создаем переменные
	a := big.NewInt(0)
	b := big.NewInt(0)

	a.SetString("12345678901234567890", 10)
	b.SetString("98765432109876543210", 10)

	fmt.Println("Исходные числа:")
	fmt.Printf("a = %s\n", a)
	fmt.Printf("b = %s\n", b)
	fmt.Println()

	// Сложение
	sum := new(big.Int).Add(a, b)
	fmt.Printf("Результат сложения: %s\n", sum)

	// Вычитание
	diff := new(big.Int).Sub(b, a)
	fmt.Printf("Результат вычитания: %s\n", diff)

	// Умножение
	multi := new(big.Int).Mul(a, b)
	fmt.Printf("Результат умножения: %s\n", multi)

	// Деление
	div := new(big.Int).Div(b, a)
	rem := new(big.Int).Rem(b, a)

	fmt.Printf("Результат деления: %s\n", div)
	fmt.Printf("Остаток от деления: %s\n", rem)
}
