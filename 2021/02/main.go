// Dive!
package main

import (
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type command struct {
	direction string
	distance  int
}

func parseCommands(text string) []command {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	commands := make([]command, 0, len(lines))
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		distance, err := strconv.Atoi(fields[1])
		if err != nil {
			panic(err)
		}
		commands = append(commands, command{direction: fields[0], distance: distance})
	}
	return commands
}

func part1(text string) int {
	horizontal, depth := 0, 0
	for _, cmd := range parseCommands(text) {
		switch cmd.direction {
		case "forward":
			horizontal += cmd.distance
		case "down":
			depth += cmd.distance
		case "up":
			depth -= cmd.distance
		}
	}
	return horizontal * depth
}

func part2(text string) int {
	horizontal, depth, aim := 0, 0, 0
	for _, cmd := range parseCommands(text) {
		switch cmd.direction {
		case "forward":
			horizontal += cmd.distance
			depth += aim * cmd.distance
		case "down":
			aim += cmd.distance
		case "up":
			aim -= cmd.distance
		}
	}
	return horizontal * depth
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 1893605)
	aoc.Check(part2(text), 2120734350)
}
