// Handy Haversacks.
package main

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

const targetBag = "shiny gold"

var bagContentRe = regexp.MustCompile(`(\d+) ([a-z ]+) bags?`)

type bagSpec struct {
	count int
	color string
}

func parseBagRules(text string) map[string][]bagSpec {
	rules := make(map[string][]bagSpec)
	for line := range strings.SplitSeq(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		outer, contents, ok := strings.Cut(line, " bags contain ")
		if !ok {
			continue
		}
		matches := bagContentRe.FindAllStringSubmatch(contents, -1)
		specs := make([]bagSpec, len(matches))
		for i, match := range matches {
			count, err := strconv.Atoi(match[1])
			if err != nil {
				panic(err)
			}
			specs[i] = bagSpec{count: count, color: match[2]}
		}
		rules[outer] = specs
	}
	return rules
}

func part1(text string) int {
	containers := make(map[string][]string)
	for outer, contents := range parseBagRules(text) {
		for _, spec := range contents {
			containers[spec.color] = append(containers[spec.color], outer)
		}
	}

	seen := map[string]bool{targetBag: true}
	pending := []string{targetBag}
	for len(pending) > 0 {
		curr := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		for _, outer := range containers[curr] {
			if !seen[outer] {
				seen[outer] = true
				pending = append(pending, outer)
			}
		}
	}
	return len(seen) - 1
}

func part2(text string) int {
	rules := parseBagRules(text)
	memo := make(map[string]int)

	var countInside func(color string) int
	countInside = func(color string) int {
		if total, ok := memo[color]; ok {
			return total
		}
		total := 0
		for _, spec := range rules[color] {
			total += spec.count * (1 + countInside(spec.color))
		}
		memo[color] = total
		return total
	}

	return countInside(targetBag)
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 233)
	aoc.Check(part2(text), 421550)
}
