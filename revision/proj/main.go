package main

import "fmt"

func add(x, y float64) float64 {
	return x + y
}
func sub(x, y float64) float64 {
	return x - y
}
func mul(x, y float64) float64 {
	return x * y
}

func div(x, y float64) float64 {
	return x / y
}

func main() {
	var x, y float64
	var choice int
	for {
		fmt.Println("1. Addition, 2.Substration, 3.Multiplication, 4.Division, 0.Exit")
		fmt.Println("Enter your choice:")
		fmt.Scanln(&choice)
		if choice == 0 {
			fmt.Println("Exiting ...")
			return
		}
		if choice < 1 || choice > 4 {
			fmt.Println("Plese enter valid inputs between 0 and 4")
			return
		}
		fmt.Println("Enter your numbers:")
		fmt.Scanln(&x, &y)
		if choice == 1 {
			fmt.Println(add(x, y))
		} else if choice == 2 {
			fmt.Println(sub(x, y))
		} else if choice == 3 {
			fmt.Println(mul(x, y))
		} else if choice == 4 {
			fmt.Println(div(x, y))
		} else {
			fmt.Println("Invalid choice!!!")
		}
	}

}
