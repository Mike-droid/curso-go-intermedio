package main

import "testing"

func TestSum(t *testing.T) {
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

func TestFibonacci(t *testing.T) {
	tables := []struct {
		a int
		n int
	}{
		{1,1},
		{2,1},
		{3,2},
		{4,3},
		{5,5},
		{6,8},
		{7,13},
		{8,21},
		{9,34},
		{10,55},
		{11,89},
		{12,144},
		{13,233},
		{14,377},
		{15,610},
		{16,987},
		{17,1597},
		{18,2584},
		{19,4181},
		{20,6765},
		{21,10946},
		{22,17711},
		{23,28657},
		{24,46368},
		{25,75025},
		{26,121393},
		{27,196418},
		{28,317811},
		{29,514229},
		{30,832040},
	}

	for _, item := range tables {
		fib := Fibonacci(item.a)
		if fib != item.n {
			t.Errorf("Expected Fibonacci of %d to be %d, got %d", item.a, item.n, fib)
		}
	}
}
