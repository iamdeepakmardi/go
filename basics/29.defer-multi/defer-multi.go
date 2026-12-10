package main

import "fmt"

func main() {
	fmt.Println("Counting")

	for i := 0; i < 10; i++ {
		defer println(i)
	}

	fmt.Println("Done")
}
