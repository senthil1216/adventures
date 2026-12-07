// Seven Segment Search.
package main

import (
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type entry struct {
	signals []string
	output  []string
}

func parseEntries(text string) []entry {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	entries := make([]entry, 0, len(lines))
	for _, line := range lines {
		if line == "" {
			continue
		}
		signalsPart, outputPart, ok := strings.Cut(line, "|")
		if !ok {
			panic("invalid line: " + line)
		}
		entries = append(entries, entry{
			signals: strings.Fields(signalsPart),
			output:  strings.Fields(outputPart),
		})
	}
	return entries
}

func segmentMask(pattern string) uint8 {
	var mask uint8
	for i := range len(pattern) {
		mask |= 1 << (pattern[i] - 'a')
	}
	return mask
}

func findPattern(patterns []uint8, pred func(uint8) bool) uint8 {
	for _, pattern := range patterns {
		if pred(pattern) {
			return pattern
		}
	}
	panic("no matching segment pattern")
}

func decode(signals, output []string) int {
	var byLength [8][]uint8
	for _, signal := range signals {
		byLength[len(signal)] = append(byLength[len(signal)], segmentMask(signal))
	}

	one := byLength[2][0]
	seven := byLength[3][0]
	four := byLength[4][0]
	eight := byLength[7][0]

	sixSegments := byLength[6]
	nine := findPattern(sixSegments, func(p uint8) bool { return p&four == four })
	zero := findPattern(sixSegments, func(p uint8) bool { return p != nine && p&one == one })
	six := findPattern(sixSegments, func(p uint8) bool { return p != zero && p != nine })

	fiveSegments := byLength[5]
	three := findPattern(fiveSegments, func(p uint8) bool { return p&one == one })
	five := findPattern(fiveSegments, func(p uint8) bool { return p&six == p })
	two := findPattern(fiveSegments, func(p uint8) bool { return p != three && p != five })

	digits := map[uint8]int{
		zero:  0,
		one:   1,
		two:   2,
		three: 3,
		four:  4,
		five:  5,
		six:   6,
		seven: 7,
		eight: 8,
		nine:  9,
	}

	value := 0
	for _, pattern := range output {
		value = value*10 + digits[segmentMask(pattern)]
	}
	return value
}

func part1(text string) int {
	count := 0
	for _, e := range parseEntries(text) {
		for _, pattern := range e.output {
			switch len(pattern) {
			case 2, 3, 4, 7:
				count++
			}
		}
	}
	return count
}

func part2(text string) int {
	total := 0
	for _, e := range parseEntries(text) {
		total += decode(e.signals, e.output)
	}
	return total
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 445)
	aoc.Check(part2(text), 1043101)
}
