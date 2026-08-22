package fate

import (
	"math/rand"
	"reflect"
	"sort"
	"testing"
	"unsafe"
)

// checkSet verifies a tokset against the set of tokens it should hold,
// exercising every accessor and the internal layout invariants.
func checkSet(t *testing.T, a *arena, ts *tokset, want map[token]bool) {
	t.Helper()

	var sorted []token
	for tok := range want {
		sorted = append(sorted, tok)
	}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })

	if ts.Len() != len(want) {
		t.Fatalf("Len() => %d, want %d", ts.Len(), len(want))
	}

	if got := ts.Tokens(a); !reflect.DeepEqual(got, sorted) {
		t.Fatalf("Tokens() => %v, want %v", got, sorted)
	}

	// Index must enumerate the set exactly once each, in some order.
	seen := make(map[token]bool, ts.Len())
	for i := 0; i < ts.Len(); i++ {
		tok := ts.Index(a, i)
		if !want[tok] {
			t.Fatalf("Index(%d) => %d, not in the set", i, tok)
		}
		if seen[tok] {
			t.Fatalf("Index(%d) => %d, already returned", i, tok)
		}
		seen[tok] = true
	}

	// Every element must be findable, and re-adding it must report
	// that it was already present.
	for tok := range want {
		if !ts.Add(a, tok) {
			t.Fatalf("Add(%d) on a present token reported it as new", tok)
		}
	}

	// The width must be exactly what the largest element needs, the
	// tail must be within bounds, and the sorted region must be sorted.
	if len(sorted) > 0 {
		if w := widthOf(sorted[len(sorted)-1]); ts.width() != w {
			t.Fatalf("width() => %d, want %d", ts.width(), w)
		}
	}

	if tail := ts.tailLen(); tail > maxTail || tail > ts.Len() {
		t.Fatalf("tailLen() => %d, out of bounds for a set of %d", tail, ts.Len())
	}

	// Inline sets are wholly unsorted; only spilled sets maintain
	// a sorted region below the tail.
	if ts.spilled() {
		n, w := ts.count(), ts.width()
		buf := ts.storage(a, n*w)
		for i := 1; i < n-ts.tailLen(); i++ {
			if getToken(buf, w, i-1) >= getToken(buf, w, i) {
				t.Fatalf("sorted region is not sorted at %d", i)
			}
		}
	}
}

// TestTokset_Reference cross-checks the set against a plain Go map
// across the sizes and token widths that select each storage path.
func TestTokset_Reference(t *testing.T) {
	// Sizes chosen to straddle the inline limit at every width and
	// the tail merge at maxTail.
	sizes := []int{0, 1, 2, 3, 4, 5, 6, 7, 12, 13, 63, 64, 65, 129, 1000, 5000}

	// Ranges chosen to pin the set at each width, plus a mix.
	ranges := []token{0x40, 0xFF, 0x100, 0xFFFF, 0x10000, 0xFFFFFF}

	for _, size := range sizes {
		for _, max := range ranges {
			var a arena
			var ts tokset

			want := make(map[token]bool)
			rnd := rand.New(rand.NewSource(int64(size) * int64(max)))

			for i := 0; i < size; i++ {
				tok := token(rnd.Int63()) % max
				had := ts.Add(&a, tok)
				if had != want[tok] {
					t.Fatalf("size=%d max=%#x: Add(%d) => %v, want %v",
						size, max, tok, had, want[tok])
				}
				want[tok] = true
			}

			checkSet(t, &a, &ts, want)
		}
	}
}

// TestTokset_DescendingInserts drives the worst case for the tail: every
// new token sorts before everything already in the set, so each merge
// has to move the whole sorted region.
func TestTokset_DescendingInserts(t *testing.T) {
	var a arena
	var ts tokset

	const n = 4 * maxTail
	want := make(map[token]bool)
	for tok := token(n); tok > 0; tok-- {
		ts.Add(&a, tok)
		want[tok] = true
	}

	checkSet(t, &a, &ts, want)
}

// TestTokset_WidenAfterSpill widens a set that has already spilled to
// the arena, which forces a repack into a larger block.
func TestTokset_WidenAfterSpill(t *testing.T) {
	var a arena
	var ts tokset

	want := make(map[token]bool)

	// Fill with every 1-byte token. At 256 bytes this is well past
	// inline storage, so the set is in the arena at width 1.
	for tok := token(0); tok <= 0xFF; tok++ {
		ts.Add(&a, tok)
		want[tok] = true
	}

	if !ts.spilled() || ts.width() != 1 {
		t.Fatalf("spilled=%v width=%d, want true and 1", ts.spilled(), ts.width())
	}

	// Each of these widens the whole set in place.
	for _, tok := range []token{0x100, 0xFFFF, 0x10000, 0xFFFFFF} {
		ts.Add(&a, tok)
		want[tok] = true
	}

	if ts.width() != 3 {
		t.Fatalf("width() => %d, want 3", ts.width())
	}

	checkSet(t, &a, &ts, want)
}

// TestTokset_WidenSpillsInlineSet covers the case where widening alone
// pushes an inline set out to the arena: 5 tokens fit inline at 2 bytes
// each but not at 3.
func TestTokset_WidenSpillsInlineSet(t *testing.T) {
	var a arena
	var ts tokset

	want := make(map[token]bool)
	for _, tok := range []token{1, 2, 3, 4, 5} {
		ts.Add(&a, tok)
		want[tok] = true
	}

	if ts.spilled() {
		t.Fatal("5 one-byte tokens should still be inline")
	}

	ts.Add(&a, 0xFFFFFF)
	want[0xFFFFFF] = true

	if !ts.spilled() {
		t.Fatal("6 three-byte tokens should have spilled")
	}

	checkSet(t, &a, &ts, want)
}

// TestTokset_ChoiceCoversSet checks that Choice can reach every element
// of a set large enough to have both a sorted region and a tail.
func TestTokset_ChoiceCoversSet(t *testing.T) {
	var a arena
	var ts tokset

	const n = maxTail + 10
	for tok := token(0); tok < n; tok++ {
		ts.Add(&a, tok)
	}

	r := &prng{1}
	seen := make(map[token]bool)
	for i := 0; i < 100*n; i++ {
		tok := ts.Choice(&a, r)
		if tok >= n {
			t.Fatalf("Choice() => %d, not in the set", tok)
		}
		seen[tok] = true
	}

	if len(seen) != n {
		t.Errorf("Choice() reached %d of %d elements", len(seen), n)
	}
}

// TestArena_ReusesFreedBlocks checks that a block released by a growing
// tokset is handed back out rather than growing the arena forever.
func TestArena_ReusesFreedBlocks(t *testing.T) {
	var a arena

	handle, class := a.alloc(100)
	if size := 1 << class; size < 100 {
		t.Fatalf("alloc(100) gave a block of %d bytes", size)
	}

	a.release(handle, class)

	again, againClass := a.alloc(100)
	if again != handle || againClass != class {
		t.Errorf("alloc after release => (%d, %d), want the freed (%d, %d)",
			again, againClass, handle, class)
	}
}

// TestArena_LargeBlocks covers blocks too big to share a slab, which
// get a dedicated slab and so always sit at offset zero.
func TestArena_LargeBlocks(t *testing.T) {
	var a arena

	// Interleave with small blocks to be sure the dedicated slab
	// does not disturb the slab the small ones are being cut from.
	small, _ := a.alloc(16)
	big, bigClass := a.alloc(4 * slabSize)
	small2, _ := a.alloc(16)

	if 1<<bigClass < 4*slabSize {
		t.Fatalf("large alloc gave %d bytes, want >= %d", 1<<bigClass, 4*slabSize)
	}

	// All three blocks must be independently writable.
	for _, tc := range []struct {
		handle uint64
		n      int
		fill   byte
	}{{small, 16, 1}, {big, 4 * slabSize, 2}, {small2, 16, 3}} {
		buf := a.bytes(tc.handle, tc.n)
		for i := range buf {
			buf[i] = tc.fill
		}
	}

	for _, tc := range []struct {
		handle uint64
		n      int
		fill   byte
	}{{small, 16, 1}, {big, 4 * slabSize, 2}, {small2, 16, 3}} {
		for i, b := range a.bytes(tc.handle, tc.n) {
			if b != tc.fill {
				t.Fatalf("block %d byte %d => %d, want %d", tc.handle, i, b, tc.fill)
			}
		}
	}
}

// TestTokset_Size guards the representation: the struct is 16 bytes and
// holds no pointer, which is the whole point of the arena indirection.
// A model holds millions of these, so a field added carelessly here
// costs megabytes.
func TestTokset_Size(t *testing.T) {
	if got := unsafe.Sizeof(tokset{}); got != 16 {
		t.Errorf("unsafe.Sizeof(tokset{}) => %d, want 16", got)
	}
}
