package main

import (
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	flag "github.com/spf13/pflag"
)

type button func(string) string

var debug = flag.Bool("debug", false, "enable debug messages")

func init() {
	flag.Parse()
}

func panicIfError(err any, msg string) {
	if err != nil {
		panic(msg)
	}
}

func DebugMsg(msg string) {
	if _, ok := os.LookupEnv("DEBUG"); ok || *debug {
		fmt.Fprintf(os.Stderr, "DEBUG: %s", msg)
	}
}

func toInt(str string) int {
	var value, err = strconv.ParseFloat(str, 32)
	panicIfError(err, "Couldn't parse int")
	return int(value)
}

func RegexMatch(pattern string, str string) (result []string, ok bool) {
	var matches = regexp.MustCompile(pattern).FindSubmatch([]byte(str))

	if len(matches) < 2 {
		return []string{}, false
	}

	for _, item := range matches[1:] {
		result = append(result, string(item))
		ok = true
	}

	return
}

func FindSingleDigit(input string) string {
	var result = regexp.MustCompile(`\[\d+\]`).Find([]byte(input))

	return string(result)
}

func GetButtons(str string) map[string]button {

	var buttons = make(map[string]button)

	var patterns = strings.Split(strings.ReplaceAll(str, "\n", ""), " ")

	for _, pattern := range patterns {
		buttons[pattern] = ParsePattern(pattern)
	}

	return buttons
}

func ParsePattern(pattern string) button {

	if pattern == "[]" {
		return func(s string) string {
			return s
		}
	}

	// NOTE: [9]
	if matches, ok := RegexMatch(`\[(\d+)\]`, pattern); ok {
		return func(num string) string {
			if num == "0" {
				return matches[0]
			}
			return fmt.Sprintf("%s%s", num, matches[0])
		}
	}

	// NOTE: [*9] or [/9]
	if matches, ok := RegexMatch(`\[([*/])(\d+)\]`, pattern); ok {
		switch matches[0] {
		case "*":
			return func(s string) string {
				display, err := strconv.Atoi(s)
				panicIfError(err, "Couldn't convert display to int")
				num, err := strconv.Atoi(matches[1])
				panicIfError(err, "Couldn't convert number to int")

				var result = display * num

				return fmt.Sprintf("%d", result)
			}
		case "/":

			return func(s string) string {
				display, num := toInt(s), toInt(matches[1])

				if display == 0 {
					return "0"
				}

				var result = int(display / num)

				return fmt.Sprintf("%d", result)
			}
		}

	}

	// NOTE: [1->9]
	if matches, ok := RegexMatch(`\[(\d+)->(\d+)\]`, pattern); ok {

		return func(s string) string {
			return strings.ReplaceAll(s, matches[0], matches[1])
		}

	}

	// NOTE: [bksp] [oct]
	if matches, ok := RegexMatch(`\[(\w+)\]`, pattern); ok {

		return func(s string) string {
			switch matches[0] {
			case "bksp":

				var chars = strings.Split(s, "")

				switch len(chars) {
				case 1:
					return "0"
				default:
					return strings.Join(chars[:len(chars)-1], "")
				}
			case "oct":

				display, err := strconv.Atoi(s)
				panicIfError(err, "Couldn't convert display to int")

				return strconv.FormatInt(int64(display), 8)

			default:
				panic(fmt.Sprintf("No matching behavior for [%s]", matches[0]))
			}
		}

	}

	panic("Invalid pattern: " + pattern)

}

func PressButtons(display string, limit int, buttons ...button) string {
	if len(buttons) == 0 {
		panic("Button list should have never been zero")
	}

	var result = buttons[0](display)

	if limit == 0 || len(result) <= 4 {
		display = result
	}

	if len(buttons) == 1 {
		return display
	}

	return PressButtons(display, limit, buttons[1:]...)
}

func main() {
	var data, err = os.ReadFile("input.txt")

	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, "Inform either part-one or part-two")
		os.Exit(1)
	}

	if err != nil {
		panic("Could not read file")
	}

	switch os.Args[1] {
	case "part-one":

		var input = string(data)

		var buttons = GetButtons(input)

		var buttonLabels = slices.Collect(maps.Keys(buttons))

		var p1 = FindSingleDigit(input)

		var btn1 = buttons[p1]

		var sum = toInt(btn1("0"))

		var seen = make(map[string]bool)
		seen[fmt.Sprintf("%d", sum)] = true

		var count = 0

		for {

			var counters = strings.Split(strconv.FormatInt(int64(count), len(buttons)), "")

			if len(counters) > 3 {
				break
			}

			var buttonSequence []button

			for _, counter := range counters {
				var label = buttonLabels[toInt(counter)]
				buttonSequence = append(buttonSequence, buttons[label])
			}

			DebugMsg(fmt.Sprintf("sequence: %v\n", buttonSequence))

			var result = PressButtons("0", 0, buttonSequence...)
			if _, ok := seen[result]; !ok {
				sum += toInt(result)
				seen[result] = true
			}
			count += 1

		}

		fmt.Printf("Total: \n%d\n", sum)

	case "part-two":

		var input = string(data)

		var buttons = GetButtons(input)

		var buttonLabels = slices.Collect(maps.Keys(buttons))

		var p1 = FindSingleDigit(input)

		var btn1 = buttons[p1]

		var sum = toInt(btn1("0"))

		var seen = make(map[string]bool)
		seen[fmt.Sprintf("%d", sum)] = true

		var count, lastFound int

		for {

			var counters = strings.Split(strconv.FormatInt(int64(count), len(buttons)), "")

			var buttonSequence []button

			for _, counter := range counters {
				var label = buttonLabels[toInt(counter)]
				buttonSequence = append(buttonSequence, buttons[label])
			}

			var result = PressButtons("0", 4, buttonSequence...)

			DebugMsg(fmt.Sprintf(
				"sum: %v, pattern len: %d, last found: %d, seen len: %d, counters %s\r",
				sum,
				len(buttonSequence),
				lastFound,
				len(seen),
				strings.Join(counters, ""),
			))
			if _, ok := seen[result]; !ok {
				lastFound = len(buttonSequence)
				sum += toInt(result)
				seen[result] = true
			}
			count += 1

			if len(buttonSequence)-lastFound == 2 {
				break
			}

		}

		// INFO: target for test is 35332647
		fmt.Printf("Total: \n%d\n", sum)

	default:
		fmt.Fprint(os.Stderr, "Inform either part-one or part-two")
		os.Exit(1)
	}

}
