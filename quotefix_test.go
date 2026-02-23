package fate

import (
	"testing"
)

func TestQuoteFix_QuoteFix(t *testing.T) {
	tests := []struct {
		s        string
		expected string
	}{
		{"this is \"a test", "this is \"a test\""},
		{"\"this\" is \"a test", "\"this\" is \"a test\""},
		{"this) is \"a test", "(this) is \"a test\""},
		{"this)) is ((a test)", "((this)) is ((a test))"},
		{"this]) is ((a test)", "([this]) is ((a test))"},
		{"this” is “a test”", "“this” is “a test”"},
		{"(this is a test\"", "\"(this is a test)\""},
		{"this is a test :)", "this is a test :)"},
		{":) :( :-) :-( ;)", ":) :( :-) :-( ;)"},
	}

	for _, tt := range tests {
		result := QuoteFix(tt.s)
		if result != tt.expected {
			t.Fatalf("Quote(%s) -> %s, want %s", tt.s, result, tt.expected)
		}
	}
}

func TestCandidate(t *testing.T) {
	tests := []struct {
		tok      string
		expected bool
	}{
		{"hello", true},
		{":)", false},
		{":-)", false},
		{";)", false},
		{"(test)", true},
		{"\"hi\"", true},
	}

	for _, tt := range tests {
		result := candidate(tt.tok)
		if result != tt.expected {
			t.Errorf("candidate(%q) => %v, want %v", tt.tok, result, tt.expected)
		}
	}
}

func TestDirection(t *testing.T) {
	tests := []struct {
		s        string
		pos      int
		expected quotetype
	}{
		{`"hello"`, 0, open},          // quote at start of word
		{`"hello"`, 6, close},         // quote at end of word
		{`he"llo`, 2, open},           // closer to start of word
		{`hell"o`, 4, close},          // closer to end of word
		{`h"ello`, 1, open},           // quote near start
	}

	for _, tt := range tests {
		result := direction(tt.s, tt.pos)
		if result != tt.expected {
			t.Errorf("direction(%q, %d) => %v, want %v", tt.s, tt.pos, result, tt.expected)
		}
	}
}

func TestMirror(t *testing.T) {
	tests := []struct {
		input    rune
		expected rune
	}{
		{'(', ')'},
		{')', '('},
		{'{', '}'},
		{'}', '{'},
		{'[', ']'},
		{']', '['},
		{'"', '"'},
		{'\u201C', '\u201D'},
		{'\u201D', '\u201C'},
		{'a', 'a'}, // non-bracket unchanged
	}

	for _, tt := range tests {
		result := mirror(tt.input)
		if result != tt.expected {
			t.Errorf("mirror(%q) => %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestLiterals(t *testing.T) {
	result := literals("abc")
	if len(result) != 3 {
		t.Fatalf("literals(\"abc\") len => %d, want 3", len(result))
	}
	for _, qr := range result {
		if qr.t != literal {
			t.Errorf("literals() produced type %v, want literal", qr.t)
		}
	}
}

func TestQuoterunes(t *testing.T) {
	result := quoterunes("(a)")
	if len(result) != 3 {
		t.Fatalf("quoterunes(\"(a)\") len => %d, want 3", len(result))
	}
	if result[0].t != open || result[0].r != '(' {
		t.Errorf("quoterunes[0] => %v, want open '('", result[0])
	}
	if result[1].t != literal || result[1].r != 'a' {
		t.Errorf("quoterunes[1] => %v, want literal 'a'", result[1])
	}
	if result[2].t != close || result[2].r != ')' {
		t.Errorf("quoterunes[2] => %v, want close ')'", result[2])
	}
}

func TestFixfwd(t *testing.T) {
	// Unmatched open paren should get a close appended.
	input := []quoterune{
		{open, '('},
		{literal, 'a'},
	}
	result := flatten(fixfwd(input))
	if result != "(a)" {
		t.Errorf("fixfwd unmatched open => %q, want %q", result, "(a)")
	}
}

func TestFixrev(t *testing.T) {
	// Unmatched close paren should get an open prepended.
	input := []quoterune{
		{literal, 'a'},
		{close, ')'},
	}
	result := flatten(fixrev(input))
	if result != "(a)" {
		t.Errorf("fixrev unmatched close => %q, want %q", result, "(a)")
	}
}
