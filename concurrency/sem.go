package main

import (
	"fmt"
	"sync"
	"time"
)

func main4() {
	c := make(chan int, 5)
	var wg sync.WaitGroup

	for i := range 10 {
		c <- 1
		wg.Add(1)
		go doSomething(i, &wg, c)
	}
	wg.Wait()
}

func doSomething(i int, wg *sync.WaitGroup, c chan int) {
	defer wg.Done()
	fmt.Println("Id %d started\n", i)
	time.Sleep(4 * time.Second)
	fmt.Println("Id %d finished\n", i)
	<- c
}
