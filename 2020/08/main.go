// Handheld Halting.
package main

import (
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

type instruction struct {
	op    string
	value int
}

func parseInstructions(text string) []instruction {
	var program []instruction
	for line := range strings.SplitSeq(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		value, err := strconv.Atoi(fields[1])
		if err != nil {
			panic(err)
		}
		program = append(program, instruction{op: fields[0], value: value})
	}
	return program
}

func execute(program []instruction) (bool, int) {
	seen := make([]bool, len(program))
	address, accumulator := 0, 0
	for address >= 0 && address < len(program) && !seen[address] {
		seen[address] = true
		inst := program[address]
		switch inst.op {
		case "acc":
			accumulator += inst.value
			address++
		case "jmp":
			address += inst.value
		default:
			address++
		}
	}
	return address == len(program), accumulator
}

func part1(text string) int {
	_, accumulator := execute(parseInstructions(text))
	return accumulator
}

func part2(text string) int {
	program := parseInstructions(text)
	for i := range program {
		orig := program[i].op
		switch orig {
		case "jmp":
			program[i].op = "nop"
		case "nop":
			program[i].op = "jmp"
		default:
			continue
		}
		terminated, accumulator := execute(program)
		program[i].op = orig
		if terminated {
			return accumulator
		}
	}
	panic("no single instruction change terminates the program")
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 1600)
	aoc.Check(part2(text), 1543)
}
