package main

import "testing"

func TestSum(t *testing.T) {
	/*total := sum(5,5)

	if total != 10 {
		t.Errorf("Expected sum of 5 and 5 to be 10, got %d", total)
		}*/

	tables := []struct {
		a int
		b int
		n int
	}{
		{1,1,2},
		{2,2,4},
		{3,3,6},
		{25,26,51},
	}

	for _, item := range tables {
		total := sum(item.a, item.b)
		if total != item.n {
			t.Errorf("Expected sum of %d and %d to be %d, got %d", item.a, item.b, item.n, total)
		}
	}
}

func TestGetMax(t *testing.T) {
	tables := []struct {
		a int
		b int
		n int
	}{
		{1,1,1},
		{2,2,2},
		{3,3,3},
		{25,26,26},
		{1,0,1},
		{0,0,0},
		{0,1,1},
		{0,-1,0},
	}

	for _, item := range tables {
		max := GetMax(item.a, item.b)
		if max != item.n {
			t.Errorf("Expected max of %d and %d to be %d, got %d", item.a, item.b, item.n, max)
		}
	}
}
