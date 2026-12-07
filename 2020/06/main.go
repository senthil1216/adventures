// Custom Customs.
package main

import (
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type group struct {
	size   int
	counts map[rune]int
}

func parseGroups(text string) []group {
	var groups []group
	var current *group

	for line := range strings.SplitSeq(text, "\n") {
		if strings.TrimSpace(line) == "" {
			if current != nil {
				groups = append(groups, *current)
				current = nil
			}
			continue
		}
		if current == nil {
			current = &group{counts: make(map[rune]int)}
		}
		current.size++
		seen := make(map[rune]struct{}, len(line))
		for _, ch := range line {
			if _, ok := seen[ch]; !ok {
				seen[ch] = struct{}{}
				current.counts[ch]++
			}
		}
	}
	if current != nil {
		groups = append(groups, *current)
	}
	return groups
}

func part1(text string) int {
	total := 0
	for _, g := range parseGroups(text) {
		total += len(g.counts)
	}
	return total
}

func part2(text string) int {
	total := 0
	for _, g := range parseGroups(text) {
		for _, count := range g.counts {
			if count == g.size {
				total++
			}
		}
	}
	return total
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 6565)
	aoc.Check(part2(text), 3137)
}
