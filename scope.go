package main

import "fmt"

func demoScope() {
	fmt.Println("\nScope")

	outerValue := 20
	fmt.Println("Outer value:", outerValue)

	if true {
		innerValue := 30
		fmt.Println("Inner value:", innerValue)
	}

	fmt.Println("Outer value after block:", outerValue)
}
