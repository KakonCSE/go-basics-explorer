package main

import "fmt"

func demoFunctions() {
	fmt.Println("\nFunctions")

	a := 10
	b := 20

	add(a, b)
	result := subtract(a, b)
	fmt.Println("Difference:", result)

	sum, product := getNumbers(a, b)
	fmt.Printf("Sum: %d, Product: %d\n", sum, product)
}

func add(num1 int, num2 int) {
	sum := num1 + num2
	fmt.Println("Sum:", sum)
}

func subtract(num1 int, num2 int) int {
	return num1 - num2
}

func getNumbers(num1 int, num2 int) (int, int) {
	sum := num1 + num2
	product := num1 * num2
	return sum, product
}
