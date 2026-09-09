package fate

import (
	"encoding/binary"
	"sort"
)

// tokset is a set of tokens with a deliberately tight in-memory
// representation. A book-sized model holds millions of these, nearly
// all of them tiny, so the fixed cost of an empty set matters far more
// than the encoding of its elements.
//
// The struct is 16 bytes and holds no pointer, so the garbage collector
// never traces it. Tokens are packed little-endian at a fixed width of
// 1 to 3 bytes, sized to the largest token the set holds. Small sets --
// about 96% of them in a real model -- keep those bytes in data and
// never allocate at all. Larger sets spill to an arena and reuse data
// to hold the block's address instead:
//
//	inline:  data = tokens packed at width() bytes each
//	spilled: data = [handle uint64][class uint8][tail uint8][unused]
//
// n packs the element count together with the width and the spilled
// flag. See the bit layout constants below.
//
// Element order is unspecified: Tokens returns a sorted copy, but the
// internal layout only promises that Index(i) is stable and O(1) for
// i in [0, Len()), which is what makes Choice a uniform draw.
//
// Tokens greater than maxToken are not supported. That is enough token
// space to handle the Web 1T corpus.
type tokset struct {
	data [inlineBytes]byte
	n    uint32
}

const (
	// inlineBytes is the storage a set gets for free inside the
	// struct: 12 tokens at 1 byte each, or 4 at 3 bytes each.
	inlineBytes = 12

	// Tokens are packed at 1, 2, or 3 bytes.
	maxWidth = 3
	maxToken = token(1)<<(8*maxWidth) - 1

	// A spilled set keeps up to maxTail recent additions in an
	// unsorted run at the end. See the comment on insert.
	maxTail = 64
)

// Bit layout of tokset.n.
const (
	countBits  = 28
	countMask  = 1<<countBits - 1
	widthShift = countBits
	widthMask  = 7
	spilledBit = 1 << 31
)

func (t *tokset) count() int { return int(t.n & countMask) }
func (t *tokset) width() int { return int(t.n>>widthShift) & widthMask }
func (t *tokset) spilled() bool {
	return t.n&spilledBit != 0
}

func (t *tokset) setCount(n int) {
	t.n = t.n&^countMask | uint32(n)
}

func (t *tokset) setWidth(w int) {
	t.n = t.n&^(widthMask<<widthShift) | uint32(w)<<widthShift
}

// Accessors for the spilled header. These are meaningless, and must not
// be called, while the set is still inline.
func (t *tokset) handle() uint64     { return binary.LittleEndian.Uint64(t.data[0:8]) }
func (t *tokset) class() uint        { return uint(t.data[8]) }
func (t *tokset) setHandle(h uint64) { binary.LittleEndian.PutUint64(t.data[0:8], h) }
func (t *tokset) setClass(c uint)    { t.data[8] = byte(c) }
func (t *tokset) setTail(n int)      { t.data[9] = byte(n) }

// tailLen is the number of trailing elements of a spilled set that are
// not in sorted order. Inline sets are wholly unsorted and always
// report zero; nothing consults the sorted region while a set is
// inline.
func (t *tokset) tailLen() int {
	if !t.spilled() {
		return 0
	}
	return int(t.data[9])
}

// room is the number of bytes the set's current storage can hold.
func (t *tokset) room() int {
	if !t.spilled() {
		return inlineBytes
	}
	return 1 << t.class()
}

// storage returns the first n bytes of wherever this set's tokens live.
// The slice aliases that storage, so writes go through to the set.
func (t *tokset) storage(a *arena, n int) []byte {
	if !t.spilled() {
		return t.data[:n]
	}
	return a.bytes(t.handle(), n)
}

// Add inserts tok into the set. It reports whether tok was already
// present, following the same convention as a map lookup.
func (t *tokset) Add(a *arena, tok token) bool {
	if tok > maxToken {
		panic("token value exceeds maximum supported (0xFFFFFF)")
	}

	if w := widthOf(tok); w > t.width() {
		t.widen(a, w)
	}

	n, w := t.count(), t.width()
	buf := t.storage(a, n*w)

	if !t.spilled() {
		// Inline sets are unsorted: at no more than a dozen
		// packed tokens, a linear scan beats a binary search
		// and appending beats keeping order.
		for i := 0; i < n; i++ {
			if getToken(buf, w, i) == tok {
				return true
			}
		}
	} else {
		// Membership check: the sorted region is binary
		// searched; the unsorted tail, which is at most maxTail
		// elements and sits in cache next to it, is scanned.
		sorted := n - t.tailLen()
		if i := search(buf, w, sorted, tok); i < sorted && getToken(buf, w, i) == tok {
			return true
		}

		for j := sorted; j < n; j++ {
			if getToken(buf, w, j) == tok {
				return true
			}
		}
	}

	t.insert(a, tok)
	return false
}

// Len returns the number of tokens in the set.
func (t *tokset) Len() int {
	if t == nil {
		return 0
	}
	return t.count()
}

// Index returns the i'th token in the set's internal order, which is
// unspecified but stable. It is O(1), which is what lets Choice draw
// uniformly without walking the set.
func (t *tokset) Index(a *arena, i int) token {
	n := t.count()
	if i < 0 || i >= n {
		panic("tokset index out of range")
	}

	w := t.width()
	return getToken(t.storage(a, n*w), w, i)
}

// Choice returns a token drawn uniformly at random from the set.
func (t *tokset) Choice(a *arena, r *prng) token {
	return t.Index(a, r.Intn(t.Len()))
}

// Tokens returns the set's tokens in sorted order. The internal order
// is not necessarily sorted, so this sorts the copy it returns.
func (t *tokset) Tokens(a *arena) []token {
	if t == nil || t.count() == 0 {
		return nil
	}

	n, w := t.count(), t.width()
	buf := t.storage(a, n*w)

	toks := make([]token, n)
	for i := range toks {
		toks[i] = getToken(buf, w, i)
	}

	sort.Slice(toks, func(i, j int) bool { return toks[i] < toks[j] })

	return toks
}

// AppendTo appends the set's tokens to dst in the set's internal
// order, which is unspecified. Unlike Tokens it does not sort and
// does not allocate beyond growing dst.
func (t *tokset) AppendTo(a *arena, dst []token) []token {
	if t == nil || t.count() == 0 {
		return dst
	}

	n, w := t.count(), t.width()
	buf := t.storage(a, n*w)
	for i := 0; i < n; i++ {
		dst = append(dst, getToken(buf, w, i))
	}

	return dst
}

// insert adds tok, which the caller has already established is not in
// the set.
func (t *tokset) insert(a *arena, tok token) {
	n, w := t.count(), t.width()

	// ensure may move the set out to the arena, so ask it for the
	// buffer before deciding which branch we are in.
	buf := t.ensure(a, n+1, w)
	t.setCount(n + 1)

	if !t.spilled() {
		// Inline sets are unsorted, so the new token just goes
		// on the end.
		putToken(buf, w, n, tok)
		return
	}

	// A sorted insert into a spilled set would move half the set on
	// every call, which is quadratic over the life of a set that
	// ends up with tens of thousands of elements. Instead new
	// tokens land in an unsorted tail and are merged in bulk, which
	// makes the amortized cost proportional to maxTail rather than
	// to the size of the set.
	putToken(buf, w, n, tok)
	t.setTail(t.tailLen() + 1)

	if t.tailLen() == maxTail {
		t.mergeTail(a)
	}
}

// mergeTail folds the unsorted tail back into the sorted region,
// leaving the whole set sorted again.
//
// It works from the back, so every element lands in its final slot
// exactly once. The point of going in this direction is that the sorted
// elements between two neighbouring tail values move as a single block:
// copy shifts them at memmove speed instead of a token at a time, which
// is what makes a merge cheaper than the inserts it stands in for.
func (t *tokset) mergeTail(a *arena) {
	n, w := t.count(), t.width()
	k := t.tailLen()
	buf := t.storage(a, n*w)

	// Lift the tail out and sort it. It is capped at maxTail
	// elements, so an insertion sort over a stack array beats
	// anything that would allocate.
	var tail [maxTail]token
	for i := range tail[:k] {
		tail[i] = getToken(buf, w, n-k+i)
	}
	insertionSort(tail[:k])

	// i counts the sorted elements not yet placed. They sit in
	// buf[0:i] already in the right relative order, so they only
	// ever need shifting right.
	i := n - k
	for j := k - 1; j >= 0; j-- {
		// buf[p:i] is everything still greater than tail[j], so
		// it ends up after it: shifted right by the j+1 tail
		// values already placed. search finds the first element
		// greater than tail[j] rather than the first equal to it
		// because Add has already ruled out duplicates.
		p := search(buf, w, i, tail[j])
		if p < i {
			copy(buf[(p+j+1)*w:], buf[p*w:i*w])
			i = p
		}
		putToken(buf, w, i+j, tail[j])
	}

	t.setTail(0)
}

// widen repacks the set at a larger bytes-per-token. A set widens at
// most twice in its life (1 -> 2 -> 3 bytes), so the repack costs
// nothing amortized.
func (t *tokset) widen(a *arena, w int) {
	t.ensure(a, t.count(), w)
	t.setWidth(w)
}

// ensure makes the set able to hold n tokens at w bytes each, moving it
// to larger storage if its current storage cannot. Existing elements
// are preserved, repacked to the new width if it changed. It returns
// the set's storage, sized for n tokens.
//
// This is the only place a set's bytes move; everything else just
// writes through the slice it returns.
func (t *tokset) ensure(a *arena, n, w int) []byte {
	count, from := t.count(), t.width()
	need := n * w

	// The tokens can stay where they are. This is the common case by
	// far: only widening needs any work, and that happens at most
	// twice in a set's life.
	if need <= t.room() {
		buf := t.storage(a, need)
		if w != from {
			repack(buf, buf, count, from, w)
		}
		return buf
	}

	// Out of room: take a block from the arena and move into it.
	// The set is still in its old state here, so storage() reads
	// from the right place.
	handle, class := a.alloc(need)
	dst := a.bytes(handle, need)
	repack(dst, t.storage(a, count*from), count, from, w)

	// Read the old header before overwriting it. The tail survives a
	// move -- those elements are still unsorted afterwards -- and is
	// zero when the set is arriving from inline storage.
	tail := t.tailLen()
	if t.spilled() {
		a.release(t.handle(), t.class())
	} else {
		// Inline sets are unsorted, but the spilled layout
		// depends on a sorted region below the tail. Establish
		// it now; a set spills once, and count is at most a
		// dozen elements here.
		sortPacked(dst, count, w)
	}

	// Writing the header overwrites data, which until now may have
	// held the tokens themselves.
	t.n |= spilledBit
	t.setHandle(handle)
	t.setClass(class)
	t.setTail(tail)

	return dst
}

// search returns the index of the first of the n tokens in buf that is
// greater than or equal to tok, or n if there is none. buf must hold
// those n tokens in sorted order.
//
// This is sort.Search specialized to packed tokens. The closure
// sort.Search needs costs more than the search itself at these sizes.
func search(buf []byte, w, n int, tok token) int {
	lo, hi := 0, n
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if getToken(buf, w, mid) < tok {
			lo = mid + 1
		} else {
			hi = mid
		}
	}

	return lo
}

// repack rewrites n tokens from src, packed at `from` bytes each, into
// dst packed at `to` bytes each. dst and src may be the same slice, as
// long as to >= from: the loop runs backwards so it never overwrites an
// element it has not read yet.
func repack(dst, src []byte, n, from, to int) {
	if from == to {
		copy(dst, src[:n*from])
		return
	}

	for i := n - 1; i >= 0; i-- {
		putToken(dst, to, i, getToken(src, from, i))
	}
}

// sortPacked sorts n tokens packed at w bytes each in buf. It is only
// used when an inline set spills, so n is at most inlineBytes.
func sortPacked(buf []byte, n, w int) {
	var toks [inlineBytes]token
	for i := 0; i < n; i++ {
		toks[i] = getToken(buf, w, i)
	}
	insertionSort(toks[:n])
	for i := 0; i < n; i++ {
		putToken(buf, w, i, toks[i])
	}
}

// insertionSort sorts toks. It is only ever handed at most maxTail
// elements, where it beats sort.Slice and does not allocate.
func insertionSort(toks []token) {
	for i := 1; i < len(toks); i++ {
		for j := i; j > 0 && toks[j-1] > toks[j]; j-- {
			toks[j-1], toks[j] = toks[j], toks[j-1]
		}
	}
}

// widthOf returns the number of bytes needed to hold tok.
func widthOf(tok token) int {
	switch {
	case tok <= 0xFF:
		return 1
	case tok <= 0xFFFF:
		return 2
	}
	return 3
}

// getToken reads the i'th token from buf, where tokens are packed
// little-endian at w bytes each.
func getToken(buf []byte, w, i int) token {
	b := buf[i*w:]
	switch w {
	case 1:
		return token(b[0])
	case 2:
		return token(b[0]) | token(b[1])<<8
	default:
		return token(b[0]) | token(b[1])<<8 | token(b[2])<<16
	}
}

// putToken writes tok as the i'th token of buf, packed at w bytes.
func putToken(buf []byte, w, i int, tok token) {
	b := buf[i*w:]
	switch w {
	case 1:
		b[0] = byte(tok)
	case 2:
		b[0], b[1] = byte(tok), byte(tok>>8)
	default:
		b[0], b[1], b[2] = byte(tok), byte(tok>>8), byte(tok>>16)
	}
}
