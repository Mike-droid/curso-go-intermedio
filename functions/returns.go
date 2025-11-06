package main

import (
	"fmt"
)

func sum(values ...int) int {
	sum := 0
	for _, value := range values {
		sum += value
	}
	return sum
}

func printNames(names ...string) {
	for _, name := range names {
		fmt.Println(name)
	}
}

func getValues(num int)(double int, triple int, quadruple int) {
	double = num * 2
	triple = num * 3
	quadruple = num * 4
	return
}

func main() {
	result := sum(10,20,30,40,50)
	fmt.Println(result)

	printNames("Goku", "Gohan", "Vegeta", "Picoro")
	
	x, y, z := getValues(5)
	fmt.Println(x, y, z)
}
