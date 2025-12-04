package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		// add more cases here
		{
			input:    "foo bar baz",
			expected: []string{"foo", "bar", "baz"},
		},
		{
			input:    "   leading and trailing spaces   ",
			expected: []string{"leading", "and", "trailing", "spaces"},
		},
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    "   ",
			expected: []string{},
		},
		{
			input:    "singleword",
			expected: []string{"singleword"},
		},
		{
			input:    "multiple    spaces   between   words",
			expected: []string{"multiple", "spaces", "between", "words"},
		},
		{
			input:    " punctuation! should, be? handled. ",
			expected: []string{"punctuation!", "should,", "be?", "handled."},
		},
		{
			input:    "new\nline\tand\ttabs",
			expected: []string{"new", "line", "and", "tabs"},
		},
		{
			input:    " mixed \n whitespace \t types ",
			expected: []string{"mixed", "whitespace", "types"},
		},
		{
			input:    "123 456 789",
			expected: []string{"123", "456", "789"},
		},
		{
			input:    " special #$%^&*() characters ",
			expected: []string{"special", "#$%^&*()", "characters"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		// Check the length of the actual slice against the expected slice
		// if they don't match, use t.Errorf to print an error message
		// and fail the test

		if len(actual) != len(c.expected) {
			t.Errorf("For input '%s', expected length %d but got %d", c.input, len(c.expected), len(actual))
			continue
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			// Check each word in the slice
			// if they don't match, use t.Errorf to print an error message
			// and fail the test
			if word != expectedWord {
				t.Errorf("For input '%s', expected word '%s' at index %d but got '%s'", c.input, expectedWord, i, word)
			}
		}
	}
}
