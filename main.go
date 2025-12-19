package main

import (
	"fmt"
	"time"
)

func workerpool(id int, data chan int) {
	for x := range data {
		fmt.Printf("send channel %d receiver: %d \n", x, id)
		time.Sleep(time.Second)
	}
}

func main() {
	ch := make(chan int)

	threads := 100

	for i := 0; i < 30; i++ {
		go workerpool(i, ch)
	}

	for i := 0; i < threads; i++ {
		ch <- i
	}
}
