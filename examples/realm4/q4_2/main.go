package main
import (
	"context"
	"fmt"
	"time"
)
func worker(ctx context.Context, done chan<- struct{}) {
	defer close(done)
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Worker stopped:", ctx.Err())
			return
		case <-ticker.C:
			fmt.Println("Working...")
		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go worker(ctx, done)
	time.Sleep(650 * time.Millisecond)
	cancel()
	<-done
	fmt.Println("Main finished")
}
