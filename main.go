package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 10_000_000
	CHUNKS = 8
)

func generateRandomElements(size int) []int {
	// если размер слайса меньше 0, то возвращае пустой слайс.
	if size <= 0 {
		return []int{}
	}

	// с помощью функции создаем новый слайс с размером size
	numbers := make([]int, size)

	for i := range numbers {
		// кладем в каждую ячейку рандомное число от 1 до 1073741824
		numbers[i] = rand.Intn(1073741824) + 1 
	}
	return numbers
}

// maximum возвращает 0 для пустого слайса.
func maximum(numbers []int) int {

	// если длина переданного слайса ноль, то вощвращаем 0
	if len(numbers) == 0 {
		return 0
	}
	
	// берем в качестве максимума первое число в слайсе
	largest := numbers[0]
	for _, number := range numbers[1:] {
		// если новое число больше текущего максимума, то обновляем максимум
		if number > largest {
			largest = number
		}
	}
	return largest
}

// находит максимум каждого чанка в отдельной горутине
func maxChunks(numbers []int) int {
	if len(numbers) == 0 {
		return 0
	}

	chunkCount := CHUNKS
	// в кажлом чанке должно быть хотя бы одно число
	if len(numbers) < chunkCount {
		chunkCount = len(numbers)
	}

	chunkSize := len(numbers) / chunkCount
	maxByChunk := make([]int, chunkCount) // слайс максимумов для каждого чанка.


	var wg sync.WaitGroup

	// ищет максимум одного конкретного чанка
	saveChunkMax := func(index int, chunk []int) {
		maxByChunk[index] = maximum(chunk)
		wg.Done()
	}

	wg.Add(chunkCount) 

	for index := range maxByChunk {
		start := index * chunkSize
		end := start + chunkSize
		if index == chunkCount-1 {
			end = len(numbers) // последний чанк забирает оставшиеся числа.
		}

		chunk := numbers[start:end]
		go saveChunkMax(index, chunk)
	}

	wg.Wait() // все горутины должны записать результаты до поиска общего максимума.
	return maximum(maxByChunk)
}

func main() {
	numbers := generateRandomElements(SIZE)

	start := time.Now()
	sequentialMax := maximum(numbers)
	sequentialTime := time.Since(start)

	start = time.Now()
	parallelMax := maxChunks(numbers)
	parallelTime := time.Since(start)

	fmt.Printf("Последовательно: максимум %d, время %d мкс\n", sequentialMax, sequentialTime.Microseconds())
	fmt.Printf("Параллельно (%d горутин): максимум %d, время %d мкс\n", CHUNKS, parallelMax, parallelTime.Microseconds())
}
