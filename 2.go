package main

import (
	"fmt"
	"math"
)

// Интерфейс Shape с методом Area()
type Shape interface {
	Area() float64
}

// Структура Circle (круг)
type Circle struct {
	Radius float64
}

// Метод Area() для Circle
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

// Структура Rectangle (прямоугольник)
type Rectangle struct {
	Width  float64
	Height float64
}

// Метод Area() для Rectangle
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Функция для вывода площадей всех фигур в слайсе
func printAreas(shapes []Shape) {
	for i, shape := range shapes {
		fmt.Printf("Фигура %d: площадь = %.2f\n", i+1, shape.Area())
	}
}

func main() {
	// Создаем слайс различных фигур
	shapes := []Shape{
		Circle{Radius: 5},
		Rectangle{Width: 10, Height: 5},
		Circle{Radius: 3.5},
		Rectangle{Width: 7, Height: 7}, // квадрат
	}

	// Выводим площади всех фигур
	fmt.Println("Площади фигур:")
	printAreas(shapes)
}
