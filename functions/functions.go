package main

import (
	"fmt"
)

func doubleNumber() {
	myNum:= 5
	double := func(num int) int {
		return num * 2
	}
	fmt.Println(double(myNum))
}
