package main

import (
	"fmt"
	"slices"
	"sort"
	"strconv"

	"github.com/nathanheffley/advent-of-code/helpers"
	"github.com/nathanheffley/advent-of-code/input"
)

func main() {
	lines := input.ReadInputFileToLines("input.txt")

	var ids []int

	for _, line := range lines {
		id, err := strconv.Atoi(line)
		helpers.Check(err)
		ids = append(ids, id)
	}

	idsWithCount := map[int]int{}

	for _, id := range ids {
		idsWithCount[id]++
	}

	sort.Slice(ids, func(i, j int) bool {
		return ids[i] > ids[j]
	})
	ids = slices.Compact(ids)

	sort.Slice(ids, func(i, j int) bool {
		return idsWithCount[ids[i]] > idsWithCount[ids[j]]
	})

	mostOften := ids[:3]

	leastOften := ids[len(ids)-3:]

	fmt.Printf("Most Often Product: %d\n", helpers.MultSlice(mostOften))
	fmt.Printf("Least Often Product: %d\n", helpers.MultSlice(leastOften))
}
