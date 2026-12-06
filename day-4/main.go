package main

import (
	"fmt"
	flag "github.com/spf13/pflag"
	"os"
	"strings"
)

var (
	verbose = flag.Bool("verbose", false, "prints verbose mode")
)

func Verbose(msg string) {
	if *verbose {
		fmt.Fprintln(os.Stderr, msg)
	}
}

func init() {
	flag.Parse()
}

func mod(a, b int) int { return ((a % b) + b) % b }

func CheckString(str string) []string {

	var chars = strings.Split(str, "")

	var length = 1

	var pattern = make([]string, len(chars[:length]))
	copy(pattern, chars[:length])

	var c_cursor, p_cursor int

	for {

		if c_cursor >= len(chars) {
			break
		}

		p_cursor = mod(p_cursor, len(pattern))

		var char = chars[c_cursor]
		var p_char = pattern[p_cursor]

		switch {

		case char == p_char, char == "?":
			c_cursor += 1
			p_cursor += 1

		case char != "?" && p_char == "?":
			pattern[p_cursor] = char
			c_cursor += 1
			p_cursor += 1

		case char != "?" && p_char != "?" && char != p_char:
			length += 1
			pattern = make([]string, len(chars[:length]))
			copy(pattern, chars[:length])
			p_cursor = 0
			c_cursor = 0

		}
	}

	return pattern
}

func main() {

	var data, err = os.ReadFile("input.txt")

	if err != nil {
		panic("Couldn't open input.txt")
	}

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Inform either part-one or part-two")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "part-one":

		var sum int

		for line := range strings.SplitSeq(string(data), "\n") {

			if line == "" {
				continue
			}

			var steps = CheckString(line)
			Verbose(fmt.Sprintf("Pattern %-10s, steps %-10s - %d\n", line, strings.Join(steps, ""), len(steps)))
			sum += len(steps)
		}

		fmt.Printf("Total steps: \n%v\n", sum)

	case "part-two":

		var longString = strings.Join(strings.Split(string(data), "\n"), "")

		var steps = CheckString(longString)

		Verbose(fmt.Sprintf("Steps: %v", strings.Join(steps, "")))

		fmt.Printf("Total steps: \n%v\n", len(steps))

	default:
		fmt.Fprintln(os.Stderr, "Invalid argument.Only available part-one or part-two")

	}
}
