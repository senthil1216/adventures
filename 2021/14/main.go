// Extended Polymerization.
package main

import (
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type pair [2]byte

func polymerScore(text string, steps int) int64 {
	template, instructions, ok := strings.Cut(strings.TrimSpace(text), "\n\n")
	if !ok {
		panic("invalid input format")
	}

	rules := make(map[pair]byte)
	for _, line := range strings.Split(instructions, "\n") {
		lhs, rhs, ok := strings.Cut(line, " -> ")
		if !ok || len(lhs) != 2 || len(rhs) != 1 {
			panic("invalid rule: " + line)
		}
		rules[pair{lhs[0], lhs[1]}] = rhs[0]
	}

	pairs := make(map[pair]int64)
	for i := range len(template) - 1 {
		pairs[pair{template[i], template[i+1]}]++
	}
	letters := make(map[byte]int64)
	for i := range len(template) {
		letters[template[i]]++
	}

	for range steps {
		nextPairs := make(map[pair]int64, len(pairs))
		for p, count := range pairs {
			inserted, ok := rules[p]
			if !ok {
				nextPairs[p] += count
				continue
			}
			letters[inserted] += count
			nextPairs[pair{p[0], inserted}] += count
			nextPairs[pair{inserted, p[1]}] += count
		}
		pairs = nextPairs
	}

	var minCount, maxCount int64
	first := true
	for _, count := range letters {
		if first {
			minCount, maxCount = count, count
			first = false
			continue
		}
		minCount = min(minCount, count)
		maxCount = max(maxCount, count)
	}
	return maxCount - minCount
}

func part1(text string) int64 {
	return polymerScore(text, 10)
}

func part2(text string) int64 {
	return polymerScore(text, 40)
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 3408)
	aoc.Check(part2(text), 3724343376942)
}
