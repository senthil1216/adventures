package main

import (
	"sort"
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

func getSorted(text string) []int {
	inputs := strings.Split(text, "\n")
	m := make(map[int]int)
	for i := range len(inputs) {
		key, err := strconv.Atoi(inputs[i])
		if err != nil {
			continue
		}
		m[key]++
	}
	keys := make([]int, 0, len(m))
	for i := range m {
		keys = append(keys, i)
	}
	sort.Slice(keys, func(i, j int) bool {
		return m[keys[i]] > m[keys[j]]
	})
	return keys
}

func part1(text string) int {
	keys := getSorted(text)
	retVal := 1
	for i := range 3 {
		retVal *= keys[i]
	}
	return retVal
}

func part2(text string) int {
	keys := getSorted(text)
	retVal := 1
	totalLen := len(keys)
	for i := range 3 {
		retVal *= keys[totalLen-i-1]
	}
	return retVal
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 236505828)
	aoc.Check(part2(text), 275757876)
}
