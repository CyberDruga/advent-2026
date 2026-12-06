package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func mod(a, b int) int { return ((a % b) + b) % b }

func CheckString(str string) []string {

	var chars = strings.Split(str, "")

	var length = 1

	var pattern = chars[:length]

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
			pattern = chars[:length]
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

	if len(os.Args) < 1 {
		log.Println("Inform either part-one or part-two")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "part-one":

		var sum int

		for line := range strings.SplitSeq(string(data), "\n") {
			var steps = CheckString(line)
			fmt.Printf("Pattern %-10s, steps %-10s - %d\n", line, strings.Join(steps, ""), len(steps))
			sum += len(steps)
		}

		fmt.Printf("Total steps: \n%v\n", sum)

	case "part-two":
	default:
		log.Println("Invalid argument.Only available part-one or part-two")

	}
}
