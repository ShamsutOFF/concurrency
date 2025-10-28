package main

import (
	"fmt"
	"math/rand/v2"
)

func producer(ch chan<- int) {
	for i := 0; i < 10; i++ {
		num := randRange(0, 100)
		ch <- num
	}
	close(ch) // сигнал о завершении передачи данных
}

func square(in <-chan int, out chan<- int) {
	for num := range in {
		out <- num * num
	}
	close(out) // сигнал о завершении передачи квадратов
}

func main() {
	numCh := make(chan int)
	squareCh := make(chan int)

	go producer(numCh)
	go square(numCh, squareCh)

	var results []int
	for sq := range squareCh {
		results = append(results, sq)
	}

	fmt.Println("Квадраты чисел:", results)
}

func randRange(min, max int) int {
	return rand.IntN(max-min) + min
}
