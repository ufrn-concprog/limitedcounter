package main

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"
)

// LimitedCounter attempts to maintain a counter that never exceeds a maximum value
type LimitedCounter struct {
	n   atomic.Int64 // current counter value
	max int64        // maximum allowed value
}

// Increments the counter only if it is below the max.
func (c *LimitedCounter) Increment() {
	if c.n.Load() < c.max {
		c.n.Add(1)
	}
}

func main() {
	c := &LimitedCounter{max: 1}
	var wg sync.WaitGroup

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Increment()
		}()
	}
	wg.Wait()

	// Verify the invariant: counter should never exceed max
	finalValue := c.n.Load()
	if finalValue > c.max {
		fmt.Printf("FAIL: counter=%d exceeds max=%d (race condition detected)\n", finalValue, c.max)
		os.Exit(1)
	}
	fmt.Println("OK")
}
