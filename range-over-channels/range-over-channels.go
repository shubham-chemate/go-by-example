package main

import (
	"fmt"
	"time"
)

func main() {
	queue := make(chan int)

	go func() {
		for i := range 5 {
			time.Sleep(1 * time.Second)
			queue <- i
			fmt.Println("pushed: ", i)
		}
		close(queue)
	}()

	for j := range queue {
		fmt.Println("received", j)
	}
}
