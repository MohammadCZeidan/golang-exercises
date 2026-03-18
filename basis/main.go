package main

import (
	"fmt"
	"math"
)

func main() {
	// Variables and types
	var name string = "Go"
	age := 15 // short declaration
	fmt.Printf("Hello, %s! You are %d years old.\n", name, age)

	// Constants
	const pi = 3.14159
	fmt.Printf("Pi is approximately %.2f\n", pi)

	// Arrays and slices
	numbers := []int{1, 2, 3, 4, 5}
	fmt.Println("Numbers:", numbers)

	// Maps
	capitals := map[string]string{
		"France": "Paris",
		"Japan":  "Tokyo",
	}
	fmt.Println("Capitals:", capitals)

	// Functions
	result := add(10, 20)
	fmt.Printf("10 + 20 = %d\n", result)

	// Pointers
	x := 42
	ptr := &x
	fmt.Printf("Value: %d, Pointer: %p, Dereferenced: %d\n", x, ptr, *ptr)

	// Structs
	person := Person{Name: "Alice", Age: 30}
	fmt.Printf("Person: %+v\n", person)

	// Interfaces and methods
	var s Shape = Circle{Radius: 5}
	fmt.Printf("Area: %.2f\n", s.Area())
}

// Function
func add(a, b int) int {
	return a + b
}

// Struct
type Person struct {
	Name string
	Age  int
}

// Interface
type Shape interface {
	Area() float64
}

// Struct implementing interface
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}
