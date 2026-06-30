package main

import "fmt"

func main() {
	// static variable declaration
	var name, country string
	var age int
	var gpa float32

	// variable initialization
	name = "kakon islam"
	country = "Bangladesh"
	age = 32
	gpa = 3.92

	// dynamic variable declaration + initialization
	//  var name = "kakon Islam"
	//  var country = "Bangladesh"
	//  var age = 32
	//  var gpa = 3.92

	// var name,country,age,gpa = "kakon islam", "Bangladesh", 32, 3.92

	// shortcuts
	// name := "kakon Islam"
	// country := "Bangladesh"
	// age := 32
	// gpa := 3.92

	fmt.Println(name)
	fmt.Println(name, " is a student")
	fmt.Println(name, "is", age, "years old")
	fmt.Println(name, "has got", gpa, "/5 in SSC")
	fmt.Print(name, "originally from ", country)
}
