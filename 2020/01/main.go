// Report Repair.
package main

import (
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

func parseExpenses(text string) []int {
	fields := strings.Fields(text)
	expenses := make([]int, len(fields))
	for i, field := range fields {
		v, err := strconv.Atoi(field)
		if err != nil {
			panic(err)
		}
		expenses[i] = v
	}
	return expenses
}

func findExpenseProduct(expenses []int, count, target int) (int, bool) {
	if count == 0 {
		return 1, target == 0
	}
	for i := 0; i <= len(expenses)-count; i++ {
		if prod, ok := findExpenseProduct(expenses[i+1:], count-1, target-expenses[i]); ok {
			return expenses[i] * prod, true
		}
	}
	return 0, false
}

func expenseProduct(text string, count int) int {
	prod, ok := findExpenseProduct(parseExpenses(text), count, 2020)
	if !ok {
		panic("no matching expenses")
	}
	return prod
}

func part1(text string) int {
	return expenseProduct(text, 2)
}

func part2(text string) int {
	return expenseProduct(text, 3)
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 365619)
	aoc.Check(part2(text), 236873508)
}
