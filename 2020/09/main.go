// Encoding Error.
package main

import (
	"slices"
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

const defaultPreamble = 25

func parseNumbers(text string) []int64 {
	fields := strings.Fields(text)
	numbers := make([]int64, len(fields))
	for i, field := range fields {
		v, err := strconv.ParseInt(field, 10, 64)
		if err != nil {
			panic(err)
		}
		numbers[i] = v
	}
	return numbers
}

func hasPairSum(window []int64, target int64) bool {
	for i := range len(window) {
		for j := i + 1; j < len(window); j++ {
			if window[i]+window[j] == target {
				return true
			}
		}
	}
	return false
}

func firstInvalid(numbers []int64, preamble int) (int, int64) {
	for i := preamble; i < len(numbers); i++ {
		target := numbers[i]
		if !hasPairSum(numbers[i-preamble:i], target) {
			return i, target
		}
	}
	panic("all numbers follow the encoding rule")
}

func part1(text string) int64 {
	_, target := firstInvalid(parseNumbers(text), defaultPreamble)
	return target
}

func part2(text string) int64 {
	numbers := parseNumbers(text)
	invalidIndex, target := firstInvalid(numbers, defaultPreamble)

	prefixPositions := map[int64]int{0: 0}
	var total int64
	for i, value := range numbers[:invalidIndex] {
		end := i + 1
		total += value
		if start, ok := prefixPositions[total-target]; ok && end-start >= 2 {
			group := numbers[start:end]
			return slices.Min(group) + slices.Max(group)
		}
		if _, exists := prefixPositions[total]; !exists {
			prefixPositions[total] = end
		}
	}
	panic("no contiguous range sums to the invalid number")
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), int64(675280050))
	aoc.Check(part2(text), int64(96081673))
}
