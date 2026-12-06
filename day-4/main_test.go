package main

import (
	"strings"
	"testing"
)

func TestCheckString(t *testing.T) {

	var tests = map[string]int{
		"rgbrgbrgbr": 3,
		"?rv":        2,
		"o??v???y":   5,
		"??bg?v??":   4,
		"??b?????":   1,
		"???":        1,

		"vy?g???v": 5, // steps: vyvgv
		"o?rygr":   6,
	}

	var sum, expectedSum int

	for code, expect := range tests {

		var steps = CheckString(code)

		t.Logf("testing %-10s, steps: %-10s - %d", code, strings.Join(steps, ""), len(steps))

		expectedSum += expect

		if len(steps) != expect {
			t.Errorf(`FAILED: "%s" expected %d, got %d, %s`, code, expect, len(steps), strings.Join(steps, ""))
		}
		sum += len(steps)
	}

	if sum != expectedSum {
		t.Errorf("total expected 16, got %d", sum)
	}

}

func TestStuff(t *testing.T) {
	var test = []int{1, 2, 3, 4, 5}

	t.Logf(`%v`, test[:1])
}
