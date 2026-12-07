// Camp Cleanup.
package main

import (
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type pair struct {
	a, b, c, d int
}

func parseRange(s string) (int, int) {
	left, right, ok := strings.Cut(s, "-")
	if !ok {
		panic("invalid range: " + s)
	}
	start, err := strconv.Atoi(left)
	if err != nil {
		panic(err)
	}
	end, err := strconv.Atoi(right)
	if err != nil {
		panic(err)
	}
	return start, end
}

func parseAssignments(text string) []pair {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	pairs := make([]pair, 0, len(lines))
	for _, line := range lines {
		first, second, ok := strings.Cut(line, ",")
		if !ok {
			panic("invalid assignment: " + line)
		}
		a, b := parseRange(first)
		c, d := parseRange(second)
		pairs = append(pairs, pair{a: a, b: b, c: c, d: d})
	}
	return pairs
}

func part1(text string) int {
	count := 0
	for _, p := range parseAssignments(text) {
		if (p.a <= p.c && p.c <= p.d && p.d <= p.b) || (p.c <= p.a && p.a <= p.b && p.b <= p.d) {
			count++
		}
	}
	return count
}

func part2(text string) int {
	count := 0
	for _, p := range parseAssignments(text) {
		if max(p.a, p.c) <= min(p.b, p.d) {
			count++
		}
	}
	return count
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 538)
	aoc.Check(part2(text), 792)
}
