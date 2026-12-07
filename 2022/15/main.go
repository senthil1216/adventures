// Beacon Exclusion Zone.
package main

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type sensor struct {
	x, y, radius int64
}

type point struct {
	x, y int64
}

type interval struct {
	start, end int64
}

var intPattern = regexp.MustCompile(`-?\d+`)

func abs64(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

func scan(text string) ([]sensor, map[point]struct{}) {
	var sensors []sensor
	beacons := make(map[point]struct{})
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		matches := intPattern.FindAllString(line, -1)
		nums := make([]int64, len(matches))
		for i, m := range matches {
			n, err := strconv.ParseInt(m, 10, 64)
			if err != nil {
				panic(err)
			}
			nums[i] = n
		}
		x, y, bx, by := nums[0], nums[1], nums[2], nums[3]
		sensors = append(sensors, sensor{
			x:      x,
			y:      y,
			radius: abs64(x-bx) + abs64(y-by),
		})
		beacons[point{bx, by}] = struct{}{}
	}
	return sensors, beacons
}

func part1Row(text string, row int64) int64 {
	sensors, beacons := scan(text)
	var intervals []interval
	for _, s := range sensors {
		reach := s.radius - abs64(s.y-row)
		if reach >= 0 {
			intervals = append(intervals, interval{s.x - reach, s.x + reach})
		}
	}

	slices.SortFunc(intervals, func(a, b interval) int {
		return cmp.Or(cmp.Compare(a.start, b.start), cmp.Compare(a.end, b.end))
	})

	var merged []interval
	for _, iv := range intervals {
		if len(merged) > 0 && iv.start <= merged[len(merged)-1].end+1 {
			merged[len(merged)-1].end = max(merged[len(merged)-1].end, iv.end)
		} else {
			merged = append(merged, iv)
		}
	}

	var covered int64
	for _, iv := range merged {
		covered += iv.end - iv.start + 1
	}

	var known int64
	for b := range beacons {
		if b.y != row {
			continue
		}
		for _, iv := range merged {
			if iv.start <= b.x && b.x <= iv.end {
				known++
				break
			}
		}
	}
	return covered - known
}

func part2Limit(text string, limit int64) int64 {
	sensors, _ := scan(text)
	sums := make(map[int64]struct{})
	differences := make(map[int64]struct{})
	for _, s := range sensors {
		edge := s.radius + 1
		sums[s.x+s.y-edge] = struct{}{}
		sums[s.x+s.y+edge] = struct{}{}
		differences[s.x-s.y-edge] = struct{}{}
		differences[s.x-s.y+edge] = struct{}{}
	}

	// An isolated gap touches sensor perimeters or the outside of the search box.
	candidateSet := map[point]struct{}{
		{0, 0}:         {},
		{0, limit}:     {},
		{limit, 0}:     {},
		{limit, limit}: {},
	}
	for total := range sums {
		candidateSet[point{0, total}] = struct{}{}
		candidateSet[point{limit, total - limit}] = struct{}{}
		candidateSet[point{total, 0}] = struct{}{}
		candidateSet[point{total - limit, limit}] = struct{}{}
		for diff := range differences {
			x := (total + diff) >> 1
			y := (total - diff) >> 1
			candidateSet[point{x, y}] = struct{}{}
			candidateSet[point{x + 1, y}] = struct{}{}
			candidateSet[point{x, y + 1}] = struct{}{}
			candidateSet[point{x + 1, y + 1}] = struct{}{}
		}
	}
	for diff := range differences {
		candidateSet[point{0, -diff}] = struct{}{}
		candidateSet[point{limit, limit - diff}] = struct{}{}
		candidateSet[point{diff, 0}] = struct{}{}
		candidateSet[point{diff + limit, limit}] = struct{}{}
	}

	candidates := make([]point, 0, len(candidateSet))
	for p := range candidateSet {
		if 0 <= p.x && p.x <= limit && 0 <= p.y && p.y <= limit {
			candidates = append(candidates, p)
		}
	}
	slices.SortFunc(candidates, func(a, b point) int {
		return cmp.Or(cmp.Compare(a.x, b.x), cmp.Compare(a.y, b.y))
	})

	for _, p := range candidates {
		uncovered := true
		for _, s := range sensors {
			if abs64(p.x-s.x)+abs64(p.y-s.y) <= s.radius {
				uncovered = false
				break
			}
		}
		if uncovered {
			return p.x*4_000_000 + p.y
		}
	}
	panic("no uncovered position in the search area")
}

func part1(text string) int64 {
	return part1Row(text, 2_000_000)
}

func part2(text string) int64 {
	return part2Limit(text, 4_000_000)
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), int64(5108096))
	aoc.Check(part2(text), int64(10553942650264))
}
