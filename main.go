package main

import "fmt"

func main() {
	fmt.Println("Привет, Go!")

	result := sum(5, 3)
	fmt.Println("Сумма = ", result)

	sayHello("Oleg")
}
func sum(a int, b int) int {
	return a + b
}
func sayHello(name string) {
	fmt.Printf("Привет, %s!\n", name)
}
