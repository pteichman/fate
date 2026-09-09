package fate

// edgeSet stores an empty set or a singleton directly. Sets with two or
// more tokens are tagged indexes into an edgeStore.
type edgeSet uint32

const (
	edgeSetIndirect = edgeSet(1 << 31)
	edgeChunkBits   = 12
	edgeChunkSize   = 1 << edgeChunkBits
	edgeChunkMask   = edgeChunkSize - 1
)

func singletonEdge(tok token) edgeSet {
	return edgeSet(tok) + 1
}

func indirectEdge(index uint32) edgeSet {
	return edgeSetIndirect | edgeSet(index+1)
}

func (e edgeSet) indirect() bool {
	return e&edgeSetIndirect != 0
}

func (e edgeSet) token() token {
	return token(e - 1)
}

func (e edgeSet) index() uint32 {
	return uint32(e&^edgeSetIndirect) - 1
}

// edgeStore holds only sets that have more than one member. Fixed-size
// chunks keep indexes and pointers stable without one allocation per set.
type edgeStore struct {
	chunks [][]tokset
	n      uint32
}

func (s *edgeStore) get(index uint32) *tokset {
	return &s.chunks[index>>edgeChunkBits][index&edgeChunkMask]
}

func (s *edgeStore) newSet(a *arena, tok0, tok1 token) edgeSet {
	index := s.n
	if index&edgeChunkMask == 0 {
		s.chunks = append(s.chunks, make([]tokset, edgeChunkSize))
	}
	s.n++

	set := s.get(index)
	set.Add(a, tok0)
	set.Add(a, tok1)
	return indirectEdge(index)
}

// Add inserts tok and reports whether it was already present.
func (e *edgeSet) Add(a *arena, store *edgeStore, tok token) bool {
	if tok > maxToken {
		panic("token value exceeds maximum supported (0xFFFFFF)")
	}

	switch {
	case *e == 0:
		*e = singletonEdge(tok)
		return false
	case !e.indirect():
		if e.token() == tok {
			return true
		}
		*e = store.newSet(a, e.token(), tok)
		return false
	default:
		return store.get(e.index()).Add(a, tok)
	}
}

func (e edgeSet) Len(store *edgeStore) int {
	switch {
	case e == 0:
		return 0
	case !e.indirect():
		return 1
	default:
		return store.get(e.index()).Len()
	}
}

func (e edgeSet) Index(a *arena, store *edgeStore, i int) token {
	if !e.indirect() {
		if e == 0 || i != 0 {
			panic("edgeSet index out of range")
		}
		return e.token()
	}
	return store.get(e.index()).Index(a, i)
}

func (e edgeSet) Choice(a *arena, store *edgeStore, r *prng) token {
	return e.Index(a, store, r.Intn(e.Len(store)))
}

func (e edgeSet) Tokens(a *arena, store *edgeStore) []token {
	switch {
	case e == 0:
		return nil
	case !e.indirect():
		return []token{e.token()}
	default:
		return store.get(e.index()).Tokens(a)
	}
}

// bigrams is dense because token IDs are contiguous. Most entries are
// singletons, represented directly in four bytes.
type bigrams struct {
	edges edgeSetSlice
	sets  edgeStore
}

type edgeSetSlice []edgeSet

func (b *bigrams) Observe(a *arena, tok0 token, tok1 token) {
	for len(b.edges) <= int(tok0) {
		b.edges = append(b.edges, 0)
	}

	edge := &b.edges[tok0]
	if edge.Len(&b.sets) == 0 {
		statTokenLearned.Add(1)
	}
	edge.Add(a, &b.sets, tok1)
}

// Fwd returns the tokens that have followed tok.
func (b *bigrams) Fwd(tok token) tokview {
	if int(tok) >= len(b.edges) {
		return tokview{}
	}
	return tokview{edge: b.edges[tok], store: &b.sets}
}

type fwdrev struct {
	fwd edgeSet
	rev edgeSet
}

// trigrams keeps its compact, pointer-free contexts in the map. The
// common singleton/singleton context is eight bytes; only branching
// contexts consume toksets in the chunked side store.
type trigrams struct {
	contexts map[bigram]fwdrev
	sets     edgeStore
}

func newTrigrams() trigrams {
	return trigrams{contexts: make(map[bigram]fwdrev)}
}

func (t *trigrams) Observe(a *arena, tok0, tok1, tok2, tok3 token) (had2 bool) {
	ctx := bigram{tok1, tok2}

	chain, had2 := t.contexts[ctx]
	if !had2 {
		statBigramLearned.Add(1)
	}

	had3 := chain.fwd.Add(a, &t.sets, tok3)
	if !had3 {
		statTrigramLearned.Add(1)
	}

	had0 := chain.rev.Add(a, &t.sets, tok0)

	if !had3 || !had0 {
		t.contexts[ctx] = chain
	}

	return had2
}

// Fwd returns the tokens that have followed ctx.
func (t *trigrams) Fwd(ctx bigram) tokview {
	return tokview{edge: t.contexts[ctx].fwd, store: &t.sets}
}

// Rev returns the tokens that have preceded ctx.
func (t *trigrams) Rev(ctx bigram) tokview {
	return tokview{edge: t.contexts[ctx].rev, store: &t.sets}
}

// tokview is a read-only view of an edgeSet.
type tokview struct {
	edge  edgeSet
	store *edgeStore
}

func (v tokview) Len() int {
	if v.store == nil {
		return 0
	}
	return v.edge.Len(v.store)
}

func (v tokview) Index(a *arena, i int) token {
	if v.store == nil {
		panic("tokview index out of range")
	}
	return v.edge.Index(a, v.store, i)
}

func (v tokview) Choice(a *arena, r *prng) token {
	if v.store == nil {
		panic("cannot choose from empty tokview")
	}
	return v.edge.Choice(a, v.store, r)
}

func (v tokview) Tokens(a *arena) []token {
	if v.store == nil {
		return nil
	}
	return v.edge.Tokens(a, v.store)
}
