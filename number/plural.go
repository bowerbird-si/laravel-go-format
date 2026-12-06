package number

import (
	"strconv"
	"strings"
)

func pluralCategory(rules string, n uint64) string {
	for rule := range strings.SplitSeq(rules, ";") {
		category, tests, ok := strings.Cut(rule, ":")
		if !ok {
			continue
		}
		for alternative := range strings.SplitSeq(tests, " or ") {
			match := true
			for test := range strings.SplitSeq(alternative, " and ") {
				if !pluralRelation(test, n) {
					match = false
					break
				}
			}
			if match {
				return category
			}
		}
	}
	return "other"
}

func pluralRelation(test string, n uint64) bool {
	operand, ranges, ok := strings.Cut(test, " != ")
	negated := ok
	if !ok {
		operand, ranges, ok = strings.Cut(test, " = ")
		if !ok {
			return false
		}
	}
	operand, modulus, _ := strings.Cut(operand, " % ")
	var v uint64
	switch operand {
	case "n", "i":
		v = n
	case "v", "w", "f", "t", "c", "e":
	default:
		return false
	}
	if modulus, err := strconv.ParseUint(modulus, 10, 64); err == nil && modulus != 0 {
		v %= modulus
	}
	for interval := range strings.SplitSeq(ranges, ",") {
		first, last, ok := strings.Cut(interval, "..")
		if !ok {
			last = first
		}
		from, e1 := strconv.ParseUint(first, 10, 64)
		to, e2 := strconv.ParseUint(last, 10, 64)
		if e1 == nil && e2 == nil && v >= from && v <= to {
			return !negated
		}
	}
	return negated
}

func pluralChoice(choices, category string) (string, bool) {
	for choices != "" {
		key, rest, ok := strings.Cut(choices, "{")
		if !ok {
			break
		}
		text, remaining, ok := strings.Cut(rest, "}")
		if !ok {
			break
		}
		if strings.TrimSpace(key) == category {
			return text, true
		}
		choices = remaining
	}
	return "", false
}
