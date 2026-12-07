// Rope Bridge.
package main

import (
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type point struct {
	x, y int
}

var directions = map[string]point{
	"U": {0, 1},
	"D": {0, -1},
	"L": {-1, 0},
	"R": {1, 0},
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func sign(n int) int {
	switch {
	case n > 0:
		return 1
	case n < 0:
		return -1
	default:
		return 0
	}
}

func tailPositions(text string, length int) int {
	knots := make([]point, length)
	visited := map[point]struct{}{knots[length-1]: {}}

	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		delta := directions[fields[0]]
		distance, err := strconv.Atoi(fields[1])
		if err != nil {
			panic(err)
		}
		for range distance {
			knots[0].x += delta.x
			knots[0].y += delta.y
			for i := 1; i < length; i++ {
				gapX := knots[i-1].x - knots[i].x
				gapY := knots[i-1].y - knots[i].y
				if max(abs(gapX), abs(gapY)) <= 1 {
					break
				}
				knots[i].x += sign(gapX)
				knots[i].y += sign(gapY)
			}
			visited[knots[length-1]] = struct{}{}
		}
	}
	return len(visited)
}

func part1(text string) int {
	return tailPositions(text, 2)
}

func part2(text string) int {
	return tailPositions(text, 10)
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 6256)
	aoc.Check(part2(text), 2665)
}
