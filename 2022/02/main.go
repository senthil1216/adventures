// Rock Paper Scissors.
package main

import (
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type round struct {
	opponent int
	code     int
}

func parseRounds(text string) []round {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	rounds := make([]round, 0, len(lines))
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		rounds = append(rounds, round{
			opponent: int(fields[0][0] - 'A'),
			code:     int(fields[1][0] - 'X'),
		})
	}
	return rounds
}

func part1(text string) int {
	outcomeScores := [3]int{3, 6, 0}
	score := 0
	for _, r := range parseRounds(text) {
		player := r.code
		outcome := (player - r.opponent + 3) % 3
		score += player + 1 + outcomeScores[outcome]
	}
	return score
}

func part2(text string) int {
	score := 0
	for _, r := range parseRounds(text) {
		outcome := r.code
		player := (r.opponent + outcome + 2) % 3
		score += player + 1 + 3*outcome
	}
	return score
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 13009)
	aoc.Check(part2(text), 10398)
}
