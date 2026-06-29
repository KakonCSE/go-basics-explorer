package main

import "fmt"

func demoVariables() {
	fmt.Println("\nVariables")

	var a int = 10
	var b float32 = 20.5
	var c float64 = 30.5
	var d string = "Hello"
	var e bool = true
	const p = 100

	fmt.Println("Integer:", a)
	fmt.Println("Float32:", b)
	fmt.Println("Float64:", c)
	fmt.Println("String:", d)
	fmt.Println("Boolean:", e)
	fmt.Println("Constant:", p)
}
