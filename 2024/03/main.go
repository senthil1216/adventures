// Mull It Over.
package main

import (
	"regexp"
	"strconv"

	"github.com/senthil1216/adventures/internal/aoc"
)

const multiplyPattern = `mul\(([0-9]{1,3}),([0-9]{1,3})\)`

var (
	multiplyRe     = regexp.MustCompile(multiplyPattern)
	instructionsRe = regexp.MustCompile(multiplyPattern + `|do\(\)|don't\(\)`)
)

func mustAtoi(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return v
}

func part1(text string) int {
	total := 0
	for _, match := range multiplyRe.FindAllStringSubmatch(text, -1) {
		total += mustAtoi(match[1]) * mustAtoi(match[2])
	}
	return total
}

func part2(text string) int {
	enabled := true
	total := 0
	for _, match := range instructionsRe.FindAllStringSubmatch(text, -1) {
		switch match[0] {
		case "do()":
			enabled = true
		case "don't()":
			enabled = false
		default:
			if enabled {
				total += mustAtoi(match[1]) * mustAtoi(match[2])
			}
		}
	}
	return total
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 196826776)
	aoc.Check(part2(text), 106780429)
}
