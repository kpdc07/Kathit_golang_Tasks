package main
import (
	"fmt"
	"sync"
	"time"
)
func worker(id int, jobs <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		fmt.Printf("Worker %d processing job %d\n", id, job)
		time.Sleep(100 * time.Millisecond)
		fmt.Printf("Worker %d finished job %d\n", id, job)
	}
}
func main() {
	jobs := make(chan int)
	var wg sync.WaitGroup
	for id := 1; id <= 3; id++ {
		wg.Add(1)
		go worker(id, jobs, &wg)
	}
	for job := 1; job <= 6; job++ {
		jobs <- job
	}
	close(jobs)
	wg.Wait()
	fmt.Println("All jobs completed")
}
