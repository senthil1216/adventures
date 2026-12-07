// Pyroclastic Flow.
package main

import (
	"slices"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type offset struct {
	dx, dy int
}

const (
	width         = 7
	snapshotDepth = 64
)

var shapes = [][]offset{
	{{0, 0}, {1, 0}, {2, 0}, {3, 0}},
	{{1, 0}, {0, 1}, {1, 1}, {2, 1}, {1, 2}},
	{{0, 0}, {1, 0}, {2, 0}, {2, 1}, {2, 2}},
	{{0, 0}, {0, 1}, {0, 2}, {0, 3}},
	{{0, 0}, {1, 0}, {0, 1}, {1, 1}},
}

type stateKey struct {
	shapeIdx int
	jetIdx   int
	snapshot [snapshotDepth]uint8
}

type record struct {
	count  int64
	height int64
}

func towerHeight(text string, target int64) int64 {
	jets := strings.TrimSpace(text)
	rows := []uint8{(1 << width) - 1}
	var height, count, skippedHeight int64
	jetIndex := 0
	seen := make(map[stateKey]record)
	var lowestChecks []int64

	rowAt := func(y int64) uint8 {
		if y < 0 || int(y) >= len(rows) {
			return 0
		}
		return rows[y]
	}

	fits := func(shape []offset, x int, y int64) bool {
		for _, off := range shape {
			nx := x + off.dx
			if nx < 0 || nx >= width {
				return false
			}
			if rowAt(y+int64(off.dy))&(1<<uint(nx)) != 0 {
				return false
			}
		}
		return true
	}

	for count < target {
		shape := shapes[count%int64(len(shapes))]
		x := 2
		y := height + 4
		for {
			push := -1
			if jets[jetIndex] == '>' {
				push = 1
			}
			jetIndex = (jetIndex + 1) % len(jets)
			if fits(shape, x+push, y) {
				x += push
			}
			if !fits(shape, x, y-1) {
				break
			}
			y--
		}

		for _, off := range shape {
			row := y + int64(off.dy)
			for int64(len(rows)) <= row {
				rows = append(rows, 0)
			}
			rows[row] |= 1 << uint(x+off.dx)
			height = max(height, row)
		}
		count++
		if skippedHeight > 0 {
			continue
		}
		lowestChecks = append(lowestChecks, y-1)
		if height < snapshotDepth {
			continue
		}

		bottom := height - snapshotDepth + 1
		var snap [snapshotDepth]uint8
		for i := range snapshotDepth {
			snap[i] = rowAt(bottom + int64(i))
		}
		key := stateKey{
			shapeIdx: int(count % int64(len(shapes))),
			jetIdx:   jetIndex,
			snapshot: snap,
		}
		prev, ok := seen[key]
		seen[key] = record{count: count, height: height}
		if !ok {
			continue
		}

		period := count - prev.count
		repeats := (target - count) / period
		// A repeat is safe only if the cycle never checked below its saved rows.
		if repeats > 0 && slices.Min(lowestChecks[prev.count:count]) >= prev.height-snapshotDepth+1 {
			skippedHeight = repeats * (height - prev.height)
			count += repeats * period
		}
	}

	return height + skippedHeight
}

func part1(text string) int64 {
	return towerHeight(text, 2022)
}

func part2(text string) int64 {
	return towerHeight(text, 1_000_000_000_000)
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), int64(3085))
	aoc.Check(part2(text), int64(1535483870924))
}
