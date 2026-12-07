// Seating System.
package main

import (
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

var directions = [8][2]int{
	{-1, -1}, {-1, 0}, {-1, 1},
	{0, -1}, {0, 1},
	{1, -1}, {1, 0}, {1, 1},
}

func occupiedAtEquilibrium(text string, lineOfSight bool, threshold int) int {
	var grid []string
	for line := range strings.SplitSeq(text, "\n") {
		if line != "" {
			grid = append(grid, line)
		}
	}

	seatIndex := make([][]int, len(grid))
	var seatCoords [][2]int
	var occupied []bool

	for r, line := range grid {
		seatIndex[r] = make([]int, len(line))
		for c := range len(line) {
			if line[c] == 'L' || line[c] == '#' {
				seatIndex[r][c] = len(seatCoords)
				seatCoords = append(seatCoords, [2]int{r, c})
				occupied = append(occupied, line[c] == '#')
			} else {
				seatIndex[r][c] = -1
			}
		}
	}

	neighbors := make([][]int, len(seatCoords))
	for i, coord := range seatCoords {
		for _, d := range directions {
			r, c := coord[0]+d[0], coord[1]+d[1]
			for r >= 0 && r < len(grid) && c >= 0 && c < len(grid[r]) {
				if idx := seatIndex[r][c]; idx != -1 {
					neighbors[i] = append(neighbors[i], idx)
					break
				}
				if !lineOfSight {
					break
				}
				r += d[0]
				c += d[1]
			}
		}
	}

	next := make([]bool, len(occupied))
	for {
		changed := false
		for i, nearby := range neighbors {
			count := 0
			for _, j := range nearby {
				if occupied[j] {
					count++
				}
			}
			occ := occupied[i]
			nextOcc := (occ && count < threshold) || (!occ && count == 0)
			next[i] = nextOcc
			if nextOcc != occ {
				changed = true
			}
		}
		if !changed {
			total := 0
			for _, occ := range occupied {
				if occ {
					total++
				}
			}
			return total
		}
		occupied, next = next, occupied
	}
}

func part1(text string) int {
	return occupiedAtEquilibrium(text, false, 4)
}

func part2(text string) int {
	return occupiedAtEquilibrium(text, true, 5)
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 2243)
	aoc.Check(part2(text), 2027)
}
