package main

import (
	"bytes"
	"testing"
)

var lines Input

func init() {
	stdin := `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`
	lines = In(bytes.NewBufferString(stdin))
}

func Test_Part1(t *testing.T) {
	actual := Part1(lines)
	expected := 186276

	if actual != expected {
		t.Errorf("actual: %d expected: %d", actual, expected)
	}
}

func Test_Part2(t *testing.T) {
	actual := Part2(lines)
	expected := 193050

	if actual != expected {
		t.Errorf("actual: %d expected: %d", actual, expected)
	}
}
