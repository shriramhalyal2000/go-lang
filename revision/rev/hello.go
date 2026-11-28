package main

import "fmt"

func add(x int, y int) {
	fmt.Println("Sum:", x+y)
}
func sub(x int, y int) int { // int is intialed to set return in intgere value
	return x - y
}
func data(name, address string, age, number int) (string, string, int, int) {
	fmt.Println("Enter your name, address, age, number")
	fmt.Scanln(&name, &address, &age, &number)
	return name, address, age, number
}
func main() {
	fmt.Println("hello world")
	fmt.Println("Please enter your name and age")
	var name string
	var age int
	fmt.Scanln(&name, &age)
	fmt.Printf("name is %s, age is %d ", name, age)
	fmt.Println("Enter two numbers:")
	var x, y int
	fmt.Scanln(&x, &y)
	add(x, y)
	fmt.Println("Enter two numbers:")
	var m, n int
	fmt.Scanln(&m, &n)
	fmt.Println("subtracted result:", sub(m, n))
	var FirstName, address string
	var Age, number int
	data(FirstName, address, Age, number)
}
