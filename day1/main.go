package main

import (
	"container/heap"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Item struct {
	Number int
	Count  int
}

type MinHeap []Item

func (h MinHeap) Len() int {
	return len(h)
}

func (h MinHeap) Less(i, j int) bool {
	return h[i].Count < h[j].Count
}

func (h MinHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *MinHeap) Push(x any) {
	*h = append(*h, x.(Item))
}

func (h *MinHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

func topThree(frequencies map[int]int) int {
	h := &MinHeap{}
	heap.Init(h)
	for number, count := range frequencies {
		heap.Push(h, Item{Number: number, Count: count})

		if h.Len() > 3 {
			heap.Pop(h)
		}
	}

	result := 1

	for h.Len() > 0 {
		item := heap.Pop(h).(Item)
		result *= item.Number
	}

	return result
}

func frequencies(numbers []int) map[int]int {
	result := make(map[int]int)
	for _, number := range numbers {
		result[number]++
	}

	return result
}

func main() {
	inputPath := filepath.Join("day1", "day1_input")
	bytes, err := os.ReadFile(inputPath)
	if err != nil {
		log.Fatal(err)
	}

	input := string(bytes)
	lines := strings.Fields(input)
	numbers := make([]int, 0, len(lines))

	for _, line := range lines {
		num, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}

		numbers = append(numbers, num)
	}

	freqs := frequencies(numbers)
	result := topThree(freqs)

	fmt.Println(result)

}
