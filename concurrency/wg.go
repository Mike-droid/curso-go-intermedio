package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	for i := range 10 {
		wg.Add(1)
		go doSomething(i, &wg)
	}
	wg.Wait()
}

func doSomething(index int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("started", index)
	time.Sleep(2 * time.Second)
	fmt.Println("done", index)
}
