package main

import (
	"fmt"
	"math"
)

type Point struct {
	x, y float64
}

func NewPoint(x, y float64) Point {
	return Point{x: x, y: y}
}

func (p *Point) Distance(q Point) float64 {
	dx := q.x - p.x
	dy := q.y - p.y
	return math.Sqrt(dx * dx + dy * dy)
}

func main() {
	a := NewPoint(1, 7)
	b := NewPoint(4, 6)

	distance := a.Distance(b)

	fmt.Printf("Расстояние между двумя точками: %.2f\n", distance)
}