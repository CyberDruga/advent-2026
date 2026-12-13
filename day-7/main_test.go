package main

import "testing"

var testInput = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B
`

func TestStuff(t *testing.T) {
	var test = "at 10606,13707"

	t.Logf("Value: %s\n", test[3:])
}

func TestProcessInstruction(t *testing.T) {

	type test struct {
		x, y int
	}

	var tests = map[string]test{
		"F":      {9960, 13817},
		"A":      {10606, 13707},
		"B":      {10623, 13546},
		"D":      {10501, 13717},
		"SHOVEL": {10185, 13797},
	}

	for loc, expect := range tests {

		var instructions = GetInstructions(testInput)
		var x, y = ProcessInstruction(instructions, loc)

		t.Logf("location %s got %d,%d\n", loc, x, y)

		if x != expect.x || y != expect.y {
			t.Errorf("FAILED: expected %d,%d but got %d,%d", expect.x, expect.y, x, y)
		}
	}

}
