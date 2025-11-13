package main

import "testing"

func TestGetFullTimeEmployeeById(t *testing.T) {
	table := []struct {
		id               string
		dni              string
		mockFunc         func()
		expectedEmployee FullTimeEmployee
	}{
		{
			id:  "1",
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
						Age:  27,
					}, nil
				}
			},
			expectedEmployee: FullTimeEmployee{
				Person: Person {
					Age: 27,
					DNI: "1",
					Name: "John Doe",
				},
				Employee: Employee{
					Id: "1",
					Position: "CEO",
				},
			},
		},
	}

	originalGetEmployeeById := GetEmployeeById
	originalGetPersonByDNI := GetPersonByDNI

	for _, test := range table {
		test.mockFunc()
		ft, error := GetFullTimeEmployeeById(test.id, test.dni)

		if error != nil {
			t.Errorf("GetFullTimeEmployeeById(%s, %s) returned error: %v", test.id, test.dni, error)
		}

		if ft.Age != test.expectedEmployee.Age {
			t.Errorf("Error in Age, got %d but expected %d", ft.Age, test.expectedEmployee.Age)
		}
	}

	GetEmployeeById = originalGetEmployeeById
	GetPersonByDNI = originalGetPersonByDNI
}
