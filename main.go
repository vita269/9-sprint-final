package main

import (
	"fmt"
	"math"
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

	// ваш код здесь
	if size <= 0 {
		return []int{}

	}
	rand.NewSource(time.Now().Unix())
	data := make([]int, size)

	for i := 0; i < size; i++ {
		data[i] = rand.Int()
	}
	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) (int, error) {
	// ваш код здесь

	if len(data) == 0 {
		return 0, fmt.Errorf("слайс пуст")
	}
	max := data[0]
	for _, num := range data {
		if num > max {
			max = num
		}
	}
	return max, nil
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь

	if len(data) == 0 {
		return 0
	}

	// Создаем канал для результатов и WaitGroup

	chunkSize := len(data) / CHUNKS
	maxValues := make([]int, CHUNKS)
	var wg sync.WaitGroup
	wg.Add(CHUNKS)

	// Запускаем горутины для каждой части
	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize

		// Корректировка последнего чанка для учета остатка
		if i == CHUNKS-1 {
			end = len(data)
		}

		// Запускаем горутину
		go func(start, end int) {
			defer wg.Done()
			maxVal, err := maximum(data[start:end])
			if err != nil {
				fmt.Println("Ошибка при поиске максимума:", err)
			}
			maxValues[i] = maxVal
		}(start, end)
	}

	// Ждем завершения всех горутин
	wg.Wait()

	// Находим максимум среди максимумов
	maximum := math.MinInt
	for _, max := range maxValues {
		if max > maximum {
			maximum = max
		}
	}

	return maximum
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	start := time.Now()
	max, err := maximum(data)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	elapsed := time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
