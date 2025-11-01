package main

import (
	"fmt"
)

type Employee struct {
	id int
	name string
}

func main(){
	employee := Employee {
		id: 1,
		name: "John Doe",
	}
	fmt.Printf("%+v\n", employee)
}
