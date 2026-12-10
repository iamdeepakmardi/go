package main

import (
	"fmt"
	"time"
)

func main(){
	fmt.Println("when is Saturday?")
	today := time.Now().Weekday()
	switch time.Saturday {
	case today + 2 :
		fmt.Println("In two days")
	case today + 3 :
		fmt.Println("In three days")
	case today + 4 :
		fmt.Println("In four days")
	default:
		fmt.Println("Too far away.")
	}
}
