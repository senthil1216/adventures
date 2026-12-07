// Binary Diagnostic.
package main

import (
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

func part1(text string) int {
	rows := strings.Fields(text)
	width := len(rows[0])
	gamma := 0
	for col := range width {
		ones := 0
		for _, row := range rows {
			if row[col] == '1' {
				ones++
			}
		}
		gamma <<= 1
		if ones >= len(rows)-ones {
			gamma |= 1
		}
	}
	mask := (1 << width) - 1
	return gamma * (gamma ^ mask)
}

func rating(rows []string, mostCommon bool) int {
	current := rows
	for index := range len(rows[0]) {
		if len(current) == 1 {
			break
		}
		ones := 0
		for _, row := range current {
			if row[index] == '1' {
				ones++
			}
		}
		zeros := len(current) - ones
		if zeros == 0 || ones == 0 {
			continue
		}
		keep := byte('0')
		if (ones >= zeros) == mostCommon {
			keep = '1'
		}
		next := make([]string, 0, len(current))
		for _, row := range current {
			if row[index] == keep {
				next = append(next, row)
			}
		}
		current = next
	}
	value, err := strconv.ParseInt(current[0], 2, 64)
	if err != nil {
		panic(err)
	}
	return int(value)
}

func part2(text string) int {
	rows := strings.Fields(text)
	return rating(rows, true) * rating(rows, false)
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 841526)
	aoc.Check(part2(text), 4790390)
}
