// Rucksack Reorganization.
package main

import (
	"fmt"
	"math/bits"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

func itemPriority(item byte) int {
	switch {
	case 'a' <= item && item <= 'z':
		return int(item-'a') + 1
	case 'A' <= item && item <= 'Z':
		return int(item-'A') + 27
	default:
		panic(fmt.Sprintf("invalid item: %q", item))
	}
}

func itemMask(rucksack string) uint64 {
	var mask uint64
	for i := range len(rucksack) {
		mask |= 1 << uint(itemPriority(rucksack[i]))
	}
	return mask
}

func commonPriority(rucksacks ...string) int {
	common := itemMask(rucksacks[0])
	for _, rucksack := range rucksacks[1:] {
		common &= itemMask(rucksack)
	}
	if bits.OnesCount64(common) != 1 {
		panic(fmt.Sprintf("expected exactly 1 common item, found %d", bits.OnesCount64(common)))
	}
	return bits.TrailingZeros64(common)
}

func part1(text string) int {
	total := 0
	for _, rucksack := range strings.Split(strings.TrimSpace(text), "\n") {
		middle := len(rucksack) / 2
		total += commonPriority(rucksack[:middle], rucksack[middle:])
	}
	return total
}

func part2(text string) int {
	rucksacks := strings.Split(strings.TrimSpace(text), "\n")
	total := 0
	for i := 0; i < len(rucksacks); i += 3 {
		total += commonPriority(rucksacks[i], rucksacks[i+1], rucksacks[i+2])
	}
	return total
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 7553)
	aoc.Check(part2(text), 2758)
}
