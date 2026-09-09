package fate

import (
	"testing"
	"unsafe"
)

func TestBigrams_Observe(t *testing.T) {
	var a arena
	var bi bigrams

	bi.Observe(&a, 1, 2)
	bi.Observe(&a, 1, 3)
	bi.Observe(&a, 1, 2) // duplicate

	ts := bi.Fwd(1)

	if ts.Len() != 2 {
		t.Errorf("bigrams[1].Len() => %d, want 2", ts.Len())
	}

	tokens := ts.Tokens(&a)
	if len(tokens) != 2 || tokens[0] != 2 || tokens[1] != 3 {
		t.Errorf("bigrams[1].Tokens() => %v, want [2 3]", tokens)
	}

	if bi.Fwd(99).Len() != 0 {
		t.Error("bigrams.Fwd(99) should be empty")
	}
}

func TestTrigrams_Observe(t *testing.T) {
	var a arena
	tri := newTrigrams()

	// Observe tok0=1 tok1=2 tok2=3 tok3=4
	had := tri.Observe(&a, 1, 2, 3, 4)
	if had {
		t.Error("first Observe should return false")
	}

	// Observe same context with different forward token.
	had = tri.Observe(&a, 5, 2, 3, 6)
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
	var a arena
	tri := newTrigrams()

	tri.Observe(&a, 0, 1, 2, 3)

	fwd := tri.Fwd(bigram{1, 2})
	if fwd.Len() != 1 {
		t.Fatalf("Fwd({1,2}).Len() => %d, want 1", fwd.Len())
	}

	if fwd.Tokens(&a)[0] != 3 {
		t.Errorf("Fwd({1,2}).Tokens()[0] => %d, want 3", fwd.Tokens(&a)[0])
	}

	rev := tri.Rev(bigram{1, 2})
	if rev.Len() != 1 {
		t.Fatalf("Rev({1,2}).Len() => %d, want 1", rev.Len())
	}
	if rev.Tokens(&a)[0] != 0 {
		t.Errorf("Rev({1,2}).Tokens()[0] => %d, want 0", rev.Tokens(&a)[0])
	}
}

func TestObservationSizes(t *testing.T) {
	if got := unsafe.Sizeof(edgeSet(0)); got != 4 {
		t.Errorf("unsafe.Sizeof(edgeSet(0)) => %d, want 4", got)
	}
	if got := unsafe.Sizeof(fwdrev{}); got != 8 {
		t.Errorf("unsafe.Sizeof(fwdrev{}) => %d, want 8", got)
	}
}

func TestEdgeStoreChunks(t *testing.T) {
	var (
		a     arena
		store edgeStore
		edges = make([]edgeSet, edgeChunkSize+1)
	)

	for i := range edges {
		first, second, third := token(i), token(i+1), token(i+2)
		if edges[i].Add(&a, &store, first) {
			t.Fatalf("edge %d reported first token as duplicate", i)
		}
		if edges[i].Add(&a, &store, second) {
			t.Fatalf("edge %d reported second token as duplicate", i)
		}
		if edges[i].Add(&a, &store, third) {
			t.Fatalf("edge %d reported third token as duplicate", i)
		}

		got := edges[i].Tokens(&a, &store)
		want := []token{first, second, third}
		if len(got) != len(want) {
			t.Fatalf("edge %d tokens => %v, want %v", i, got, want)
		}
		for j := range want {
			if got[j] != want[j] {
				t.Fatalf("edge %d tokens => %v, want %v", i, got, want)
			}
		}
	}

	if len(store.chunks) != 2 {
		t.Errorf("edge store chunks => %d, want 2", len(store.chunks))
	}
}

func TestEdgeSetRejectsOversizedToken(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("edgeSet.Add accepted a token above maxToken")
		}
	}()

	var (
		a     arena
		store edgeStore
		edge  edgeSet
	)
	edge.Add(&a, &store, maxToken+1)
}
