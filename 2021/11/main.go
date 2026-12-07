// Dumbo Octopus.
package main

import (
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type point struct {
	row, col int
}

var offsets = [8]point{
	{-1, -1}, {-1, 0}, {-1, 1},
	{0, -1}, {0, 1},
	{1, -1}, {1, 0}, {1, 1},
}

func parseEnergyLevels(text string) [][]int {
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

func step(energies [][]int) int {
	rows, cols := len(energies), len(energies[0])
	var pending []point
	for r := range rows {
		for c := range cols {
			energies[r][c]++
			if energies[r][c] == 10 {
				pending = append(pending, point{r, c})
			}
		}
	}

	var flashed []point
	for len(pending) > 0 {
		p := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		flashed = append(flashed, p)
		for _, off := range offsets {
			nr, nc := p.row+off.row, p.col+off.col
			if nr >= 0 && nr < rows && nc >= 0 && nc < cols {
				energies[nr][nc]++
				if energies[nr][nc] == 10 {
					pending = append(pending, point{nr, nc})
				}
			}
		}
	}

	for _, p := range flashed {
		energies[p.row][p.col] = 0
	}
	return len(flashed)
}

func part1(text string) int {
	energies := parseEnergyLevels(text)
	total := 0
	for range 100 {
		total += step(energies)
	}
	return total
}

func part2(text string) int {
	energies := parseEnergyLevels(text)
	size := len(energies) * len(energies[0])
	steps := 1
	for step(energies) != size {
		steps++
	}
	return steps
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 1599)
	aoc.Check(part2(text), 418)
}
