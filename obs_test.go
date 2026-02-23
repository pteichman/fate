package fate

import (
	"testing"
)

func TestBigrams_Observe(t *testing.T) {
	bi := make(bigrams)

	bi.Observe(1, 2)
	bi.Observe(1, 3)
	bi.Observe(1, 2) // duplicate

	ts := bi[1]
	if ts == nil {
		t.Fatal("bigrams[1] is nil after Observe")
	}

	if ts.Len() != 2 {
		t.Errorf("bigrams[1].Len() => %d, want 2", ts.Len())
	}

	tokens := ts.Tokens()
	if len(tokens) != 2 || tokens[0] != 2 || tokens[1] != 3 {
		t.Errorf("bigrams[1].Tokens() => %v, want [2 3]", tokens)
	}

	// Unobserved key should be nil.
	if bi[99] != nil {
		t.Error("bigrams[99] should be nil")
	}
}

func TestTrigrams_Observe(t *testing.T) {
	tri := make(trigrams)

	// Observe tok0=1 tok1=2 tok2=3 tok3=4
	had := tri.Observe(1, 2, 3, 4)
	if had {
		t.Error("first Observe should return false")
	}

	// Observe same context with different forward token.
	had = tri.Observe(5, 2, 3, 6)
	if !had {
		t.Error("second Observe on same bigram should return true")
	}

	// Check forward: bigram{2,3} should have tokens 4 and 6.
	fwd := tri.Fwd(bigram{2, 3})
	if fwd.Len() != 2 {
		t.Errorf("Fwd({2,3}).Len() => %d, want 2", fwd.Len())
	}

	// Check reverse: bigram{2,3} should have tokens 1 and 5.
	rev := tri.Rev(bigram{2, 3})
	if rev.Len() != 2 {
		t.Errorf("Rev({2,3}).Len() => %d, want 2", rev.Len())
	}
}

func TestTrigrams_FwdRev(t *testing.T) {
	tri := make(trigrams)

	tri.Observe(0, 1, 2, 3)

	fwd := tri.Fwd(bigram{1, 2})
	if fwd.Len() != 1 {
		t.Fatalf("Fwd({1,2}).Len() => %d, want 1", fwd.Len())
	}
	if fwd.Tokens()[0] != 3 {
		t.Errorf("Fwd({1,2}).Tokens()[0] => %d, want 3", fwd.Tokens()[0])
	}

	rev := tri.Rev(bigram{1, 2})
	if rev.Len() != 1 {
		t.Fatalf("Rev({1,2}).Len() => %d, want 1", rev.Len())
	}
	if rev.Tokens()[0] != 0 {
		t.Errorf("Rev({1,2}).Tokens()[0] => %d, want 0", rev.Tokens()[0])
	}
}
