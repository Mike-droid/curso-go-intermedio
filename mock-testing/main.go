package main

type Person struct {
	DNI string
	Name string
	Age  int
}

type Employee struct {
	Id string
	Position string
}

type FullTimeEmployee struct {
	Employee
	Person
}

var GetPersonByDNI = func(dni string) (Person, error) {
	return Person{}, nil
}

var GetEmployeeById = func(id string) (Employee, error) {
	return Employee{}, nil
}

func GetFullTimeEmployeeById(id string, dni string) (FullTimeEmployee, error) {
	var ftE FullTimeEmployee

	employee, error := GetEmployeeById(id)
	if error != nil {
		return ftE, error
	}

	person, error := GetPersonByDNI(dni)
	if error != nil {
		return ftE, error
	}

	ftE.Employee = employee
	ftE.Person = person

	return ftE, nil
}
