package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrOutOfRange reports integers outside the classical 1..3999 range.
var ErrOutOfRange = errors.New("value out of range: 1..3999")

type numeral struct {
	value int
	text  string
}

var numerals = []numeral{
	{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"},
	{100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"},
	{10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"},
}

// ToRoman converts an integer in 1..3999 to its Roman numeral form.
func ToRoman(n int) (string, error) {
	if n < 1 || n > 3999 {
		return "", fmt.Errorf("to roman: %w", ErrOutOfRange)
	}
	var b strings.Builder
	for _, cur := range numerals {
		for n >= cur.value {
			b.WriteString(cur.text)
			n -= cur.value
		}
	}
	return b.String(), nil
}

// FromRoman parses a Roman numeral and rejects non-canonical spellings.
func FromRoman(raw string) (int, error) {
	s := strings.ToUpper(strings.TrimSpace(raw))
	if s == "" {
		return 0, errors.New("from roman: empty input")
	}
	values := map[byte]int{'I': 1, 'V': 5, 'X': 10, 'L': 50, 'C': 100, 'D': 500, 'M': 1000}
	total, prev := 0, 0
	for i := len(s) - 1; i >= 0; i-- {
		v, ok := values[s[i]]
		if !ok {
			return 0, fmt.Errorf("from roman: invalid symbol %q", s[i])
		}
		if v < prev {
			total -= v
		} else {
			total += v
			prev = v
		}
	}
	if total < 1 || total > 3999 {
		return 0, fmt.Errorf("from roman: %w", ErrOutOfRange)
	}
	canonical, err := ToRoman(total)
	if err != nil {
		return 0, err
	}
	if canonical != s {
		return 0, fmt.Errorf("from roman: %q is not canonical, want %q", s, canonical)
	}
	return total, nil
}

// Convert dispatches on the requested target representation.
func Convert(value, to string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(to)) {
	case "roman":
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return "", fmt.Errorf("convert: %q is not an integer", value)
		}
		return ToRoman(n)
	case "int", "integer", "number":
		n, err := FromRoman(value)
		if err != nil {
			return "", err
		}
		return strconv.Itoa(n), nil
	default:
		return "", fmt.Errorf("convert: unknown target %q, want roman or int", to)
	}
}
