package main

import "testing"

func TestGetFullTimeEmployeeById(t *testing.T) {
	table := []struct {
		id               int
		dni              string
		mockFunc         func()
		expectedEmployee FullTimeEmployee
	}{
		{
			id:  1,
			dni: "1",
			mockFunc: func() {
				GetEmployeeById = func(id string) (Employee, error) {
					return Employee{
						Id:       "1",
						Position: "CEO",
					}, nil
				}
				GetPersonByDNI = func(dni string) (Person, error) {
					return Person{
						DNI:  "1",
						Name: "John Doe",
						Age:  30,
					}, nil
				}
			},
			expectedEmployee: FullTimeEmployee{},
		},
	}

	for _, test := range table {
		test.mockFunc()
	}
}
