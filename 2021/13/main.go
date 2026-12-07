// Transparent Origami.
package main

import (
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type point struct {
	x, y int
}

type foldInstruction struct {
	axis byte
	line int
}

// Glyphs used by the supplied input and the square O in the worked example.
var glyphs = map[string]byte{
	".##./#..#/#..#/####/#..#/#..#": 'A',
	"####/#.../###./#.../#.../#...": 'F',
	".##./#..#/#.../#.##/#..#/.###": 'G',
	"#..#/#..#/####/#..#/#..#/#..#": 'H',
	"..##/...#/...#/...#/#..#/.##.": 'J',
	"#####/#...#/#...#/#...#/#####": 'O',
}

func mustAtoi(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return v
}

func parse(text string) (map[point]struct{}, []foldInstruction) {
	coordsPart, instrPart, ok := strings.Cut(strings.TrimSpace(text), "\n\n")
	if !ok {
		panic("invalid input format")
	}

	dots := make(map[point]struct{})
	for _, line := range strings.Split(coordsPart, "\n") {
		xStr, yStr, ok := strings.Cut(line, ",")
		if !ok {
			panic("invalid coordinate: " + line)
		}
		dots[point{x: mustAtoi(xStr), y: mustAtoi(yStr)}] = struct{}{}
	}

	var folds []foldInstruction
	for _, line := range strings.Split(instrPart, "\n") {
		rest := strings.TrimPrefix(line, "fold along ")
		axisStr, valStr, ok := strings.Cut(rest, "=")
		if !ok || len(axisStr) != 1 {
			panic("invalid fold instruction: " + line)
		}
		folds = append(folds, foldInstruction{axis: axisStr[0], line: mustAtoi(valStr)})
	}
	return dots, folds
}

func foldDots(dots map[point]struct{}, instr foldInstruction) map[point]struct{} {
	next := make(map[point]struct{}, len(dots))
	if instr.axis == 'x' {
		for p := range dots {
			if p.x == instr.line {
				continue
			}
			next[point{x: min(p.x, 2*instr.line-p.x), y: p.y}] = struct{}{}
		}
	} else {
		for p := range dots {
			if p.y == instr.line {
				continue
			}
			next[point{x: p.x, y: min(p.y, 2*instr.line-p.y)}] = struct{}{}
		}
	}
	return next
}

func render(dots map[point]struct{}) []string {
	var minX, maxX, minY, maxY int
	first := true
	for p := range dots {
		if first {
			minX, maxX, minY, maxY = p.x, p.x, p.y, p.y
			first = false
			continue
		}
		minX = min(minX, p.x)
		maxX = max(maxX, p.x)
		minY = min(minY, p.y)
		maxY = max(maxY, p.y)
	}

	rows := make([]string, 0, maxY-minY+1)
	buf := make([]byte, maxX-minX+1)
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			if _, ok := dots[point{x: x, y: y}]; ok {
				buf[x-minX] = '#'
			} else {
				buf[x-minX] = '.'
			}
		}
		rows = append(rows, string(buf))
	}
	return rows
}

func readCode(rows []string) string {
	width := len(rows[0])
	isBlankCol := func(col int) bool {
		for _, row := range rows {
			if row[col] == '#' {
				return false
			}
		}
		return true
	}

	var letters strings.Builder
	for col := 0; col < width; {
		if isBlankCol(col) {
			col++
			continue
		}
		start := col
		for col < width && !isBlankCol(col) {
			col++
		}
		parts := make([]string, len(rows))
		for r, row := range rows {
			parts[r] = row[start:col]
		}
		glyph := strings.Join(parts, "/")
		letter, ok := glyphs[glyph]
		if !ok {
			panic("unrecognized letter in folded paper:\n" + strings.Join(rows, "\n"))
		}
		letters.WriteByte(letter)
	}
	return letters.String()
}

func part1(text string) int {
	dots, folds := parse(text)
	return len(foldDots(dots, folds[0]))
}

func part2(text string) string {
	dots, folds := parse(text)
	for _, instruction := range folds {
		dots = foldDots(dots, instruction)
	}
	return readCode(render(dots))
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 785)
	aoc.Check(part2(text), "FJAHJGAH")
}
