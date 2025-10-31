package main

import (
	"fmt"
	"strconv"
	"time"
)

func main() {
    var x int
    x = 8
    y := 7

    fmt.Println(x, y)

    maValue, err := strconv.ParseInt("9", 0, 64)
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    fmt.Println(maValue)

    myMap := make(map[string]int)
    myMap["key"] = 10
    fmt.Println(myMap)
    fmt.Println(myMap["key"])

    mySlice := []int{1, 2, 3}
    fmt.Println(mySlice)
    fmt.Println(mySlice[0])
    fmt.Println(mySlice[1])
    fmt.Println(mySlice[2])

    for index, value := range mySlice {
        fmt.Printf("Index: %d, Value: %d\n", index, value)
    }

    mySlice = append(mySlice, 15)
    fmt.Println(mySlice)

    myChannel := make(chan int)
    go doSomething(myChannel)
    <-myChannel

    myPointer := &x
    fmt.Println("Pointer:", *myPointer)
}

func doSomething(channel chan int) {
	time.Sleep(3 * time.Second)
	fmt.Println("Done!")
	channel <- 1
}
