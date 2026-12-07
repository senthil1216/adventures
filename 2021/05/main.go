// Hydrothermal Venture.
package main

import (
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type point struct {
	x, y int
}

func mustAtoi(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return v
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func sign(n int) int {
	if n > 0 {
		return 1
	}
	if n < 0 {
		return -1
	}
	return 0
}

func parsePoint(s string) point {
	xStr, yStr, ok := strings.Cut(s, ",")
	if !ok {
		panic("invalid point: " + s)
	}
	return point{x: mustAtoi(xStr), y: mustAtoi(yStr)}
}

func overlaps(text string, includeDiagonals bool) int {
	counts := make(map[point]int)
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		if line == "" {
			continue
		}
		startStr, endStr, ok := strings.Cut(line, " -> ")
		if !ok {
			panic("invalid line: " + line)
		}
		start, end := parsePoint(startStr), parsePoint(endStr)
		dx, dy := end.x-start.x, end.y-start.y
		if dx != 0 && dy != 0 && (!includeDiagonals || abs(dx) != abs(dy)) {
			continue
		}
		stepX, stepY := sign(dx), sign(dy)
		steps := max(abs(dx), abs(dy))
		for step := range steps + 1 {
			counts[point{x: start.x + step*stepX, y: start.y + step*stepY}]++
		}
	}

	total := 0
	for _, count := range counts {
		if count >= 2 {
			total++
		}
	}
	return total
}

func part1(text string) int {
	return overlaps(text, false)
}

func part2(text string) int {
	return overlaps(text, true)
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 6283)
	aoc.Check(part2(text), 18864)
}
