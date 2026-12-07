package main

import (
	"fmt"
	"strings"
	"sync"
	"testing"
)

var testInput = "[9] [*9] [/2] [1->9] [oct] [bksp]"

func TestPressButtons(t *testing.T) {
	var input = "[4]"
	var button = GetButtons(input)[input]

	var result = PressButtons("0", 0, button, button, button)

	if result != "444" {
		t.Errorf("FAILED: expected 444, got %v ", result)
	}

	input = "[*2]"
	button = GetButtons(input)[input]
	result = PressButtons("4096", 4, button, button, button)

	if result != "8192" {
		t.Errorf("FAILED: expected 8192, got %v ", result)
	}
}

func TestParsePattern(t *testing.T) {
	type item struct {
		pattern string
		display string
		expect  string
	}

	var tests = []item{
		{pattern: "[9]", display: "0", expect: "9"},
		{pattern: "[9]", display: "9", expect: "99"},
		{pattern: "[9]", display: "10", expect: "109"},
		{pattern: "[*11]", display: "0", expect: "0"},
		{pattern: "[*11]", display: "123", expect: "1353"},
		{pattern: "[/7]", display: "118", expect: "16"},
		{pattern: "[/7]", display: "16", expect: "2"},
		{pattern: "[/7]", display: "0", expect: "0"},
		{pattern: "[1->8]", display: "101", expect: "808"},
		{pattern: "[1->8]", display: "999", expect: "999"},
		{pattern: "[oct]", display: "123", expect: "173"},
		{pattern: "[oct]", display: "173", expect: "255"},
		{pattern: "[oct]", display: "0", expect: "0"},
		{pattern: "[oct]", display: "9", expect: "11"},
		{pattern: "[oct]", display: "11", expect: "13"},
		{pattern: "[bksp]", display: "25", expect: "2"},
		{pattern: "[bksp]", display: "2", expect: "0"},
		{pattern: "[bksp]", display: "0", expect: "0"},
	}

	for _, item := range tests {
		var result = ParsePattern(item.pattern)(item.display)
		DebugMsg(fmt.Sprintf("Testing %-7s with displaly %-7s got %-7s", item.pattern, item.display, result))

		if result != item.expect {
			t.Errorf("FAILED: pattern %s expected %s, got %s", item.pattern, item.expect, result)
		}
	}
}

func TestRegexMatch(t *testing.T) {
	type item struct {
		pattern     string
		str         string
		expect      int
		shouldMatch bool
	}

	var tests = []item{
		{pattern: `\[(\d+)\]`, str: "[9]", expect: 1, shouldMatch: true},
		{pattern: `\[([*/])(\d+)\]`, str: "[*9]", expect: 2, shouldMatch: true},
		{pattern: `\[([*/])(\d+)\]`, str: "[/2]", expect: 2, shouldMatch: true},
		{pattern: `\[(\d+)->(\d+)\]`, str: "[1->9]", expect: 2, shouldMatch: true},
		{pattern: `\[(\w+)\]`, str: "[oct]", expect: 1, shouldMatch: true},
		{pattern: `\[(\w+)\]`, str: "[bksp]", expect: 1, shouldMatch: true},
	}

	for _, item := range tests {

		matches, ok := RegexMatch(item.pattern, item.str)

		DebugMsg(fmt.Sprintf("pattern %-16s on %-7s got %v", item.pattern, item.str, strings.Join(matches, ", ")))

		if ok != item.shouldMatch || len(matches) != item.expect {
			t.Errorf("FAILED: pattern %-16s expected match %v of %d, got %v %d", item.pattern, item.shouldMatch, item.expect, ok, len(matches))
		}
	}
}

func TestStuff(t *testing.T) {
	var test sync.Pool

	test.Put("test")

	for item := test.Get(); item != nil; item = test.Get() {

		t.Logf("value %v", test.Get() == nil)

	}
}
