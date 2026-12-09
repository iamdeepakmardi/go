package main

import "fmt"

func swap(x, y string) (string, string) {
	return y, x
}

func main() {
	a, b := swap("Mardi", "Deepak")
	fmt.Println(a, b)
}
