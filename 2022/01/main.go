// Calorie Counting.
package main

import (
	"slices"
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

func calorieTotals(text string) []int {
	groups := strings.Split(strings.TrimSpace(text), "\n\n")
	totals := make([]int, 0, len(groups))
	for _, group := range groups {
		total := 0
		for _, field := range strings.Fields(group) {
			calories, err := strconv.Atoi(field)
			if err != nil {
				panic(err)
			}
			total += calories
		}
		totals = append(totals, total)
	}
	return totals
}

func part1(text string) int {
	return slices.Max(calorieTotals(text))
}

func part2(text string) int {
	totals := calorieTotals(text)
	slices.Sort(totals)
	total := 0
	for _, calories := range totals[max(0, len(totals)-3):] {
		total += calories
	}
	return total
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 69177)
	aoc.Check(part2(text), 207456)
}
