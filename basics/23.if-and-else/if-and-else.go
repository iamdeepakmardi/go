// Variables declared inside an if short statement are also available inside any of the else blocks.
package main

import (
	"fmt"
	"math"
)

func pow(x, y, lim float64) float64 {
	if v := math.Pow(x, y); v < lim {
		return v
	} else {
		fmt.Printf("%g >= %g\n", v, lim)
	}
	return lim
}

func main() {
	fmt.Println(
		pow(2, 3, 10),
		pow(3, 3, 20),
	)
}
