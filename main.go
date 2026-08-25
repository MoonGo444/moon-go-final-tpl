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
	if size <= 0 {
		fmt.Println("size is less than acceptable, size: ", size)
		return nil
	}

	sl := make([]int, 0, size)

	for i := 0; i < size; i++ {
		rndNum := rand.Int()
		sl = append(sl, rndNum)
	}

	return sl
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		fmt.Println("data length is not suitable for this func, data lenght: ", len(data))
		return 0
	} else if len(data) == 1 {
		return data[0]
	}

	var maxNum int

	for _, num := range data {
		if num > maxNum {
			maxNum = num
		}
	}

	return maxNum
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		fmt.Println("data length is not suitable for this func, data lenght: ", len(data))
		return 0
	} else if len(data) == 1 {
		return data[0]
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	var slMaxNum []int

	for i := 0; i < CHUNKS; i++ {
		slSize := len(data) / CHUNKS
		var dataSl []int

		if i == CHUNKS-1 {
			dataSl = data[i*slSize:]
		} else {
			dataSl = data[i*slSize : i*slSize+slSize]
		}

		wg.Add(1)

		go func(data []int) {
			defer wg.Done()

			max := 0

			for _, num := range data {
				if num > max {
					max = num
				}
			}

			mu.Lock()
			slMaxNum = append(slMaxNum, max)
			mu.Unlock()
		}(dataSl)
	}
	wg.Wait()

	var maxNum int

	for _, num := range slMaxNum {
		if num > maxNum {
			maxNum = num
		}
	}

	return maxNum
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)

	numSl := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")

	start := time.Now()
	max := maximum(numSl)
	elapsed := time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d µs\n", max, elapsed.Microseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)

	start = time.Now()
	max = maxChunks(numSl)
	elapsed = time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d µs\n", max, elapsed.Microseconds())
}
