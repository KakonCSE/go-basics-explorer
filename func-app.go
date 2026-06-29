package main

import "fmt"

func demoCalculatorApp() {
	fmt.Println("\nInteractive Calculator")

	name, number1, number2 := getUserInput()
	sum := number1 + number2

	fmt.Printf("Hello %s! The sum of %d and %d is %d\n", name, number1, number2, sum)
}

func getUserInput() (string, int, int) {
	var name string
	var number1 int
	var number2 int

	fmt.Print("Enter your name: ")
	fmt.Scanln(&name)

	fmt.Print("Enter first number: ")
	fmt.Scanln(&number1)

	fmt.Print("Enter second number: ")
	fmt.Scanln(&number2)

	return name, number1, number2
}
