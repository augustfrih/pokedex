package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "   hello world     ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "hello",
			expected: []string{"hello"},
		},
		{
			input:    "hello  ",
			expected: []string{"hello"},
		},
		{
			input:    "hello, my name is August",
			expected: []string{"hello,", "my", "name", "is", "august"},
		},
		{
			input:    "hello  ",
			expected: []string{"hello"},
		},
		{
			input:    "hello  ",
			expected: []string{"hello"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("%v length is %v, originals (%v) len is: %v", actual, len(actual), c.expected, len(c.expected))
		}
		for i := range actual {
			if c.expected[i] != actual[i] {
				t.Errorf("expected %v, got: %v, testcase: %v", c.expected[i], actual[i], c.expected)
			}
		}
	}
}
