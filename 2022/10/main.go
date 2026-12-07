// Cathode-Ray Tube.
package main

import (
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

// Glyphs used by the supplied CRT program.
var glyphs = map[string]byte{
	".##./#..#/#..#/####/#..#/#..#": 'A',
	"###./#..#/###./#..#/#..#/###.": 'B',
	"####/#.../###./#.../#.../####": 'E',
	"####/#.../###./#.../#.../#...": 'F',
	"#..#/#.#./##../#.#./#.#./#..#": 'K',
	"###./#..#/#..#/###./#.#./#..#": 'R',
	"####/...#/..#./.#../#.../####": 'Z',
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func registerValues(text string) []int {
	register := 1
	var values []int
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		values = append(values, register)
		if deltaStr, ok := strings.CutPrefix(line, "addx "); ok {
			values = append(values, register)
			delta, err := strconv.Atoi(deltaStr)
			if err != nil {
				panic(err)
			}
			register += delta
		}
	}
	return values
}

func part1(text string) int {
	total := 0
	for i, value := range registerValues(text) {
		cycle := i + 1
		if cycle == 20 || cycle == 60 || cycle == 100 || cycle == 140 || cycle == 180 || cycle == 220 {
			total += cycle * value
		}
	}
	return total
}

func renderScreen(text string) string {
	values := registerValues(text)
	pixels := make([]byte, len(values))
	for i, register := range values {
		if abs(i%40-register) <= 1 {
			pixels[i] = '#'
		} else {
			pixels[i] = '.'
		}
	}
	rows := make([]string, 0, (len(pixels)+39)/40)
	for start := 0; start < len(pixels); start += 40 {
		end := min(start+40, len(pixels))
		rows = append(rows, string(pixels[start:end]))
	}
	return strings.Join(rows, "\n")
}

func part2(text string) string {
	screen := renderScreen(text)
	rows := strings.Split(screen, "\n")
	if len(rows) != 6 {
		return screen
	}
	for _, row := range rows {
		if len(row) != 40 {
			return screen
		}
	}

	var letters strings.Builder
	var parts [6]string
	for col := 0; col < 40; col += 5 {
		for r, row := range rows {
			if row[col+4] != '.' {
				return screen
			}
			parts[r] = row[col : col+4]
		}
		letter, ok := glyphs[strings.Join(parts[:], "/")]
		if !ok {
			return screen
		}
		letters.WriteByte(letter)
	}
	return letters.String()
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 15220)
	aoc.Check(part2(text), "RFZEKBFA")
}
