package main

import (
	"fmt"

	"github.com/nathanheffley/advent-of-code/input"
)

type Coord struct {
	x, y int
}

func main() {
	lines := input.ReadInputFileToLines("input.txt")

	maxX := len(lines[0]) - 1
	maxY := len(lines) - 1

	forest := make(map[Coord]bool)
	for y, line := range lines {
		for x, char := range line {
			forest[Coord{x: x, y: y}] = char == '#'
		}
	}

	squares := 0
	rotSquares := 0
	for coords, tree := range forest {
		if !tree {
			continue
		}
		mySquares := 0
		myRotSquares := 0
		for x := coords.x + 1; x <= maxX; x++ {
			if forest[Coord{x: x, y: coords.y}] {
				distance := x - coords.x
				if forest[Coord{x: coords.x, y: coords.y + distance}] && forest[Coord{x: x, y: coords.y + distance}] {
					mySquares++
				}
			}
			for y := coords.y + 1; y <= maxY; y++ {
				if forest[Coord{x: x, y: y}] {
					xDistance := x - coords.x
					yDistance := y - coords.y
					if forest[Coord{x: coords.x - yDistance, y: coords.y + xDistance}] && forest[Coord{x: x - yDistance, y: y + xDistance}] {
						myRotSquares++
					}
				}
			}
		}
		fmt.Println(coords, mySquares, myRotSquares)
		squares += mySquares
		rotSquares += myRotSquares
	}

	fmt.Printf("Squares: %d\n", squares)
	fmt.Printf("All Squares: %d\n", squares+rotSquares)
}
