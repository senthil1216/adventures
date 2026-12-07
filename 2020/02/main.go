// Password Philosophy.
package main

import (
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type policy struct {
	first    int
	second   int
	letter   byte
	password string
}

func parsePolicies(text string) []policy {
	var policies []policy
	for line := range strings.SplitSeq(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Fields(line)
		lowStr, highStr, _ := strings.Cut(fields[0], "-")
		first, err := strconv.Atoi(lowStr)
		if err != nil {
			panic(err)
		}
		second, err := strconv.Atoi(highStr)
		if err != nil {
			panic(err)
		}
		letter := strings.TrimSuffix(fields[1], ":")
		policies = append(policies, policy{
			first:    first,
			second:   second,
			letter:   letter[0],
			password: fields[2],
		})
	}
	return policies
}

func part1(text string) int {
	valid := 0
	for _, p := range parsePolicies(text) {
		count := strings.Count(p.password, string(p.letter))
		if p.first <= count && count <= p.second {
			valid++
		}
	}
	return valid
}

func part2(text string) int {
	valid := 0
	for _, p := range parsePolicies(text) {
		firstMatch := p.first >= 1 && p.first <= len(p.password) && p.password[p.first-1] == p.letter
		secondMatch := p.second >= 1 && p.second <= len(p.password) && p.password[p.second-1] == p.letter
		if firstMatch != secondMatch {
			valid++
		}
	}
	return valid
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 638)
	aoc.Check(part2(text), 699)
}
