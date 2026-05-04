package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	data := make([]int, size)

	for i := 0; i < size; i++ {
		data[i] = rand.Int()
	}
	
	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	max := data[0]

	for i := 1; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}
	
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	if len(data) < CHUNKS {
		return maximum(data)
	}
	
	size := len(data) / CHUNKS
	chunks := make([]int, CHUNKS)
	
	var wg sync.WaitGroup
	
	for i := 0; i < CHUNKS; i++ {
		start := i * size
		end := start + size
		if i == CHUNKS-1 {
			end = len(data)
		}
		
		wg.Add(1)
		go func(idx int, slice []int) {
			defer wg.Done()
			chunks[idx] = maximum(slice)
		}(i, data[start:end])
	}
	
	wg.Wait()
	return maximum(chunks)
}


func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
