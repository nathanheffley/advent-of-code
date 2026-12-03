package main

import (
	"fmt"
	"sort"

	"github.com/nathanheffley/advent-of-code/input"
)

func main() {
	lines := input.ReadInputFileToLines("input.txt")

	distances := map[int32]map[int32]int{
		'r': {
			'r': 6,
			'o': 1,
			'y': 2,
			'g': 3,
			'b': 4,
			'v': 5,
		},
		'o': {
			'r': 5,
			'o': 6,
			'y': 1,
			'g': 2,
			'b': 3,
			'v': 4,
		},
		'y': {
			'r': 4,
			'o': 5,
			'y': 6,
			'g': 1,
			'b': 2,
			'v': 3,
		},
		'g': {
			'r': 3,
			'o': 4,
			'y': 5,
			'g': 6,
			'b': 1,
			'v': 2,
		},
		'b': {
			'r': 2,
			'o': 3,
			'y': 4,
			'g': 5,
			'b': 6,
			'v': 1,
		},
		'v': {
			'r': 1,
			'o': 2,
			'y': 3,
			'g': 4,
			'b': 5,
			'v': 6,
		},
	}

	dist := 0
	currentPosition := 'r'
	for _, char := range lines[0] {
		dist += distances[currentPosition][char]
		currentPosition = char
	}

	instructions := []rune(lines[0])
	instructionValues := map[rune]int{
		'r': 0,
		'o': 5,
		'y': 4,
		'g': 3,
		'b': 2,
		'v': 1,
	}
	sort.Slice(instructions, func(i, j int) bool {
		return instructionValues[instructions[i]] < instructionValues[instructions[j]]
	})

	rearrangedDist := 0
	currentPosition = 'r'
	for _, char := range instructions {
		rearrangedDist += distances[currentPosition][char]
		currentPosition = char
	}

	fmt.Printf("Distance Travelled: %d\n", dist)
	fmt.Printf("Rearranged Distance Travelled: %d\n", rearrangedDist)
}
