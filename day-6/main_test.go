package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

var testInput = `
7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

// 4--9--2
// |  |  |
// 1--6--5
// |  |  |
// 3--8--7

func TestFindMiddle(t *testing.T) {

	var lightMap = GetLights(strings.SplitSeq(testInput, "\n"))

	var corner = FindAnyCorner(lightMap, "7")

	var steps = ((len(corner) - 1) / 2)
	var result = FindMiddle(lightMap, corner[steps], steps, corner...)

	if result != "6" {
		t.Errorf("FAILED: expected 6, got %s", result)
	}

}

func GetRealInputLights() lightMap {
	var data, err = os.ReadFile("input.txt")
	panicIfErr(err)

	return GetLights(strings.SplitSeq(string(data), "\n"))
}

func TestGetPositions(t *testing.T) {

	var lightMap = GetRealInputLights()

	for _, pos := range []string{"1", "2", "3", "2026"} {
		t.Logf("Position %-4s has %v", pos, lightMap[pos])
	}

}

func TestFindNextEdge(t *testing.T) {

	var lightMap = GetRealInputLights()

	for _, pos := range []string{"1", "2", "3", "2026"} {

		var paths [][]string

		for _, light := range lightMap[pos] {
			var _, path = WalkStraight(lightMap, light, pos)
			paths = append(paths, path)
		}

		t.Logf("For item %v:\n", pos)
		for i, path := range paths {
			t.Logf("path %d:  %v\n", i, path)
		}

	}

}

func TestFindNextCorner(t *testing.T) {

	var lightMap = GetLights(strings.SplitSeq(testInput, "\n"))
	// var cornerIdx = FindIdxAnyCorner(lightMap)

	var result = FindAnyCorner(lightMap, "3")

	if len(result) != 3 {
		t.Errorf("FAILED: Expected 3, got %s", result)
	}

	DebugMsg(fmt.Sprintf("Path: %v\n", result))

}
