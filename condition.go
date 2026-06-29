package main

import "fmt"

func demoConditionals() {
	fmt.Println("\nConditionals")

	age := 18
	sex := "male"

	if age == 20 && sex == "male" {
		fmt.Println("You are a 20-year-old male.")
	} else if age == 18 || sex == "female" {
		fmt.Println("You are either 18 years old or a female.")
	} else {
		fmt.Println("No matching condition.")
	}
}
