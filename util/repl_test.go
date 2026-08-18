package util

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
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    "   ",
			expected: []string{},
		},
		{
			input:    "hello",
			expected: []string{"hello"},
		},
		{
			input:    "CamelCase Words HERE",
			expected: []string{"camelcase", "words", "here"},
		},
		{
			input:    "one    two     three",
			expected: []string{"one", "two", "three"},
		},
		{
			input:    "  leading and trailing  ",
			expected: []string{"leading", "and", "trailing"},
		},
	}

	for _, c := range cases {
		actual := CleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Error("function did not return expected output:")
			t.Errorf("Expected: %v", c.expected)
			t.Errorf("Actual: %v", actual)
			continue
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Error("function did not return expected words")
				t.Errorf("Expected: %v", expectedWord)
				t.Errorf("Actual: %v", word)
				t.Fail()
			}
		}
	}
}
