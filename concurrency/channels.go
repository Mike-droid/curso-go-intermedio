package main

import "fmt"

func main() {
	channel := make(chan int, 2)

	channel <- 1
	channel <- 2
	channel <- 3 // Sobrepasa el límite

	fmt.Println(<-channel)
	fmt.Println(<-channel)
	fmt.Println(<-channel) // Error - deadlock!
}
