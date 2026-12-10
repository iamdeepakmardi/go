package main

import (
	"fmt"
	"math"
)

func Sqrt(x float64) float64 {
	z := 1.0
	for {
		prev := z
		z -= (z*z - x) / (2 * z)
		// Stops the loop once z barely changes anymore (accurate to ~10 decimal places).
		if math.Abs(z-prev) < 1e-10 {
			break
		}
	}
	return z
}

func main() {
	fmt.Println(Sqrt(2))
	fmt.Println(math.Sqrt(2))
}
