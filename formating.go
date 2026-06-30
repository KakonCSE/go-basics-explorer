package main

import "fmt"

func main() {
	name := "kakon Islam"
	country := "Bangladesh"
	age := 32
	gpa := 3.92

	fmt.Printf("%v is a student\n", name)
	fmt.Printf("%v is %v years old\n", name, age)
	fmt.Printf("%v has got GPA %v/5 in SSC\n", name, gpa)
	fmt.Printf("%v originally from %v\n", name, country)
}
