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
	endDate string
}

func (ftEmployee FullTimeEmployee) getMessage() string {
	return fmt.Sprintf("Full Time Employee: %s, %d years old, ID: %d", ftEmployee.name, ftEmployee.age, ftEmployee.id)
}

type TemporaryEmployee struct {
	Person
	Employee
	taxRate int
}

func (te TemporaryEmployee) getMessage() string {
	return fmt.Sprintf("Temporary Employee: %s, %d years old, ID: %d, Tax Rate: %d%%", te.name, te.age, te.id, te.taxRate)
}

type PrintInfo interface {
	getMessage() string
}

func getMessage(p PrintInfo) string {
	return p.getMessage()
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
	// fmt.Printf("%+v\n", ftEmployee)

	tEmployee := TemporaryEmployee {
		Person: Person{
			age: 25,
			name: "Jane Smith",
		},
		Employee: Employee{
			id: 67890,
		},
		taxRate: 10,
	}
	fmt.Println(getMessage(tEmployee))
	fmt.Println(getMessage(ftEmployee))
}
