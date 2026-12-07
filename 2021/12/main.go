// Passage Pathing.
package main

import (
	"slices"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type visitState struct {
	cave        int
	seen        uint64
	revisitLeft bool
}

func countPaths(text string, canRevisit bool) int {
	ids := make(map[string]int)
	var isLarge []bool
	var smallBit []uint64
	var adj [][]int
	smallCount := 0

	caveID := func(name string) int {
		if id, ok := ids[name]; ok {
			return id
		}
		id := len(ids)
		ids[name] = id
		large := name == strings.ToUpper(name)
		isLarge = append(isLarge, large)
		var bit uint64
		if !large && name != "start" && name != "end" {
			bit = 1 << smallCount
			smallCount++
		}
		smallBit = append(smallBit, bit)
		adj = append(adj, nil)
		return id
	}

	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		if line == "" {
			continue
		}
		first, second, ok := strings.Cut(line, "-")
		if !ok {
			panic("invalid edge: " + line)
		}
		u, v := caveID(first), caveID(second)
		if !slices.Contains(adj[u], v) {
			adj[u] = append(adj[u], v)
		}
		if !slices.Contains(adj[v], u) {
			adj[v] = append(adj[v], u)
		}
	}

	startID := ids["start"]
	endID := ids["end"]
	memo := make(map[visitState]int)

	var visit func(cave int, seen uint64, revisitLeft bool) int
	visit = func(cave int, seen uint64, revisitLeft bool) int {
		if cave == endID {
			return 1
		}
		key := visitState{cave: cave, seen: seen, revisitLeft: revisitLeft}
		if cached, ok := memo[key]; ok {
			return cached
		}
		total := 0
		for _, neighbor := range adj[cave] {
			if neighbor == startID {
				continue
			}
			if isLarge[neighbor] {
				total += visit(neighbor, seen, revisitLeft)
			} else if bit := smallBit[neighbor]; seen&bit == 0 {
				total += visit(neighbor, seen|bit, revisitLeft)
			} else if revisitLeft {
				total += visit(neighbor, seen, false)
			}
		}
		memo[key] = total
		return total
	}

	return visit(startID, 0, canRevisit)
}

func part1(text string) int {
	return countPaths(text, false)
}

func part2(text string) int {
	return countPaths(text, true)
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 3463)
	aoc.Check(part2(text), 91533)
}
