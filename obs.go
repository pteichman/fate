package fate

// bigrams holds each token's follower set in the map by value, for the
// same reason trigrams holds fwdrev by value: a tokset is 16 pointer-free
// bytes, so storing it inline is cheaper than a pointer to its own
// allocation and leaves the buckets with nothing for the collector to
// trace.
type bigrams map[token]tokset

func (b bigrams) Observe(a *arena, tok0 token, tok1 token) {
	ctx, ok := b[tok0]
	if !ok {
		stats.Add("TokenLearned", 1)
	}
	ctx.Add(a, tok1)

	// ctx is a copy, so the updated set only takes effect once it
	// goes back into the map.
	b[tok0] = ctx
}

// Fwd returns the tokens that have followed tok.
func (b bigrams) Fwd(tok token) tokview {
	return tokview{b[tok]}
}

type fwdrev struct {
	fwd tokset
	rev tokset
}

// trigrams holds fwdrev by value rather than by pointer. At 32 bytes a
// context is small enough that storing it in the map costs less than a
// pointer plus its own allocation would, and it saves the collector one
// object per context -- close to two million of them on a book-sized
// corpus.
//
// The cost is that map elements are not addressable, so a context has
// to be read out, updated, and written back rather than mutated where
// it sits. See tokview for what that means on the reading side.
type trigrams map[bigram]fwdrev

func (t trigrams) Observe(a *arena, tok0, tok1, tok2, tok3 token) (had2 bool) {
	ctx := bigram{tok1, tok2}

	chain, had2 := t[ctx]
	if !had2 {
		stats.Add("BigramLearned", 1)
	}

	if !chain.fwd.Add(a, tok3) {
		stats.Add("TrigramLearned", 1)
	}

	chain.rev.Add(a, tok0)

	// chain is a copy, so the updated counts only take effect once
	// it goes back into the map.
	t[ctx] = chain

	return had2
}

// Fwd returns the tokens that have followed ctx.
func (t trigrams) Fwd(ctx bigram) tokview {
	return tokview{t[ctx].fwd}
}

// Rev returns the tokens that have preceded ctx.
func (t trigrams) Rev(ctx bigram) tokview {
	return tokview{t[ctx].rev}
}

// tokview is a read-only view of a tokset.
//
// Because contexts live in the map by value, Fwd and Rev can only hand
// back a copy. Copies are safe to read -- a tokset holds no interior
// pointer, so a copy behaves exactly like the original. They are not
// safe to write: a copy of a spilled set shares the original's arena
// block, so an Add through the copy would write into that block while
// the original's count stayed behind, and a resize would hand a block
// the original still uses back to the free list.
//
// Exposing only the reading half of tokset makes that mistake
// impossible to write rather than merely documented.
type tokview struct {
	set tokset
}

func (v tokview) Len() int { return v.set.Len() }

func (v tokview) Index(a *arena, i int) token { return v.set.Index(a, i) }

func (v tokview) Choice(a *arena, r intn) token { return v.set.Choice(a, r) }

func (v tokview) Tokens(a *arena) []token { return v.set.Tokens(a) }
