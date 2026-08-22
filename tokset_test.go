package fate

import (
	"math/rand"
	"reflect"
	"testing"
)

func TestTokSet_Add(t *testing.T) {
	var tests = []struct {
		toks     []token
		expected []token
	}{
		{[]token{9, 7, 5, 3, 1}, []token{1, 3, 5, 7, 9}},
	}

	for _, tt := range tests {
		var a arena
		var ts tokset

		for _, tok := range tt.toks {
			ts.Add(&a, tok)
		}

		if !reflect.DeepEqual(ts.Tokens(&a), tt.expected) {
			t.Errorf("Add(%v) -> %v, expected %v", tt.toks, ts, tt.expected)
		}
	}
}

func TestTokSet_AddLarger(t *testing.T) {
	var tests = []struct {
		toks     []token
		expected []token
	}{
		{[]token{0, 1, 0xFF, 0xFF + 1, 0xFFFF, 0xFFFF + 1, 0xFFFFFF},
			[]token{0, 1, 0xFF, 0xFF + 1, 0xFFFF, 0xFFFF + 1, 0xFFFFFF}},
	}

	for _, tt := range tests {
		var a arena
		var ts tokset

		for _, tok := range tt.toks {
			ts.Add(&a, tok)
		}

		if !reflect.DeepEqual(ts.Tokens(&a), tt.expected) {
			t.Errorf("Add(%v) -> %v, expected %v", tt.toks, ts, tt.expected)
		}
	}
}

func TestTokSet_LenAndIndex(t *testing.T) {
	var a arena
	var ts tokset
	if ts.Len() != 0 {
		t.Errorf("empty tokset Len() => %d, want 0", ts.Len())
	}

	tokens := []token{5, 0x1FF, 0x1FFFF}
	for _, tok := range tokens {
		ts.Add(&a, tok)
	}

	if ts.Len() != 3 {
		t.Fatalf("Len() => %d, want 3", ts.Len())
	}

	// Index should return tokens in sorted order within each width class.
	for i := 0; i < ts.Len(); i++ {
		tok := ts.Index(&a, i)
		if tok != tokens[i] {
			t.Errorf("Index(%d) => %d, want %d", i, tok, tokens[i])
		}
	}
}

func TestTokSet_Tokens(t *testing.T) {
	var a arena
	var ts tokset
	if len(ts.Tokens(&a)) != 0 {
		t.Error("empty tokset Tokens() should be empty")
	}

	ts.Add(&a, 3)
	ts.Add(&a, 1)
	ts.Add(&a, 0x100)

	got := ts.Tokens(&a)
	want := []token{1, 3, 0x100}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Tokens() => %v, want %v", got, want)
	}
}

func TestTokSet_Choice(t *testing.T) {
	var a arena
	var ts tokset
	ts.Add(&a, 10)
	ts.Add(&a, 20)
	ts.Add(&a, 30)

	r := &prng{42}
	seen := make(map[token]bool)
	for i := 0; i < 100; i++ {
		tok := ts.Choice(&a, r)
		if tok != 10 && tok != 20 && tok != 30 {
			t.Fatalf("Choice() => %d, not in set", tok)
		}
		seen[tok] = true
	}

	if len(seen) < 2 {
		t.Errorf("Choice() returned only %d distinct values in 100 calls", len(seen))
	}
}

func TestTokSet_Duplicate(t *testing.T) {
	var a arena
	var ts tokset
	had := ts.Add(&a, 5)
	if had {
		t.Error("first Add should return false")
	}

	had = ts.Add(&a, 5)
	if !had {
		t.Error("duplicate Add should return true")
	}

	if ts.Len() != 1 {
		t.Errorf("Len() after duplicate Add => %d, want 1", ts.Len())
	}
}

func TestTokSet_NilLen(t *testing.T) {
	var a arena
	var ts *tokset
	if ts.Len() != 0 {
		t.Errorf("nil tokset Len() => %d, want 0", ts.Len())
	}
	if ts.Tokens(&a) != nil {
		t.Error("nil tokset Tokens() should be nil")
	}
}

func TestTokSet2_AddAndTokens(t *testing.T) {
	var ts tokset2

	had := ts.Add(10)
	if had {
		t.Error("first Add should return false")
	}

	had = ts.Add(5)
	if had {
		t.Error("Add of new token should return false")
	}

	had = ts.Add(10)
	if !had {
		t.Error("duplicate Add should return true")
	}

	got := ts.Tokens()
	want := []token{5, 10}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Tokens() => %v, want %v", got, want)
	}
}

func TestTokSet2_NilTokens(t *testing.T) {
	var ts *tokset2
	if ts.Tokens() != nil {
		t.Error("nil tokset2 Tokens() should be nil")
	}
}

func BenchmarkTokset_Add(b *testing.B) {
	var a arena
	var ts tokset

	rnd := rand.New(rand.NewSource(0))

	for i := 0; i < b.N; i++ {
		ts.Add(&a, token(rnd.Intn(100000)))
	}
}
