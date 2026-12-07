// Historian Hysteria.
package main

import (
	"slices"
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

func locationLists(text string) ([]int, []int) {
	var left, right []int
	for line := range strings.Lines(text) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		first, err := strconv.Atoi(fields[0])
		if err != nil {
			panic(err)
		}
		second, err := strconv.Atoi(fields[1])
		if err != nil {
			panic(err)
		}
		left = append(left, first)
		right = append(right, second)
	}
	return left, right
}

func part1(text string) int {
	left, right := locationLists(text)
	slices.Sort(left)
	slices.Sort(right)
	total := 0
	for i := range left {
		diff := left[i] - right[i]
		if diff < 0 {
			diff = -diff
		}
		total += diff
	}
	return total
}

func part2(text string) int {
	left, right := locationLists(text)
	counts := make(map[int]int, len(right))
	for _, value := range right {
		counts[value]++
	}
	total := 0
	for _, value := range left {
		total += value * counts[value]
	}
	return total
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 2756096)
	aoc.Check(part2(text), 23117829)
}
