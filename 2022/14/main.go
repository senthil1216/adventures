// Regolith Reservoir.
package main

import (
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type point struct {
	x, y int
}

var source = point{500, 0}

func rocks(text string) map[point]struct{} {
	occupied := make(map[point]struct{})
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, " -> ")
		path := make([]point, len(parts))
		for i, part := range parts {
			sx, sy, _ := strings.Cut(part, ",")
			x, err := strconv.Atoi(sx)
			if err != nil {
				panic(err)
			}
			y, err := strconv.Atoi(sy)
			if err != nil {
				panic(err)
			}
			path[i] = point{x, y}
			occupied[path[i]] = struct{}{}
		}
		for i := 0; i+1 < len(path); i++ {
			a, b := path[i], path[i+1]
			for x := min(a.x, b.x); x <= max(a.x, b.x); x++ {
				for y := min(a.y, b.y); y <= max(a.y, b.y); y++ {
					occupied[point{x, y}] = struct{}{}
				}
			}
		}
	}
	return occupied
}

func settledSand(text string, hasFloor bool) int {
	occupied := rocks(text)
	abyss := 0
	for p := range occupied {
		abyss = max(abyss, p.y)
	}
	floor := abyss + 2
	count := 0
	path := []point{source}

	for len(path) > 0 {
		if _, blocked := occupied[source]; blocked {
			break
		}
		cur := path[len(path)-1]
		if !hasFloor && cur.y > abyss {
			break
		}

		moved := false
		candidates := [3]point{
			{cur.x, cur.y + 1},
			{cur.x - 1, cur.y + 1},
			{cur.x + 1, cur.y + 1},
		}
		for _, near := range candidates {
			if _, taken := occupied[near]; !taken && (!hasFloor || near.y < floor) {
				path = append(path, near)
				moved = true
				break
			}
		}
		if !moved {
			occupied[cur] = struct{}{}
			path = path[:len(path)-1]
			count++
		}
	}
	return count
}

func part1(text string) int {
	return settledSand(text, false)
}

func part2(text string) int {
	return settledSand(text, true)
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 715)
	aoc.Check(part2(text), 25248)
}
