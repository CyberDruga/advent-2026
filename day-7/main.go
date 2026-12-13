package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/davecgh/go-spew/spew"
)

func DebugMsg(msg string) {
	if _, ok := os.LookupEnv("DEBUG"); ok {
		fmt.Fprint(os.Stderr, "DEBUG: "+msg)
	}
}

func DebugMsgf(format string, a ...any) {
	if _, ok := os.LookupEnv("DEBUG"); ok {
		fmt.Fprintf(os.Stderr, "DEBUG: "+format, a...)
	}
}

func DebugDump(obj any) {
	if val, ok := os.LookupEnv("DEBUG"); ok && slices.Contains(strings.Split(val, ":"), "dump") {
		spew.Dump(obj)
	}
}

func panicIfErr(err error) {
	if err != nil {
		panic(err)
	}
}

func toInt(str string) int {
	var val, err = strconv.Atoi(str)
	panicIfErr(err)
	return val
}

func ParseInstruction(str string) (string, string) {
	var result = strings.Split(str, " is ")

	if len(result) != 2 {
		panic("Something went wrong. str: " + spew.Sdump(str))

	}

	return result[0], result[1]
}

var global_instructions []Location

type Instructions = map[string][]Location

type Location interface {
	GetKey() string
	GetMentions() []string
}

type isAt struct {
	key      string
	mentions []string
	x, y     int
}

func (i isAt) GetKey() string {
	return i.key
}

func (i isAt) GetMentions() []string {
	return i.mentions
}

type isOffset struct {
	key                string
	mentions           []string
	offset_x, offset_y int
	from               string
}

func (i isOffset) GetKey() string {
	return i.key
}

func (i isOffset) GetMentions() []string {
	return i.mentions
}

type isBetween struct {
	key      string
	mentions []string
	from, to string
}

func (i isBetween) GetKey() string {
	return i.key
}

func (i isBetween) GetMentions() []string {
	return i.mentions
}

func GetInstructions(str string) Instructions {
	var result = make(Instructions)

	for line := range strings.SplitSeq(str, "\n") {
		if line == "" {
			continue
		}

		var key, val = ParseInstruction(line)

		if _, ok := result[key]; !ok {
			result[key] = []Location{}
		}

		var location Location
		switch {

		case strings.HasPrefix(val, "at"):
			var x, y = getCoords(val[3:])

			location = isAt{
				key:      key,
				mentions: []string{key},
				x:        x,
				y:        y,
			}

		case strings.Contains(val, "from"):
			var val, from = get2(strings.Split(val, " from "))

			var offset_x, offset_y = getCoords(val)

			location = isOffset{
				key:      key,
				mentions: []string{key, from},
				from:     from,
				offset_x: offset_x,
				offset_y: offset_y,
			}

		case strings.Contains(val, "between"):
			var from, to = get2(strings.Split(val[8:], " and "))

			location = isBetween{
				key:      key,
				mentions: []string{key, from, to},
				from:     from,
				to:       to,
			}

		default:
			panic("NOPE")

		}

		result[key] = append(result[key], location)
		global_instructions = append(global_instructions, location)
	}

	return result
}

func get2[T any](list []T) (T, T) {
	return list[0], list[1]
}

func getCoords(str string) (int, int) {
	var val = strings.Split(str, ",")

	return toInt(val[0]), toInt(val[1])
}

type coordinates struct{ x, y int }

var cache = make(map[string]coordinates)

func ProcessInstructionReverse(instructionMap Instructions, location string) (x, y int) {
	return 0, 0
}

func ProcessInstruction(instructionMap Instructions, location string, previous ...string) (x, y int) {

	if c, ok := cache[location]; ok {
		return c.x, c.y
	}

	DebugMsgf("looking at %s\n", location)

	var instructions = instructionMap[location]

	if len(instructions) == 0 {
		for _, inst := range global_instructions {
			if inst.GetKey() == location {
				continue
			}

		}
	}

	DebugMsgf("Len of instructions: %d\n", len(instructions))

	for _, instruction := range instructions {

		DebugMsgf("%s is %s\n", location, instruction)

		switch instruction := instruction.(type) {

		case isAt:
			x, y = instruction.x, instruction.y
			DebugMsgf("Found for %s: %d,%d\n", location, x, y)

		case isOffset:

			var offset_x, offset_y, from = instruction.offset_x, instruction.offset_y, instruction.from

			var from_x, from_y = ProcessInstruction(instructionMap, from)

			if from_x == 0 && from_y == 0 {
				continue
			}

			x, y = from_x+offset_x, from_y+offset_y
			DebugMsgf("Found for %s: %d,%d\n", location, x, y)

		case isBetween:
			var from, to = instruction.from, instruction.to

			var from_x, from_y = ProcessInstruction(instructionMap, from)

			var to_x, to_y = ProcessInstruction(instructionMap, to)

			x, y = ((from_x-to_x)/2)+to_x, ((from_y-to_y)/2)+to_y
			DebugMsgf("Found for %s: %d,%d\n", location, x, y)

		}

		if x == 0 && y == 0 {
			continue
		}

	}

	cache[location] = coordinates{x: x, y: y}

	DebugMsgf("%s is at %5d,%5d\n", location, x, y)

	return x, y
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "Call with either part-one or part-two")
		os.Exit(1)
	}

	var data, err = os.ReadFile("input.txt")
	panicIfErr(err)

	var instructions = GetInstructions(string(data))

	switch os.Args[1] {

	case "part-one":
		var x, y = ProcessInstruction(instructions, "SHOVEL")

		fmt.Printf("Shovel is at:\n%d,%d\n", x, y)

	case "part-two":

		var x, y = ProcessInstruction(instructions, "DQ")

		fmt.Printf("location is at:\n%d,%d\n", x, y)

	default:
		fmt.Fprintf(os.Stderr, "Invalid argument, use either part-one or part-two")

	}
}
