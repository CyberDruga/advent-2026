package main

import (
	"fmt"
	"iter"
	"os"
	"slices"
	"strings"

	"github.com/davecgh/go-spew/spew"
)

func DebugMsg(msg string) {
	if _, ok := os.LookupEnv("DEBUG"); ok {
		fmt.Fprintf(os.Stderr, "DEBUG: %s", msg)
	}
}

func DebugMsgf(format string, a ...any) {
	if _, ok := os.LookupEnv("DEBUG"); ok {
		fmt.Fprintf(os.Stderr, format, a...)
	}
}

func DebugDump(obj any) {
	if _, ok := os.LookupEnv("DEBUG"); ok {
		spew.Dump(obj)
	}
}

func panicIfErr(err any) {
	if err != nil {
		panic(err)
	}
}

type lightMap = map[string][]string

func addLight(m lightMap, key string, lights ...string) {

	if _, ok := m[key]; !ok {
		m[key] = []string{}
	}

	m[key] = append(m[key], lights...)
}

func GetLights(i iter.Seq[string]) lightMap {

	var lightMap = make(lightMap)

	for line := range i {
		if line == "" {
			continue
		}

		var tmp = strings.Split(line, "-")
		var lightIdx = tmp[0]
		var connectedLights = strings.Split(tmp[1], ",")

		addLight(lightMap, lightIdx, connectedLights...)

		for _, l := range connectedLights {
			addLight(lightMap, l, lightIdx)
		}

	}

	return lightMap

}

func FindIdxAnyCorner(lightMap lightMap) string {

	var cornerIdx string

	for idx, lights := range lightMap {
		if len(lights) == 2 {
			cornerIdx = idx
			break
		}
	}

	return cornerIdx
}

func FindNextCorner(lightMap lightMap, idx string, path ...string) []string {

	if len(lightMap) == 0 {
		panic("lightMap should never be zero")
	}

	path = append(path, idx)

	for _, light := range lightMap[idx] {

		switch {

		case len(lightMap[light]) == 4, idx == light, slices.Contains(path, light):
			continue

		case len(lightMap[light]) == 2:
			return append(path, light)

		default:
			return FindNextCorner(lightMap, light, path...)

		}
	}

	return nil
}

func HasAnyKnown(lightMap lightMap, idx string, previous string, known []string) bool {

	for _, light := range lightMap[idx] {
		if light != previous && slices.Contains(known, light) {
			return true
		}
	}

	return false
}

func FindMiddle(lightMap lightMap, idx string, steps int, known ...string) string {

	known = append(known, idx)

	var atStart = len(lightMap[idx]) == 3

	DebugMsg(fmt.Sprintf("At %s, step %d.", idx, steps))

	if len(lightMap[idx]) == 2 {
		panic("At corner")
	}

	var candidate string

	for _, light := range lightMap[idx] {

		DebugMsgf(" testing %s", light)

		if slices.Contains(known, light) {
			DebugMsgf(", is known. ignoring!")
			continue
		}

		if light == idx {
			continue
		}

		if !atStart && HasAnyKnown(lightMap, light, idx, known) {
			DebugMsgf(", has known. ignoring!")
			known = append(known, light)
			continue
		}

		if steps == 1 {

			DebugMsgf(", got to end!\n")
			return light
		}

		DebugMsgf(", is good!")
		candidate = light

	}

	if candidate == "" {
		panic("Should never be empty")
	}

	DebugMsgf(" going to %v\n", candidate)
	return FindMiddle(lightMap, candidate, steps-1, known...)
}

func main() {

	var data, err = os.ReadFile("input.txt")
	panicIfErr(err)

	var lightMap = GetLights(strings.SplitSeq(string(data), "\n"))

	var cornerIdx = FindIdxAnyCorner(lightMap)

	var corner = FindNextCorner(lightMap, cornerIdx)

	var steps = ((len(corner) - 1) / 2)
	var result = FindMiddle(lightMap, corner[steps], steps, corner...)

	fmt.Printf("Middle: \n%s\n", result)

}
