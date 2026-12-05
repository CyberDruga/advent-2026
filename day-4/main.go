package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

var (
	debug = flag.Bool("debug", false, "Enable debug logs")
)

func getUniqueList(list []string) (result []string) {
	// I hate golang. Just have a Set
	// tho they seem to be adding int recently
	var seen = make(map[string]bool)

	for _, item := range list {
		if _, found := seen[item]; !found && item != "?" {
			result = append(result, item)
			seen[item] = true
		}
	}

	return
}

func RotateList(list []string, amount int) []string {

	var r = len(list) - amount%len(list)
	list = append(list[r:], list[:r]...)

	return list

}

func mod(a, b int) int { return ((a % b) + b) % b }

func CheckString(str string) (pattern []string) {

	var chars = strings.Split(str, "")

	var letters = getUniqueList(chars)

	if len(letters) == 0 {
		letters = append(letters, "r")
	}

	pattern = letters

	var p_cursor, c_cursor int

	var foundValidChar = false

	for {

		if c_cursor >= len(chars) {
			break
		}

		p_cursor = mod(p_cursor, len(pattern))

		var char = chars[c_cursor]
		var p_char = pattern[p_cursor]

		switch char {

		case p_char:
			if !foundValidChar {
				foundValidChar = true
			}
			c_cursor += 1
			p_cursor += 1

		case "?":
			if foundValidChar {
				p_cursor += 1
			}
			c_cursor += 1

		default:
			if foundValidChar {
				pattern = append(pattern, char)
			}
			p_cursor = 0
			c_cursor += 1
		}

	}

	if len(pattern) > len(chars) {
		pattern = pattern[:len(chars)]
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

		sum += len(steps)

		fmt.Printf("pattern: %-10v, steps: %-10v - %d\n", line, strings.Join(steps, ""), len(steps))
	}

	fmt.Printf("Total of steps: \n%d\n", sum)

}
