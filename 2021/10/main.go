// Syntax Scoring.
package main

import (
	"slices"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

var (
	closing          = map[byte]byte{'(': ')', '[': ']', '{': '}', '<': '>'}
	errorPoints      = map[byte]int{')': 3, ']': 57, '}': 1197, '>': 25137}
	completionPoints = map[byte]int64{')': 1, ']': 2, '}': 3, '>': 4}
)

func checkLine(line string) (byte, []byte) {
	pending := make([]byte, 0, len(line))
	for i := range len(line) {
		ch := line[i]
		if want, ok := closing[ch]; ok {
			pending = append(pending, want)
		} else if len(pending) == 0 || pending[len(pending)-1] != ch {
			return ch, nil
		} else {
			pending = pending[:len(pending)-1]
		}
	}
	return 0, pending
}

func part1(text string) int {
	total := 0
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		if illegal, _ := checkLine(line); illegal != 0 {
			total += errorPoints[illegal]
		}
	}
	return total
}

func part2(text string) int64 {
	var scores []int64
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		illegal, pending := checkLine(line)
		if illegal != 0 || len(pending) == 0 {
			continue
		}
		var score int64
		for i := len(pending) - 1; i >= 0; i-- {
			score = score*5 + completionPoints[pending[i]]
		}
		scores = append(scores, score)
	}
	slices.Sort(scores)
	return scores[(len(scores)-1)/2]
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 387363)
	aoc.Check(part2(text), 4330777059)
}
