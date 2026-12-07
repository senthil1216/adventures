// Adapter Array.
package main

import (
	"slices"
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

func parseAdapters(text string) []int {
	fields := strings.Fields(text)
	adapters := make([]int, len(fields))
	for i, field := range fields {
		v, err := strconv.Atoi(field)
		if err != nil {
			panic(err)
		}
		adapters[i] = v
	}
	slices.Sort(adapters)
	return adapters
}

func part1(text string) int {
	adapters := parseAdapters(text)
	diff1, diff3 := 0, 1
	prev := 0
	for _, adapter := range adapters {
		switch adapter - prev {
		case 1:
			diff1++
		case 3:
			diff3++
		}
		prev = adapter
	}
	return diff1 * diff3
}

func part2(text string) int64 {
	adapters := parseAdapters(text)
	if len(adapters) == 0 {
		return 1
	}
	paths := map[int]int64{0: 1}
	for _, adapter := range adapters {
		paths[adapter] = paths[adapter-1] + paths[adapter-2] + paths[adapter-3]
	}
	return paths[adapters[len(adapters)-1]]
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 1885)
	aoc.Check(part2(text), int64(2024782584832))
}
