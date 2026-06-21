package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

const usage = `roman - convert between integers and Roman numerals

usage:
  roman <value> --to roman
  roman <value> --to int
  roman --serve :8080

examples:
  roman 1987 --to roman
  roman MCMLXXXVII --to int
`

func parseArgs(args []string) (value, to, addr string, help bool, err error) {
	to = "roman"
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-h", "--help":
			help = true
		case "--to":
			if i+1 >= len(args) {
				return "", "", "", false, fmt.Errorf("--to needs a value")
			}
			i++
			to = args[i]
		case "--serve":
			if i+1 >= len(args) {
				return "", "", "", false, fmt.Errorf("--serve needs an address")
			}
			i++
			addr = args[i]
		default:
			if strings.HasPrefix(args[i], "-") {
				return "", "", "", false, fmt.Errorf("unknown flag %q", args[i])
			}
			if value != "" {
				return "", "", "", false, fmt.Errorf("unexpected argument %q", args[i])
			}
			value = args[i]
		}
	}
	return value, to, addr, help, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	value, to, addr, help, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}
	if help {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if addr != "" {
		if err := serve(addr, stdout); err != nil {
			fmt.Fprintln(stderr, "server:", err)
			return 1
		}
		return 0
	}
	if value == "" {
		fmt.Fprintln(stderr, "error: missing value")
		fmt.Fprint(stderr, usage)
		return 2
	}
	out, err := Convert(value, to)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	fmt.Fprintln(stdout, out)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
