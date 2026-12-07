// Tuning Trouble.
package main

import (
	"fmt"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

func allUnique(window string) bool {
	var seen [256]bool
	for i := range len(window) {
		ch := window[i]
		if seen[ch] {
			return false
		}
		seen[ch] = true
	}
	return true
}

func marker(text string, length int) int {
	stream := strings.TrimSpace(text)
	for end := length; end <= len(stream); end++ {
		if allUnique(stream[end-length : end]) {
			return end
		}
	}
	panic(fmt.Sprintf("no marker of length %d found", length))
}

func part1(text string) int {
	return marker(text, 4)
}

func part2(text string) int {
	return marker(text, 14)
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 1909)
	aoc.Check(part2(text), 3380)
}
