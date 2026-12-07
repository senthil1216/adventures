// The Treachery of Whales.
package main

import (
	"slices"
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

func parsePositions(text string) []int {
	parts := strings.Split(strings.TrimSpace(text), ",")
	positions := make([]int, len(parts))
	for i, part := range parts {
		pos, err := strconv.Atoi(part)
		if err != nil {
			panic(err)
		}
		positions[i] = pos
	}
	return positions
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func part1(text string) int {
	positions := parsePositions(text)
	slices.Sort(positions)
	target := positions[(len(positions)-1)/2]
	total := 0
	for _, pos := range positions {
		total += abs(pos - target)
	}
	return total
}

func increasingCost(positions []int, target int) int {
	total := 0
	for _, pos := range positions {
		distance := abs(pos - target)
		total += distance * (distance + 1) / 2
	}
	return total
}

func part2(text string) int {
	positions := parsePositions(text)
	// The minimum lies at one of the two integers surrounding the mean.
	sum := 0
	for _, pos := range positions {
		sum += pos
	}
	lower := sum / len(positions)
	return min(increasingCost(positions, lower), increasingCost(positions, lower+1))
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 355989)
	aoc.Check(part2(text), 102245489)
}
