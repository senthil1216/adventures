// Distress Signal.
package main

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type packet struct {
	isInt bool
	val   int
	list  []packet
}

func (p *packet) UnmarshalJSON(data []byte) error {
	var n int
	if err := json.Unmarshal(data, &n); err == nil {
		p.isInt = true
		p.val = n
		return nil
	}
	var list []packet
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	p.isInt = false
	p.list = list
	return nil
}

func parsePacket(line string) *packet {
	var p packet
	if err := json.Unmarshal([]byte(line), &p); err != nil {
		panic(err)
	}
	return &p
}

func compare(left, right packet) int {
	if left.isInt && right.isInt {
		return cmp.Compare(left.val, right.val)
	}
	if left.isInt {
		left = packet{list: []packet{left}}
	}
	if right.isInt {
		right = packet{list: []packet{right}}
	}
	limit := min(len(left.list), len(right.list))
	for i := range limit {
		if order := compare(left.list[i], right.list[i]); order != 0 {
			return order
		}
	}
	return cmp.Compare(len(left.list), len(right.list))
}

func part1(text string) int {
	total := 0
	for i, pair := range strings.Split(strings.TrimSpace(text), "\n\n") {
		lines := strings.Split(pair, "\n")
		left := parsePacket(lines[0])
		right := parsePacket(lines[1])
		if compare(*left, *right) < 0 {
			total += i + 1
		}
	}
	return total
}

func part2(text string) int {
	var packets []*packet
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			packets = append(packets, parsePacket(line))
		}
	}
	first := parsePacket("[[2]]")
	second := parsePacket("[[6]]")
	packets = append(packets, first, second)
	slices.SortFunc(packets, func(a, b *packet) int {
		return compare(*a, *b)
	})

	key := 1
	for i, p := range packets {
		if p == first || p == second {
			key *= i + 1
		}
	}
	return key
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 5185)
	aoc.Check(part2(text), 23751)
}
