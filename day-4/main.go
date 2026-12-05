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

func GetValidLetters(list []string) (result []string) {

	for _, item := range list {
		if item != "?" {
			result = append(result, item)
		}
	}

	return
}

func GetUniqueLetters(list []string) (result []string) {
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

	if len(list) <= 1 {
		return list
	}

	var r = len(list) - amount%len(list)
	list = append(list[r:], list[:r]...)

	return list

}

func mod(a, b int) int { return ((a % b) + b) % b }

func checkAnswer(chars []string, pattern []string) bool {

	if len(pattern) < 1 {
		return false
	}

	var c_cursor, p_cursor int

	for {

		if c_cursor >= len(chars) {
			break
		}

		p_cursor = mod(p_cursor, len(pattern))

		var char = chars[c_cursor]
		var p_char = pattern[p_cursor]

		switch char {
		case p_char, "?":
			p_cursor += 1
			c_cursor += 1
		default:
			return false
		}
	}

	return true
}

func CheckString(str string) (pattern []string) {

	var chars = strings.Split(str, "")

	var letters = GetValidLetters(chars)

	if len(letters) == 0 {
		letters = append(letters, "r")
		pattern = append(pattern, "r")
	}

	var l_cursor, c_cursor, rotateAmt int

	var foundValidChar = false

	for {

		if c_cursor >= len(chars) {
			break
		}

		l_cursor = mod(l_cursor, len(letters))

		var char = chars[c_cursor]
		var l_char = letters[l_cursor]

		switch char {

		case l_char:
			if !foundValidChar {
				foundValidChar = true
				rotateAmt = c_cursor
			}
			pattern = append(pattern, char)
			c_cursor += 1
			l_cursor += 1

		case "?":
			if foundValidChar {
				pattern = append(pattern, l_char)
				l_cursor += 1
			}
			c_cursor += 1

		default:
			if foundValidChar {
				pattern = append(pattern, char)
			}
			l_cursor = 0
			c_cursor += 1
		}

		if checkAnswer(chars, RotateList(pattern, rotateAmt)) {
			return RotateList(pattern, rotateAmt)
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

		sum += len(steps)

		fmt.Printf("pattern: %-10v, steps: %-10v - %d\n", line, strings.Join(steps, ""), len(steps))
	}

	fmt.Printf("Total of steps: \n%d\n", sum)

}
