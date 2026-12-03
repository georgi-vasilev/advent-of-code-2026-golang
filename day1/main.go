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

type Heap struct {
	items []Item
	less  func(a, b Item) bool
}

func (h Heap) Len() int {
	return len(h.items)
}

func (h Heap) Less(i, j int) bool {
	return h.less(h.items[i], h.items[j])
}

func (h Heap) Swap(i, j int) {
	h.items[i], h.items[j] = h.items[j], h.items[i]
}

func (h *Heap) Push(x any) {
	h.items = append(h.items, x.(Item))
}

func (h *Heap) Pop() any {
	old := h.items
	n := len(old)
	item := old[n-1]
	h.items = old[:n-1]
	return item
}

func frequencies(numbers []int) map[int]int {
	result := make(map[int]int)
	for _, number := range numbers {
		result[number]++
	}

	return result
}

func productOfK(frequencies map[int]int, k int, less func(a, b Item) bool) int {
	h := &Heap{less: less}
	for number, count := range frequencies {
		heap.Push(h, Item{Number: number, Count: count})
		if h.Len() > k {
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
	part1 := productOfK(freqs, 3, func(a, b Item) bool {
		return a.Count < b.Count // min heap: evicts least frequent, keeps top 3
	})
	part2 := productOfK(freqs, 3, func(a, b Item) bool {
		return a.Count > b.Count // max heap: evicts most frequent, keeps bottom 3
	})

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)

}
