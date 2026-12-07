// Sonar Sweep.
package main

import (
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

func countIncreases(text string, window int) int {
	fields := strings.Fields(text)
	depths := make([]int, len(fields))
	for i, field := range fields {
		depth, err := strconv.Atoi(field)
		if err != nil {
			panic(err)
		}
		depths[i] = depth
	}

	increases := 0
	for i := window; i < len(depths); i++ {
		if depths[i] > depths[i-window] {
			increases++
		}
	}
	return increases
}

func part1(text string) int {
	return countIncreases(text, 1)
}

func part2(text string) int {
	// Overlapping windows differ only in the reading entering and leaving.
	return countIncreases(text, 3)
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 1713)
	aoc.Check(part2(text), 1734)
}
