// Red-Nosed Reports.
package main

import (
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

func parseReport(line string) []int {
	fields := strings.Fields(line)
	report := make([]int, len(fields))
	for i, f := range fields {
		v, err := strconv.Atoi(f)
		if err != nil {
			panic(err)
		}
		report[i] = v
	}
	return report
}

func isSafe(report []int) bool {
	increasing, decreasing := true, true
	for i := 1; i < len(report); i++ {
		diff := report[i] - report[i-1]
		if diff < 1 || diff > 3 {
			increasing = false
		}
		if diff < -3 || diff > -1 {
			decreasing = false
		}
		if !increasing && !decreasing {
			return false
		}
	}
	return increasing || decreasing
}

func safeWithDampener(report []int) bool {
	if isSafe(report) {
		return true
	}
	trimmed := make([]int, len(report)-1)
	for i := range report {
		copy(trimmed[:i], report[:i])
		copy(trimmed[i:], report[i+1:])
		if isSafe(trimmed) {
			return true
		}
	}
	return false
}

func part1(text string) int {
	count := 0
	for line := range strings.Lines(text) {
		if isSafe(parseReport(line)) {
			count++
		}
	}
	return count
}

func part2(text string) int {
	count := 0
	for line := range strings.Lines(text) {
		if safeWithDampener(parseReport(line)) {
			count++
		}
	}
	return count
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 213)
	aoc.Check(part2(text), 285)
}
