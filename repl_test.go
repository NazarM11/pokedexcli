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
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input: "HELLO WORLD",
			expected: []string{"hello", "world"},
		},
		{
			input: "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			input: "hello",
			expected: []string{"hello"},
		},
		{
			input: " ",
			expected: []string{},
		},
		{
			input: "",
			expected: []string{},
		},
	}
		
		for _, c := range cases {
			actual := cleanInput(c.input)
			if (len(actual) != len(c.expected)) {
				t.Errorf("len mismatch %d != %d", len(actual), len(c.expected))
				continue
			}
			for i := range actual {
				word := actual[i]
				expectedWord := c.expected[i]
				if (word != expectedWord) {
					t.Errorf("word mismatch at index %d: %s != %s", i, actual[i], c.expected[i])
				}
			}
		}
}