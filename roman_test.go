package main

import (
	"strings"
	"testing"
)

func TestToRoman(t *testing.T) {
	cases := []struct {
		in   int
		want string
	}{
		{1, "I"}, {4, "IV"}, {9, "IX"}, {14, "XIV"},
		{40, "XL"}, {90, "XC"}, {400, "CD"},
		{1987, "MCMLXXXVII"}, {3999, "MMMCMXCIX"},
	}
	for _, c := range cases {
		got, err := ToRoman(c.in)
		if err != nil {
			t.Fatalf("ToRoman(%d): %v", c.in, err)
		}
		if got != c.want {
			t.Errorf("ToRoman(%d) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestToRomanRejectsOutOfRange(t *testing.T) {
	for _, n := range []int{0, -3, 4000} {
		if _, err := ToRoman(n); err == nil {
			t.Errorf("ToRoman(%d) should fail", n)
		}
	}
}

func TestFromRoman(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"MCMLXXXVII", 1987}, {"mmxxiv", 2024}, {"IV", 4}, {"MMMCMXCIX", 3999},
	}
	for _, c := range cases {
		got, err := FromRoman(c.in)
		if err != nil {
			t.Fatalf("FromRoman(%q): %v", c.in, err)
		}
		if got != c.want {
			t.Errorf("FromRoman(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestFromRomanRejectsInvalid(t *testing.T) {
	for _, in := range []string{"", "ABC", "IIII", "VX", "MMMM"} {
		if _, err := FromRoman(in); err == nil {
			t.Errorf("FromRoman(%q) should fail", in)
		}
	}
}

func TestConvert(t *testing.T) {
	cases := []struct {
		value, to, want string
	}{
		{"1987", "roman", "MCMLXXXVII"},
		{"MCMLXXXVII", "int", "1987"},
		{"2024", "roman", "MMXXIV"},
	}
	for _, c := range cases {
		got, err := Convert(c.value, c.to)
		if err != nil {
			t.Fatalf("Convert(%q, %q): %v", c.value, c.to, err)
		}
		if got != c.want {
			t.Errorf("Convert(%q, %q) = %q, want %q", c.value, c.to, got, c.want)
		}
	}
	if _, err := Convert("1987", "binary"); err == nil {
		t.Error("unknown target should fail")
	}
}

func TestParseArgs(t *testing.T) {
	value, to, addr, help, err := parseArgs([]string{"1987", "--to", "roman"})
	if err != nil || help || addr != "" || value != "1987" || to != "roman" {
		t.Fatalf("unexpected parse result: %q %q %q %v %v", value, to, addr, help, err)
	}
	if _, _, _, _, err := parseArgs([]string{"--to"}); err == nil {
		t.Fatal("missing flag value should fail")
	}
}

func TestRunExitCodes(t *testing.T) {
	var out, errOut strings.Builder
	if code := run([]string{"1987", "--to", "roman"}, &out, &errOut); code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, errOut.String())
	}
	if got := strings.TrimSpace(out.String()); got != "MCMLXXXVII" {
		t.Fatalf("stdout %q", got)
	}
	out.Reset()
	errOut.Reset()
	if code := run([]string{"0", "--to", "roman"}, &out, &errOut); code != 1 {
		t.Fatalf("range error exit code %d", code)
	}
}
