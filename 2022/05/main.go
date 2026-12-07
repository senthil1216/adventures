// Supply Stacks.
package main

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/senthil1216/adventures/internal/aoc"
)

var numberPattern = regexp.MustCompile(`\d+`)

type stackColumn struct {
	label int
	index int
}

func topCrates(text string, preserveOrder bool) string {
	trimmed := strings.TrimRightFunc(text, unicode.IsSpace)
	drawing, instructions, ok := strings.Cut(trimmed, "\n\n")
	if !ok {
		panic("invalid input format")
	}

	drawingLines := strings.Split(drawing, "\n")
	rows := drawingLines[:len(drawingLines)-1]
	labels := drawingLines[len(drawingLines)-1]

	matches := numberPattern.FindAllStringIndex(labels, -1)
	columns := make([]stackColumn, 0, len(matches))
	stacks := make(map[int][]byte, len(matches))
	for _, match := range matches {
		label, err := strconv.Atoi(labels[match[0]:match[1]])
		if err != nil {
			panic(err)
		}
		columns = append(columns, stackColumn{label: label, index: match[0]})
		stacks[label] = nil
	}

	for i := len(rows) - 1; i >= 0; i-- {
		row := rows[i]
		for _, col := range columns {
			if col.index < len(row) && unicode.IsLetter(rune(row[col.index])) {
				stacks[col.label] = append(stacks[col.label], row[col.index])
			}
		}
	}

	for _, line := range strings.Split(instructions, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 6 {
			continue
		}
		size, err := strconv.Atoi(fields[1])
		if err != nil {
			panic(err)
		}
		start, err := strconv.Atoi(fields[3])
		if err != nil {
			panic(err)
		}
		end, err := strconv.Atoi(fields[5])
		if err != nil {
			panic(err)
		}
		if size == 0 || start == end {
			continue
		}
		src := stacks[start]
		split := len(src) - size
		crates := src[split:]
		stacks[start] = src[:split]
		if preserveOrder {
			stacks[end] = append(stacks[end], crates...)
		} else {
			for i := len(crates) - 1; i >= 0; i-- {
				stacks[end] = append(stacks[end], crates[i])
			}
		}
	}

	var result strings.Builder
	result.Grow(len(columns))
	for _, col := range columns {
		stack := stacks[col.label]
		result.WriteByte(stack[len(stack)-1])
	}
	return result.String()
}

func part1(text string) string {
	return topCrates(text, false)
}

func part2(text string) string {
	return topCrates(text, true)
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), "SPFMVDTZT")
	aoc.Check(part2(text), "ZFSJBPRFP")
}
