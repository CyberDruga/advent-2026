package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func mod(a, b int) int { return ((a % b) + b) % b }

func CheckString(str string) (pattern []string) {

	var chars = strings.Split(str, "")

	var length = 1

	pattern = chars[:length]

	var c_cursor, p_cursor int

	var foundFirstChar = false

	for {

		if c_cursor >= len(chars) {
			break
		}

		p_cursor = mod(p_cursor, len(pattern))

		var char = chars[c_cursor]
		var p_char = pattern[p_cursor]

		switch {

		case !foundFirstChar && char != "?":
			foundFirstChar = true
			chars = chars[c_cursor:]
			c_cursor = 0
			continue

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
			c_cursor = len(pattern)

		}
	}

	return
}

func main() {

	var file, err = os.Open("input.txt")

	if err != nil {
		panic("Couldn't open input.txt")
	}

	defer file.Close()

	var scanner = bufio.NewScanner(file)

	var sum int

	for scanner.Scan() {
		var line = scanner.Text()
		var steps = CheckString(line)
		fmt.Printf("Pattern %-10s, steps %-10s - %d\n", line, strings.Join(steps, ""), len(steps))
		sum += len(steps)
	}

	fmt.Printf("Total steps: \n%v\n", sum)
}
