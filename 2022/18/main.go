// Boiling Boulders.
package main

import (
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type point struct {
	x, y, z int
}

func cubes(text string) map[point]struct{} {
	droplet := make(map[point]struct{})
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		x, err := strconv.Atoi(parts[0])
		if err != nil {
			panic(err)
		}
		y, err := strconv.Atoi(parts[1])
		if err != nil {
			panic(err)
		}
		z, err := strconv.Atoi(parts[2])
		if err != nil {
			panic(err)
		}
		droplet[point{x, y, z}] = struct{}{}
	}
	return droplet
}

func adjacent(p point) [6]point {
	return [6]point{
		{p.x - 1, p.y, p.z},
		{p.x + 1, p.y, p.z},
		{p.x, p.y - 1, p.z},
		{p.x, p.y + 1, p.z},
		{p.x, p.y, p.z - 1},
		{p.x, p.y, p.z + 1},
	}
}

func part1(text string) int {
	droplet := cubes(text)
	surface := 0
	for cube := range droplet {
		for _, near := range adjacent(cube) {
			if _, ok := droplet[near]; !ok {
				surface++
			}
		}
	}
	return surface
}

func part2(text string) int {
	droplet := cubes(text)
	if len(droplet) == 0 {
		return 0
	}

	first := true
	var minX, maxX, minY, maxY, minZ, maxZ int
	for p := range droplet {
		if first {
			minX, maxX = p.x, p.x
			minY, maxY = p.y, p.y
			minZ, maxZ = p.z, p.z
			first = false
			continue
		}
		minX, maxX = min(minX, p.x), max(maxX, p.x)
		minY, maxY = min(minY, p.y), max(maxY, p.y)
		minZ, maxZ = min(minZ, p.z), max(maxZ, p.z)
	}
	minX--
	maxX++
	minY--
	maxY++
	minZ--
	maxZ++

	outside := point{minX, minY, minZ}
	pending := []point{outside}
	visited := map[point]struct{}{outside: {}}
	surface := 0
	for len(pending) > 0 {
		cur := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		for _, near := range adjacent(cur) {
			if _, ok := droplet[near]; ok {
				surface++
				continue
			}
			if minX <= near.x && near.x <= maxX &&
				minY <= near.y && near.y <= maxY &&
				minZ <= near.z && near.z <= maxZ {
				if _, seen := visited[near]; !seen {
					visited[near] = struct{}{}
					pending = append(pending, near)
				}
			}
		}
	}
	return surface
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 4340)
	aoc.Check(part2(text), 2468)
}
