// Trebuchet?!
package main

import (
	"fmt"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

var wordDigits = []struct {
	word  string
	digit int
}{
	{"one", 1},
	{"two", 2},
	{"three", 3},
	{"four", 4},
	{"five", 5},
	{"six", 6},
	{"seven", 7},
	{"eight", 8},
	{"nine", 9},
}

func calibrationValue(line string, includeWords bool) int {
	first, last := -1, -1
	for i := 0; i < len(line); i++ {
		digit := -1
		if line[i] >= '0' && line[i] <= '9' {
			digit = int(line[i] - '0')
		} else if includeWords {
			// Checking every starting position lets words share a letter.
			for _, wd := range wordDigits {
				if strings.HasPrefix(line[i:], wd.word) {
					digit = wd.digit
					break
				}
			}
		}
		if digit != -1 {
			if first == -1 {
				first = digit
			}
			last = digit
		}
	}
	if first == -1 {
		panic(fmt.Sprintf("no calibration digit in %q", line))
	}
	return 10*first + last
}

func part1(text string) int {
	total := 0
	for line := range strings.Lines(text) {
		total += calibrationValue(strings.TrimSuffix(line, "\n"), false)
	}
	return total
}

func part2(text string) int {
	total := 0
	for line := range strings.Lines(text) {
		total += calibrationValue(strings.TrimSuffix(line, "\n"), true)
	}
	return total
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 54927)
	aoc.Check(part2(text), 54581)
}
