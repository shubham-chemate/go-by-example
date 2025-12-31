package main

import (
	"fmt"
	"time"
)

func main() {
	ticker := time.NewTicker(500 * time.Millisecond)
	timer := time.NewTimer(5 * time.Second)

	go func() {
		for {
			select {
			case <-timer.C:
				fmt.Println("received timer")
				return
			case t := <-ticker.C:
				fmt.Println("received ticker at ", t)
			}
		}
	}()

	time.Sleep(6 * time.Second)

	ticker.Stop()
	fmt.Println("ticker stopped!")
}
