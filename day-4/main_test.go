package main

import (
	"strings"
	"testing"
)

func TestRotateList(t *testing.T) {
	var testCase = strings.Split("123456", "")

	var result = RotateList(testCase, 3)

	if strings.Join(result, "") != "456123" {
		t.Errorf(`FAILED: expected "456123", got "%s"`, result)
	}

}

func TestCheckAnswer(t *testing.T) {
	type item struct {
		code   string
		expect bool
	}
	var tests = map[string]item{
		"rgbrgbrgbr": {code: "rgb", expect: true},
		"rgbrrbrgbr": {code: "rrr", expect: false},
		"?rv":        {code: "vr", expect: true},
		"o??v???y":   {code: "ovyvo", expect: true},
		"??bg?v??":   {code: "bvbg", expect: true},
		"??b?????":   {code: "b", expect: true},
		"???":        {code: "r", expect: true},
	}

	for code, item := range tests {
		var codeList, expectList = strings.Split(code, ""), strings.Split(item.code, "")

		var answer = checkAnswer(codeList, expectList)

		if answer != item.expect {
			t.Errorf(`FAILED: "%v" expected %v, returned %v`, code, item.expect, answer)
		}
	}
}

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

	for code, expect := range tests {

		var pattern = CheckString(code)

		t.Logf(`testing "%s", got %d steps: %v`, code, len(pattern), pattern)

		if len(pattern) != expect {
			t.Errorf(`FAILED: "%s" expected %d, got %d`, code, expect, len(pattern))
		}
	}

}

func TestStuff(t *testing.T) {
	t.Logf("Result %v\n", (-5 % 3))
}
