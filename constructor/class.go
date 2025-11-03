package main

import (
	"fmt"
)

type Employee struct {
	id int
	name string
	vacation bool
}

func NewEmployee(id int, name string, vacation bool) *Employee {
	return &Employee{
		id: id,
		name: name,
		vacation: vacation,
	}
}

func main() {
	e := Employee{}
	e2 := Employee {
		id:   2,
		name: "Jane Doe",
		vacation: true,
	}
	e3 := new(Employee)
	e3.id = 3
	e3.name = "John Doe"
	e3.vacation = true

	e4 := NewEmployee(4, "Alice Smith", false)

	fmt.Printf("%+v\n", e)
	fmt.Printf("%+v\n", e2)
	fmt.Printf("%v\n", *e3)
	fmt.Printf("%+v\n", *e4)
}
