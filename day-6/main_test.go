package main

import (
	"fmt"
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

	var corner = FindNextCorner(lightMap, "7")

	var steps = ((len(corner) - 1) / 2)
	var result = FindMiddle(lightMap, corner[steps], steps, corner...)

	if result != "6" {
		t.Errorf("FAILED: expected 6, got %s", result)
	}

}

func TestFindNextCorner(t *testing.T) {

	var lightMap = GetLights(strings.SplitSeq(testInput, "\n"))
	// var cornerIdx = FindIdxAnyCorner(lightMap)

	var result = FindNextCorner(lightMap, "3")

	if len(result) != 3 {
		t.Errorf("FAILED: Expected 3, got %s", result)
	}

	DebugMsg(fmt.Sprintf("Path: %v\n", result))

}
