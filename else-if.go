package main

import "fmt"

func demoElseIf() {
	fmt.Println("\nElse-if chain")

	age := 20

	if age >= 18 {
		fmt.Println("You are an adult.")
	} else if age < 18 {
		fmt.Println("You are a minor.")
	} else {
		fmt.Println("You are exactly 18 years old.")
	}
}
