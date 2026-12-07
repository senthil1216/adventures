// Treetop Tree House.
package main

import (
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

var directions = [4][2]int{
	{0, -1},
	{0, 1},
	{-1, 0},
	{1, 0},
}

func visibleAlong(grid []string, row, col, dr, dc int) bool {
	height := grid[row][col]
	for r, c := row+dr, col+dc; 0 <= r && r < len(grid) && 0 <= c && c < len(grid[r]); r, c = r+dr, c+dc {
		if grid[r][c] >= height {
			return false
		}
	}
	return true
}

func viewingDistance(grid []string, row, col, dr, dc int) int {
	height := grid[row][col]
	distance := 0
	for r, c := row+dr, col+dc; 0 <= r && r < len(grid) && 0 <= c && c < len(grid[r]); r, c = r+dr, c+dc {
		distance++
		if grid[r][c] >= height {
			return distance
		}
	}
	return distance
}

func part1(text string) int {
	grid := strings.Split(strings.TrimSpace(text), "\n")
	visible := 0
	for row, line := range grid {
		for col := range len(line) {
			for _, dir := range directions {
				if visibleAlong(grid, row, col, dir[0], dir[1]) {
					visible++
					break
				}
			}
		}
	}
	return visible
}

func part2(text string) int {
	grid := strings.Split(strings.TrimSpace(text), "\n")
	best := 0
	for row, line := range grid {
		for col := range len(line) {
			score := 1
			for _, dir := range directions {
				score *= viewingDistance(grid, row, col, dir[0], dir[1])
			}
			if score > best {
				best = score
			}
		}
	}
	return best
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 1805)
	aoc.Check(part2(text), 444528)
}
