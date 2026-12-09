package main

import (
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

func part1(text string) int {
	text = strings.TrimSpace(text)
	s := "roygbv"
	pos := make(map[string]int)
	for i, ch := range s {
		pos[string(ch)] = i
	}
	dist := 0
	prev := "r"
	for i := 0; i < len(text); i++ {
		prevPos := pos[prev]
		next := string(text[i])
		nextPos := pos[string(text[i])]
		if nextPos > prevPos {
			dist += nextPos - prevPos
		} else {
			dist += nextPos - prevPos + 6
		}
		prev = next
	}
	return dist
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 3930)
	aoc.Check(part1("vvvvvv"), 35)
	aoc.Check(part1("roygbv"), 11)
	aoc.Check(part1("vbgyor"), 30)
	// aoc.Check(part2(text), 275757876)
}
