package main

import "fmt"

func main() {
	printNameAge()
}

func printNameAge() {
	Name := "Yoyo"
	Age := 20

	fmt.Print("Hello! My name is ", Name, " and I'm ", Age, " years old")
}