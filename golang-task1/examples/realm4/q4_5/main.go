package main
import (
	"fmt"
	"sync"
)
func mutexCounter() int {
	count := 0
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				mu.Lock()
				count++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return count
}

func channelCounter() int {
	increments := make(chan int)
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				increments <- 1
			}
		}()
	}
	go func() {
		wg.Wait()
		close(increments)
	}()
	count := 0
	for value := range increments {
		count += value
	}
	return count
}
func main() {
	fmt.Println("Mutex counter:", mutexCounter())
	fmt.Println("Channel counter:", channelCounter())
}
