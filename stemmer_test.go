package fate

import "testing"

func TestStemmer_Stem(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Hello", "hello"},
		{"HELLO", "hello"},
		{"café", "cafe"},
		{"CAFÉ", "cafe"},
		{"hello!", "hello"},
		{"don't", "dont"},
		{"it's", "its"},
		{"(test)", "test"},
		{"", ""},
		{"123", "123"},
		{"hello world", "hello world"},
		{"résumé", "resume"},
	}

	for _, tt := range tests {
		result := DefaultStemmer.Stem(tt.input)
		if result != tt.expected {
			t.Errorf("Stem(%q) => %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestIsNonWord(t *testing.T) {
	tests := []struct {
		r        rune
		expected bool
	}{
		{'a', false},
		{'!', true},
		{'.', true},
		{' ', false},
		{'0', false},
	}

	for _, tt := range tests {
		result := isNonWord(tt.r)
		if result != tt.expected {
			t.Errorf("isNonWord(%q) => %v, want %v", tt.r, result, tt.expected)
		}
	}
}
