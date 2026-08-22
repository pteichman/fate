package fate

// arena is a bump allocator for the token buffers of large toksets.
//
// A model the size of a book corpus holds millions of toksets. Giving
// each one its own []byte costs a pointer the garbage collector has to
// trace, a slice header, and whatever the allocator rounds the request
// up to. The arena replaces all of that with a handful of large slabs
// and a uint64 handle per block, so the GC sees a few thousand pointers
// instead of a few million.
//
// Blocks are never moved, so a handle stays valid until it is freed.
type arena struct {
	// slabs are carved up from the front. A slab is never resized
	// or reordered, which is what keeps handles stable.
	slabs [][]byte

	// bump is 1 + the index of the slab small blocks are currently
	// being cut from, or 0 if there is not one yet. It cannot simply
	// be the newest slab: an oversized block appends a slab of its
	// own without disturbing where small blocks come from. Storing
	// it offset by one keeps the zero arena usable.
	bump int

	// used is the number of bytes handed out from the bump slab.
	used int

	// free holds the handles of blocks that have been released,
	// bucketed by size class. Toksets grow by abandoning a block
	// and taking a larger one, so these get reused constantly.
	free [numClasses][]uint64
}

const (
	// Slabs are 64 KiB. Handles pack a slab index and an offset
	// within that slab into a single uint64.
	slabBits = 16
	slabSize = 1 << slabBits
	slabMask = slabSize - 1

	// The smallest block worth handing out. Sets only reach the
	// arena once they outgrow their inline storage, so there is no
	// point rounding down further than this.
	minClass = 4 // 16 bytes

	// Enough classes to cover any block a tokset can ask for: at
	// most 2^24 tokens of 3 bytes each.
	numClasses = 32
)

// classOf returns the size class that can hold n bytes. Classes are
// powers of two: class c holds 1<<c bytes.
func classOf(n int) uint {
	c := uint(minClass)
	for 1<<c < n {
		c++
	}
	return c
}

// alloc reserves a block of at least n bytes. It returns a handle to
// the block and the size class it came from; the block is 1<<class
// bytes, which is always >= n and is already paid for, so callers
// should treat that as the capacity rather than n.
//
// The contents of a fresh block are unspecified.
func (a *arena) alloc(n int) (handle uint64, class uint) {
	class = classOf(n)
	size := 1 << class

	// Reuse a block another tokset outgrew, if one is waiting.
	if last := len(a.free[class]) - 1; last >= 0 {
		handle = a.free[class][last]
		a.free[class] = a.free[class][:last]
		return handle, class
	}

	// Blocks too big to share a slab get one to themselves. Their
	// offset within it is always zero.
	if size > slabSize {
		a.slabs = append(a.slabs, make([]byte, size))
		return uint64(len(a.slabs)-1) << slabBits, class
	}

	if a.bump == 0 || a.used+size > slabSize {
		a.slabs = append(a.slabs, make([]byte, slabSize))
		a.bump = len(a.slabs)
		a.used = 0
	}

	handle = uint64(a.bump-1)<<slabBits | uint64(a.used)
	a.used += size

	return handle, class
}

// release returns a block to the free list so a later alloc of the same
// class can reuse it. class must be the class alloc reported for this
// handle.
func (a *arena) release(handle uint64, class uint) {
	a.free[class] = append(a.free[class], handle)
}

// bytes returns the first n bytes of a block. The returned slice
// aliases the arena, so writing to it writes through to the block.
func (a *arena) bytes(handle uint64, n int) []byte {
	slab := a.slabs[handle>>slabBits]
	off := int(handle & slabMask)
	return slab[off : off+n : off+n]
}
