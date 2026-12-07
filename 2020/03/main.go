// Toboggan Trajectory.
package main

import (
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

func parseGrid(text string) []string {
	var grid []string
	for line := range strings.SplitSeq(text, "\n") {
		if line != "" {
			grid = append(grid, line)
		}
	}
	return grid
}

func countTrees(grid []string, down, right int) int {
	trees := 0
	for step, row := 1, down; row < len(grid); step, row = step+1, row+down {
		if grid[row][(step*right)%len(grid[row])] == '#' {
			trees++
		}
	}
	return trees
}

func part1(text string) int {
	return countTrees(parseGrid(text), 1, 3)
}

func part2(text string) int {
	grid := parseGrid(text)
	slopes := [][2]int{
		{1, 1},
		{1, 3},
		{1, 5},
		{1, 7},
		{2, 1},
	}
	product := 1
	for _, slope := range slopes {
		product *= countTrees(grid, slope[0], slope[1])
	}
	return product
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 171)
	aoc.Check(part2(text), 1206576000)
}
