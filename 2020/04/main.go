// Passport Processing.
package main

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/senthil1216/adventures/internal/aoc"
)

var (
	yearRanges = map[string][2]int{
		"byr": {1920, 2002},
		"iyr": {2010, 2020},
		"eyr": {2020, 2030},
	}
	requiredFields = []string{"byr", "iyr", "eyr", "hgt", "hcl", "ecl", "pid"}
	heightRanges   = map[string][2]int{
		"cm": {150, 193},
		"in": {59, 76},
	}
	eyeColors = map[string]bool{
		"amb": true, "blu": true, "brn": true, "gry": true,
		"grn": true, "hzl": true, "oth": true,
	}

	yearRe       = regexp.MustCompile(`^[0-9]{4}$`)
	heightRe     = regexp.MustCompile(`^([0-9]+)(cm|in)$`)
	hairColorRe  = regexp.MustCompile(`^#[0-9a-f]{6}$`)
	passportIDRe = regexp.MustCompile(`^[0-9]{9}$`)
)

func parsePassports(text string) []map[string]string {
	var passports []map[string]string
	var current map[string]string

	for line := range strings.SplitSeq(text, "\n") {
		if strings.TrimSpace(line) == "" {
			if current != nil {
				passports = append(passports, current)
				current = nil
			}
			continue
		}
		if current == nil {
			current = make(map[string]string)
		}
		for field := range strings.FieldsSeq(line) {
			key, val, ok := strings.Cut(field, ":")
			if ok {
				current[key] = val
			}
		}
	}
	if current != nil {
		passports = append(passports, current)
	}
	return passports
}

func hasRequiredFields(passport map[string]string) bool {
	for _, field := range requiredFields {
		if _, ok := passport[field]; !ok {
			return false
		}
	}
	return true
}

func validPassport(passport map[string]string) bool {
	if !hasRequiredFields(passport) {
		return false
	}
	for field, bounds := range yearRanges {
		value := passport[field]
		if !yearRe.MatchString(value) {
			return false
		}
		year, err := strconv.Atoi(value)
		if err != nil || year < bounds[0] || year > bounds[1] {
			return false
		}
	}
	match := heightRe.FindStringSubmatch(passport["hgt"])
	if match == nil {
		return false
	}
	amount, err := strconv.Atoi(match[1])
	if err != nil {
		return false
	}
	bounds := heightRanges[match[2]]
	return amount >= bounds[0] && amount <= bounds[1] &&
		hairColorRe.MatchString(passport["hcl"]) &&
		eyeColors[passport["ecl"]] &&
		passportIDRe.MatchString(passport["pid"])
}

func part1(text string) int {
	valid := 0
	for _, passport := range parsePassports(text) {
		if hasRequiredFields(passport) {
			valid++
		}
	}
	return valid
}

func part2(text string) int {
	valid := 0
	for _, passport := range parsePassports(text) {
		if validPassport(passport) {
			valid++
		}
	}
	return valid
}

func main() {
	text := aoc.ReadInput()
	aoc.Check(part1(text), 226)
	aoc.Check(part2(text), 160)
}
