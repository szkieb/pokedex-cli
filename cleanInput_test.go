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
			input:    "hello   world   ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "  leading and trailing spaces   ",
			expected: []string{"leading", "and", "trailing", "spaces"},
		},
		{
			input:    "multiple     spaces",
			expected: []string{"multiple", "spaces"},
		},
		{
			input:    "",
			expected: []string{},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		// Check the length of the acutal slice against the expected slice
		// if they don't match, use t.Errorf to print an error message
		// and fail the test
		if len(actual) != len(c.expected) {
			t.Errorf("Error testing cleanInput. Length of slices does not match. Actual: %v; Expected: %v", actual, c.expected)
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			// Check each workd in the slice
			// if they don't match, use t.Errof to proint an err omessage
			// and fail the test
			if word != expectedWord {
				t.Errorf("Error testing cleanInput. Words do not match. Actual: %v; Expected: %v", word, expectedWord)
			}
		}

	}
}
