package main

import (
	"fmt"
	"sync"
)

func worker(i int, wg *sync.WaitGroup) {
	defer wg.Done() // marks the completion
	fmt.Println("Worker started ", i)
	// some task is happeing
	fmt.Println("worker ended", i)
}

func main() {
	// var for sync wait
	var wg sync.WaitGroup
	// start 3 worker goroutines
	for i := 1; i <= 3; i++ {
		wg.Add(1) // increment the wait group counter
		go worker(i, &wg)
	}
	//wait for all workers to finish
	wg.Wait()
	fmt.Println("Worker Task completed")
}
