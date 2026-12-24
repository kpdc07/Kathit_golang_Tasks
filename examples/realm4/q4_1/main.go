package main
import (
	"context"
	"fmt"
	"time"
)
func databaseCall(ctx context.Context) (string, error) {
	select {
	case <-time.After(2 * time.Second):
		return "Data fetched", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}
func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	result, err := databaseCall(ctx)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(result)
}
