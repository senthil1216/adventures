// Gift Shop.
package main

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type idRange struct {
	start int64
	end   int64
}

func parseRanges(text string) []idRange {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil
	}
	parts := strings.Split(trimmed, ",")
	ranges := make([]idRange, 0, len(parts))
	for _, part := range parts {
		left, right, ok := strings.Cut(strings.TrimSpace(part), "-")
		if !ok {
			panic(fmt.Sprintf("invalid range %q", part))
		}
		start, err := strconv.ParseInt(strings.TrimSpace(left), 10, 64)
		if err != nil {
			panic(err)
		}
		end, err := strconv.ParseInt(strings.TrimSpace(right), 10, 64)
		if err != nil {
			panic(err)
		}
		ranges = append(ranges, idRange{start: start, end: end})
	}
	return ranges
}

func isRepeatedTwice(b []byte) bool {
	if len(b)%2 != 0 {
		return false
	}
	half := len(b) / 2
	return bytes.Equal(b[:half], b[half:])
}

func isRepeatedPattern(b []byte) bool {
	length := len(b)
	for n := 1; n <= length/2; n++ {
		if length%n != 0 {
			continue
		}
		repeated := true
		for i := n; i < length; i++ {
			if b[i] != b[i-n] {
				repeated = false
				break
			}
		}
		if repeated {
			return true
		}
	}
	return false
}

func part1(text string) int64 {
	var total int64
	var buf [20]byte
	for _, r := range parseRanges(text) {
		for num := r.start; num <= r.end; num++ {
			b := strconv.AppendInt(buf[:0], num, 10)
			if isRepeatedTwice(b) {
				total += num
			}
		}
	}
	return total
}

func part2(text string) int64 {
	var total int64
	invalids := make(map[int64]struct{})
	var buf [20]byte
	for _, r := range parseRanges(text) {
		for num := r.start; num <= r.end; num++ {
			b := strconv.AppendInt(buf[:0], num, 10)
			if isRepeatedPattern(b) {
				if _, seen := invalids[num]; !seen {
					invalids[num] = struct{}{}
					total += num
				}
			}
		}
	}
	return total
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), int64(13108371860))
	aoc.Check(part2(text), int64(22471660255))
}
