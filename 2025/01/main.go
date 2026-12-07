// Secret Entrance.
package main

import (
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

const (
	dialSize = 100
	startPos = 50
)

func parseRotations(text string) []int {
	var rotations []int
	for line := range strings.Lines(text) {
		line = strings.TrimSuffix(line, "\n")
		if line == "" {
			continue
		}
		distance, err := strconv.Atoi(line[1:])
		if err != nil {
			panic(err)
		}
		if line[0] == 'L' {
			distance = -distance
		}
		rotations = append(rotations, distance)
	}
	return rotations
}

func mod(a, m int) int {
	return ((a % m) + m) % m
}

func part1(text string) int {
	position := startPos
	count := 0
	for _, rotation := range parseRotations(text) {
		position = mod(position+rotation, dialSize)
		if position == 0 {
			count++
		}
	}
	return count
}

func part2(text string) int {
	position := startPos
	count := 0
	for _, rotation := range parseRotations(text) {
		absRotation := rotation
		if absRotation < 0 {
			absRotation = -absRotation
		}
		fullTurns := absRotation / dialSize
		remaining := absRotation % dialSize
		distanceToZero := position
		if rotation > 0 {
			distanceToZero = -position
		}
		// Starting at zero requires a full turn to click back onto it.
		clicksToZero := mod(distanceToZero, dialSize)
		if clicksToZero == 0 {
			clicksToZero = dialSize
		}
		count += fullTurns
		if remaining >= clicksToZero {
			count++
		}
		position = mod(position+rotation, dialSize)
	}
	return count
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 1026)
	aoc.Check(part2(text), 5923)
}
