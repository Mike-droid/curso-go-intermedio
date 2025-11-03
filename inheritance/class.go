package main

import "fmt"

type Person struct {
	age int
	name string
}

type Employee struct {
	id int
}

type FullTimeEmployee struct {
	Person
	Employee
}

func GetMessage(p Person) {
	fmt.Printf("Hello %s", p.name)
}

func main() {
	ftEmployee := FullTimeEmployee {
		Person: Person{
			age: 30,
			name: "John Doe",
		},
		Employee: Employee{
			id: 12345,
		},
	}
	fmt.Printf("%+v\n", ftEmployee)
	
	GetMessage(ftEmployee.Person)
}
