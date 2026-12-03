package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

const colors = "roygbv"

func part1(input string) int {
	distance, prev, j := 0, 0, 0
	for i := 0; i < len(input); i++ {
		for colors[j%len(colors)] != input[i] {
			j++
		}
		distance += j - prev
		prev = j
		j++
	}
	return distance
}

func part2(input string) int {
	order := "rvbgyo"
	back := 0
	for k := len(order) - 1; k >= 0; k-- {
		if strings.IndexByte(input, order[k]) >= 0 {
			back = k
			break
		}
	}
	return 6*len(input) - back
}

func main() {
	inputPath := filepath.Join("day2", "day2_input")
	bytes, err := os.ReadFile(inputPath)
	if err != nil {
		log.Fatal(err)
	}
	input := strings.TrimSpace(string(bytes))

	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}
