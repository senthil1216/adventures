// Monkey in the Middle.
package main

import (
	"slices"
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type monkey struct {
	items     []int64
	operator  string
	operand   string
	divisor   int64
	ifTrue    int
	ifFalse   int
	inspected int64
}

func parse(text string) []monkey {
	blocks := strings.Split(strings.TrimSpace(text), "\n\n")
	monkeys := make([]monkey, 0, len(blocks))
	for _, block := range blocks {
		lines := strings.Split(block, "\n")
		_, rawItems, _ := strings.Cut(lines[1], ":")
		rawItems = strings.TrimSpace(rawItems)
		var items []int64
		if rawItems != "" {
			for part := range strings.SplitSeq(rawItems, ",") {
				n, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
				if err != nil {
					panic(err)
				}
				items = append(items, n)
			}
		}

		_, expr, _ := strings.Cut(lines[2], " = ")
		opFields := strings.Fields(expr)
		divisor := parseLastInt64(lines[3])
		ifTrue := int(parseLastInt64(lines[4]))
		ifFalse := int(parseLastInt64(lines[5]))

		monkeys = append(monkeys, monkey{
			items:    items,
			operator: opFields[1],
			operand:  opFields[2],
			divisor:  divisor,
			ifTrue:   ifTrue,
			ifFalse:  ifFalse,
		})
	}
	return monkeys
}

func parseLastInt64(line string) int64 {
	fields := strings.Fields(line)
	n, err := strconv.ParseInt(fields[len(fields)-1], 10, 64)
	if err != nil {
		panic(err)
	}
	return n
}

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func lcm(a, b int64) int64 {
	return a / gcd(a, b) * b
}

func monkeyBusiness(text string, rounds int, relief bool) int64 {
	monkeys := parse(text)
	var modulus int64 = 1
	for i := range monkeys {
		modulus = lcm(modulus, monkeys[i].divisor)
	}

	for range rounds {
		for i := range monkeys {
			m := &monkeys[i]
			for len(m.items) > 0 {
				item := m.items[0]
				m.items = m.items[1:]
				m.inspected++

				var operand int64
				if m.operand == "old" {
					operand = item
				} else {
					var err error
					operand, err = strconv.ParseInt(m.operand, 10, 64)
					if err != nil {
						panic(err)
					}
				}

				if m.operator == "*" {
					item *= operand
				} else {
					item += operand
				}

				// Without relief, reduce modulo a multiple of every test divisor.
				if relief {
					item /= 3
				} else {
					item %= modulus
				}

				target := m.ifFalse
				if item%m.divisor == 0 {
					target = m.ifTrue
				}
				monkeys[target].items = append(monkeys[target].items, item)
			}
		}
	}

	counts := make([]int64, len(monkeys))
	for i, m := range monkeys {
		counts[i] = m.inspected
	}
	slices.Sort(counts)
	return counts[len(counts)-1] * counts[len(counts)-2]
}

func part1(text string) int64 {
	return monkeyBusiness(text, 20, true)
}

func part2(text string) int64 {
	return monkeyBusiness(text, 10_000, false)
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), int64(62491))
	aoc.Check(part2(text), int64(17408399184))
}
