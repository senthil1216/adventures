// Giant Squid.
package main

import (
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

func mustAtoi(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return v
}

func hasWinningLine(board [][]int, drawn map[int]bool) bool {
	for _, row := range board {
		complete := true
		for _, v := range row {
			if !drawn[v] {
				complete = false
				break
			}
		}
		if complete {
			return true
		}
	}
	for col := range len(board[0]) {
		complete := true
		for row := range len(board) {
			if !drawn[board[row][col]] {
				complete = false
				break
			}
		}
		if complete {
			return true
		}
	}
	return false
}

func unmarkedSum(board [][]int, drawn map[int]bool) int {
	total := 0
	for _, row := range board {
		for _, v := range row {
			if !drawn[v] {
				total += v
			}
		}
	}
	return total
}

func winningScores(text string) []int {
	blocks := strings.Split(strings.TrimSpace(text), "\n\n")
	drawParts := strings.Split(blocks[0], ",")
	draws := make([]int, len(drawParts))
	for i, part := range drawParts {
		draws[i] = mustAtoi(part)
	}

	boards := make([][][]int, len(blocks)-1)
	for i, block := range blocks[1:] {
		lines := strings.Split(block, "\n")
		board := make([][]int, len(lines))
		for r, line := range lines {
			fields := strings.Fields(line)
			row := make([]int, len(fields))
			for c, field := range fields {
				row[c] = mustAtoi(field)
			}
			board[r] = row
		}
		boards[i] = board
	}

	won := make([]bool, len(boards))
	remaining := len(boards)
	drawn := make(map[int]bool)
	scores := make([]int, 0, len(boards))

	for _, number := range draws {
		drawn[number] = true
		for i, board := range boards {
			if won[i] {
				continue
			}
			if hasWinningLine(board, drawn) {
				won[i] = true
				remaining--
				scores = append(scores, number*unmarkedSum(board, drawn))
			}
		}
		if remaining == 0 {
			break
		}
	}
	return scores
}

func part1(text string) int {
	return winningScores(text)[0]
}

func part2(text string) int {
	scores := winningScores(text)
	return scores[len(scores)-1]
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 63552)
	aoc.Check(part2(text), 9020)
}
