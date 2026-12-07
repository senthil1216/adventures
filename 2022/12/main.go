// Hill Climbing Algorithm.
package main

import (
	"math"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type point struct {
	row, col int
}

func distancesFromEnd(text string) (map[point]int, map[point]byte, point) {
	heights := make(map[point]byte)
	var start, end point
	for row, line := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
		for col := 0; col < len(line); col++ {
			ch := line[col]
			p := point{row, col}
			switch ch {
			case 'S':
				start = p
				ch = 'a'
			case 'E':
				end = p
				ch = 'z'
			}
			heights[p] = ch
		}
	}

	distances := map[point]int{end: 0}
	pending := []point{end}
	for len(pending) > 0 {
		cur := pending[0]
		pending = pending[1:]
		curDist := distances[cur]
		curHeight := heights[cur]
		neighbors := [4]point{
			{cur.row - 1, cur.col},
			{cur.row + 1, cur.col},
			{cur.row, cur.col - 1},
			{cur.row, cur.col + 1},
		}
		for _, near := range neighbors {
			nearHeight, ok := heights[near]
			if !ok {
				continue
			}
			if _, seen := distances[near]; seen {
				continue
			}
			if int(nearHeight) >= int(curHeight)-1 {
				distances[near] = curDist + 1
				pending = append(pending, near)
			}
		}
	}
	return distances, heights, start
}

func part1(text string) int {
	distances, _, start := distancesFromEnd(text)
	return distances[start]
}

func part2(text string) int {
	distances, heights, _ := distancesFromEnd(text)
	best := math.MaxInt
	for p, d := range distances {
		if heights[p] == 'a' && d < best {
			best = d
		}
	}
	return best
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 456)
	aoc.Check(part2(text), 454)
}
