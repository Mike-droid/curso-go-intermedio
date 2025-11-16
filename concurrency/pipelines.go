package main

import "fmt"

func Generator(c chan<- int) {
	// c es un canal SOLO de escritura
	for i := 1; i <= 10; i++ {
		c <- i
	}
	close(c)
}

func Double(in <-chan int, out chan<- int) {
	// in es un canal SOLO de lectura
	// out es un canal SOLO de escritura
	for value := range in {
		out <- value * 2
	}
	close(out)
}

func Print(c <-chan int) {
	// c es un canal SOLO de lectura
	for value := range c {
		fmt.Println(value)
	}
}

func main5() {
	generator := make(chan int)
	doubles := make(chan int)

	go Generator(generator)
	go Double(generator, doubles)
	Print(doubles)
}
