package main

import (
	"fmt"
	"iter"
	"math/rand"
	"os"
	"slices"
	"strings"

	"github.com/davecgh/go-spew/spew"
)

func DebugMsg(msg string) {
	if _, ok := os.LookupEnv("DEBUG"); ok {
		fmt.Fprintf(os.Stderr, "DEBUG: %s\n", msg)
	}
}

func DebugMsgf(format string, a ...any) (int, error) {
	if _, ok := os.LookupEnv("DEBUG"); ok {
		return fmt.Fprintf(os.Stderr, "DEBUG: "+format, a...)
	}
	return 0, nil
}

func DebugDump(obj any) {
	if val, ok := os.LookupEnv("DEBUG"); ok && slices.Contains(strings.Split(val, ":"), "dump") {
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

func FindAnyCorner(lightMap lightMap, idx string, path ...string) []string {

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
			return FindAnyCorner(lightMap, light, path...)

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

		DebugMsgf("testing %s\n", light)

		if slices.Contains(known, light) {
			DebugMsgf("is known. ignoring!\n")
			continue
		}

		if light == idx {
			continue
		}

		if !atStart && HasAnyKnown(lightMap, light, idx, known) {
			DebugMsgf("has known. ignoring!\n")
			known = append(known, light)
			continue
		}

		if steps == 1 {

			DebugMsg("got to end!")
			return light
		}

		DebugMsg("is good!")
		candidate = light

	}

	if candidate == "" {
		panic("Should never be empty")
	}

	DebugMsgf("going to %v\n", candidate)
	return FindMiddle(lightMap, candidate, steps-1, known...)
}

func LookAhead(lightMap lightMap, idx string, depth int, path []string) bool {

	path = append(path, idx)

	DebugMsgf("  Looking ahead on %s with %v\n", idx, lightMap[idx])

	for _, light := range lightMap[idx] {
		DebugMsgf("  Testing %s\n", light)

		if light == path[len(path)-2] {
			DebugMsg("  is previous. Ignoring!")
			continue
		}

		if slices.Contains(path, light) {
			DebugMsg("  Found known!")
			return false
		}

		if depth > 1 && !LookAhead(lightMap, light, depth-1, path) {
			return false
		}

	}

	DebugMsg("  Found nothing!")
	return true
}

func WalkStraight(lightMap lightMap, idx string, path ...string) (string, []string) {

	path = append(path, idx)

	DebugDump(path)

	// NOTE: randomization for testing
	for i := range lightMap[idx] {
		j := rand.Intn(i + 1)
		lightMap[idx][i], lightMap[idx][j] = lightMap[idx][j], lightMap[idx][i]
	}

	DebugMsgf("Starting at %v, with: %v\n", idx, lightMap[idx])

	if len(lightMap[idx]) == 2 {
		panic("At corner")
	}

	for _, light := range lightMap[idx] {
		DebugMsgf("Testing %v\n", light)

		if slices.Contains(path, light) {
			DebugMsg("Can't go backwrds")
			continue
		}

		if !LookAhead(lightMap, light, 2, path) {
			continue
		}

		if len(lightMap[light]) == 3 {
			DebugMsgf("Found an edge on %s with %v\n", light, lightMap[light])
			return light, path
		}

		return WalkStraight(lightMap, light, path...)

	}

	panic("NOPE")
}

func main() {

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Inform either part-one or part-two")
	}

	var data, err = os.ReadFile("input.txt")
	panicIfErr(err)

	var lightMap = GetLights(strings.SplitSeq(string(data), "\n"))

	switch os.Args[1] {

	case "part-one":

		var cornerIdx = FindIdxAnyCorner(lightMap)

		var corner = FindAnyCorner(lightMap, cornerIdx)

		var steps = ((len(corner) - 1) / 2)
		var result = FindMiddle(lightMap, corner[steps], steps, corner...)

		fmt.Printf("Middle: \n%s\n", result)

	case "part-two":

		type coordinates struct {
			x, y  int
			paths [][]string
		}

		// NOTE:
		// The light with ID 1 goes at coordinates 47,30.
		// The light with ID 2 goes at coordinates 29,59.
		// The light with ID 3 goes at coordinates 56,35.
		var positions = map[string]coordinates{
			"1":    {x: 47, y: 30},
			"2":    {x: 29, y: 59},
			"3":    {x: 56, y: 35},
			"2026": {x: 0, y: 0},
		}

		for pos, c := range positions {

			for _, light := range lightMap[pos] {
				var _, path = WalkStraight(lightMap, light, pos)
				c.paths = append(c.paths, path)
				positions[pos] = c
			}

			slices.SortFunc(c.paths, func(a, b []string) int { return len(a) - len(b) })

		}

		var x, y []string

		var distance_x = positions["3"].x - positions["2"].x
		var distance_y = positions["2"].y - positions["3"].y

		for key, item := range positions {
			for _, path := range item.paths {
				DebugMsgf("Item %4s, path: %v\n", key, path)
			}
		}

		// NOTE:
		// get to know which is x and y
		for _, path := range positions["2"].paths {

			if len(path) < distance_x || len(path) < distance_y {
				continue
			}

			for _, p := range positions["3"].paths {

				if len(p) < distance_x || len(p) < distance_y {
					continue
				}

				DebugMsgf("position x %s, position y %s\n", path[distance_x-1], p[distance_y-1])
				switch {

				case path[distance_x] == p[distance_y]:
					x = path

				case path[distance_y] == p[distance_x]:
					y = path

				}

			}
		}

		var reference = positions["2"]
		var target = positions["2026"]

		for _, path := range target.paths {

			for pos, light := range path {
				switch {

				case slices.Contains(x, light):
					target.x = reference.x + pos

				case slices.Contains(y, light):
					target.y = reference.y + pos

				}
			}

		}

		fmt.Printf("2026 position is: %d,%d\n", target.x, target.y)

	}

}
