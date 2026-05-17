package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// 1. Решение с использованием Sync.Mutex
func mCounter() {
	var count int
	var wg sync.WaitGroup
	var mu sync.Mutex

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			count++
			mu.Unlock()
		}()
	}

	wg.Wait()
	fmt.Println("Mutex Counter:", count)
}

// 2. Решение с использованием sync/atomic.AddInt64
func atCounter() {
	var count int64
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&count, 1)
		}()
	}

	wg.Wait()
	fmt.Println("Atomic Counter:", count)
}

// 3. Решение с использованием отдельного канала-аккумулятора
func accCounter() {
	var count int
	var wg sync.WaitGroup
	ch := make(chan int, 1000)

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ch <- 1
		}()
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	for val := range ch {
		count += val
	}

	fmt.Println("Channel Counter:", count)
}

func main() {
	mCounter()
	atCounter()
	accCounter()
}
