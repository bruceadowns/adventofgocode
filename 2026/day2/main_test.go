package main

import (
	"bytes"
	"testing"
)

func Test_Part1(t *testing.T) {
	for _, v := range []struct {
		stdin    string
		expected int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	} {
		lines := In(bytes.NewBufferString(v.stdin))
		actual := Part1(lines)

		if actual != v.expected {
			t.Errorf("actual: %d expected: %d", actual, v.expected)
		}
	}
}

func Test_Part2(t *testing.T) {
	actual := Part2(In(bytes.NewBufferString("")))
	expected := 0

	if actual != expected {
		t.Errorf("actual: %d expected: %d", actual, expected)
	}
}
