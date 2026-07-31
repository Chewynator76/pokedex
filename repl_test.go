package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input   string
		expected []string
	}{
		{
			input:	"  hello world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:	"I LIKE TRAINS",
			expected: []string{"i", "like", "trains"},
		},
		{
			input: "theentiretyofthebeemovie",
			expected: []string{"theentiretyofthebeemovie"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("got length = %d; expected length = %d", len(actual), len(c.expected))
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("got %s; expected %s", word, expectedWord)
				t.Fail()
			}
		}
	}
}