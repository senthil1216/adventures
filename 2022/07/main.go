// No Space Left On Device.
package main

import (
	"math"
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

func dirKey(path []string) string {
	if len(path) == 0 {
		return ""
	}
	return "/" + strings.Join(path, "/")
}

func directorySizes(text string) map[string]int {
	var current []string
	sizes := make(map[string]int)
	seenFiles := make(map[string]struct{})

	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		if destination, ok := strings.CutPrefix(line, "$ cd "); ok {
			switch destination {
			case "/":
				current = current[:0]
			case "..":
				if len(current) > 0 {
					current = current[:len(current)-1]
				}
			default:
				current = append(current, destination)
			}
		} else if len(line) > 0 && '0' <= line[0] && line[0] <= '9' {
			sizeStr, filename, ok := strings.Cut(line, " ")
			if !ok {
				continue
			}
			filePath := dirKey(current) + "/" + filename
			if _, seen := seenFiles[filePath]; seen {
				continue
			}
			seenFiles[filePath] = struct{}{}
			size, err := strconv.Atoi(sizeStr)
			if err != nil {
				panic(err)
			}
			for depth := range len(current) + 1 {
				sizes[dirKey(current[:depth])] += size
			}
		}
	}
	return sizes
}

func part1(text string) int {
	total := 0
	for _, size := range directorySizes(text) {
		if size <= 100_000 {
			total += size
		}
	}
	return total
}

func part2(text string) int {
	sizes := directorySizes(text)
	needed := sizes[""] - 40_000_000
	best := math.MaxInt
	for _, size := range sizes {
		if size >= needed && size < best {
			best = size
		}
	}
	return best
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 1297683)
	aoc.Check(part2(text), 5756764)
}
