// Smoke Basin.
package main

import (
	"slices"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type point struct {
	row, col int
}

var dirs = [4]point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

func parseHeightmap(text string) [][]int {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	grid := make([][]int, len(lines))
	for r, line := range lines {
		row := make([]int, len(line))
		for c := range len(line) {
			row[c] = int(line[c] - '0')
		}
		grid[r] = row
	}
	return grid
}

func part1(text string) int {
	heights := parseHeightmap(text)
	rows, cols := len(heights), len(heights[0])
	risk := 0
	for r := range rows {
		for c := range cols {
			h := heights[r][c]
			lowest := true
			for _, d := range dirs {
				nr, nc := r+d.row, c+d.col
				if nr >= 0 && nr < rows && nc >= 0 && nc < cols && h >= heights[nr][nc] {
					lowest = false
					break
				}
			}
			if lowest {
				risk += h + 1
			}
		}
	}
	return risk
}

func part2(text string) int {
	heights := parseHeightmap(text)
	rows, cols := len(heights), len(heights[0])
	visited := make([][]bool, rows)
	for r := range rows {
		visited[r] = make([]bool, cols)
	}

	var sizes []int
	for r := range rows {
		for c := range cols {
			if heights[r][c] == 9 || visited[r][c] {
				continue
			}
			visited[r][c] = true
			pending := []point{{r, c}}
			size := 0
			for len(pending) > 0 {
				p := pending[len(pending)-1]
				pending = pending[:len(pending)-1]
				size++
				for _, d := range dirs {
					nr, nc := p.row+d.row, p.col+d.col
					if nr >= 0 && nr < rows && nc >= 0 && nc < cols && !visited[nr][nc] && heights[nr][nc] != 9 {
						visited[nr][nc] = true
						pending = append(pending, point{nr, nc})
					}
				}
			}
			sizes = append(sizes, size)
		}
	}

	slices.Sort(sizes)
	n := len(sizes)
	return sizes[n-1] * sizes[n-2] * sizes[n-3]
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 550)
	aoc.Check(part2(text), 1100682)
}
