// Binary Boarding.
package main

import (
	"slices"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

func seatIDs(text string) []int {
	fields := strings.Fields(text)
	seats := make([]int, 0, len(fields))
	for _, code := range fields {
		id := 0
		for i := range len(code) {
			id <<= 1
			if code[i] == 'B' || code[i] == 'R' {
				id |= 1
			}
		}
		seats = append(seats, id)
	}
	slices.Sort(seats)
	return slices.Compact(seats)
}

func part1(text string) int {
	seats := seatIDs(text)
	return seats[len(seats)-1]
}

func part2(text string) int {
	seats := seatIDs(text)
	for i := range len(seats) - 1 {
		if seats[i+1] == seats[i]+2 {
			return seats[i] + 1
		}
	}
	panic("no missing seat with both neighbors present")
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 832)
	aoc.Check(part2(text), 517)
}
