package main

import (
	"fmt"
	"time"
)

func sendNumbers(ch chan<- int) {
	for i:=1; i <=5; i++ {
		ch <- i
	}
	close(ch)
}

func receiveNumbers(ch <-chan int) {
	for num := range ch {
		fmt.Println(num)
		time.Sleep( 200 * time.Millisecond)

	}
}
func main() {
	ch := make(chan int)
	go sendNumbers(ch)

	receiveNumbers(ch)

}