// Lanternfish.
package main

import (
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

func population(text string, days int) int64 {
	var timers [9]int64
	for _, token := range strings.Split(strings.TrimSpace(text), ",") {
		timer, err := strconv.Atoi(token)
		if err != nil {
			panic(err)
		}
		timers[timer]++
	}

	for range days {
		spawning := timers[0]
		copy(timers[:8], timers[1:])
		timers[8] = spawning
		timers[6] += spawning
	}

	var total int64
	for _, count := range timers {
		total += count
	}
	return total
}

func part1(text string) int64 {
	return population(text, 80)
}

func part2(text string) int64 {
	return population(text, 256)
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 358214)
	aoc.Check(part2(text), 1622533344325)
}
