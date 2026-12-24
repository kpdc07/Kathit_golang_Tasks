package main
import (
	"fmt"
	"time"
)
func waitForResult(first <-chan string, second <-chan string, timeout time.Duration) {
	select {
	case value := <-first:
		fmt.Println("First channel:", value)
	case value := <-second:
		fmt.Println("Second channel:", value)
	case <-time.After(timeout):
		fmt.Println("Timed out")
	}
}
func main() {
	first := make(chan string, 1)
	second := make(chan string, 1)
	first <- "Result A"
	waitForResult(first, second, time.Second)
	second <- "Result B"
	waitForResult(first, second, time.Second)
	waitForResult(first, second, 100*time.Millisecond)
}
