package fate

// dict stores 1-grams, mapping between strings and an integer id.
type dict struct {
	words []string
	ids   map[string]token
}

func newDict() *dict {
	return &dict{ids: make(map[string]token)}
}

func (d *dict) CheckID(w string) (token, bool) {
	tok, ok := d.ids[w]
	return tok, ok
}

func (d *dict) ID(w string) token {
	if id, ok := d.ids[w]; ok {
		return id
	}

	id := token(len(d.words))
	d.words = append(d.words, w)
	d.ids[w] = id
	return id
}

func (d *dict) Word(tok token) string {
	return d.words[tok]
}

// syndict maintains lists of token synonyms.
//
// Like the n-gram maps, syns holds its sets in the map by value: a
// tokset is 16 pointer-free bytes, so one word's synonyms cost a map
// slot rather than a pointer, a struct, and a slice of their own. The
// token buffers of sets too big to fit inline live in the syndict's
// own arena.
type syndict struct {
	d *dict

	syns    map[string]tokset
	arena   *arena
	stemmer Stemmer
}

func (s *syndict) CheckID(word string) (token, bool) {
	tok, ok := s.d.CheckID(word)
	return tok, ok
}

func (s *syndict) ID(word string) token {
	if tok, ok := s.d.CheckID(word); ok {
		return tok
	}

	tok := s.d.ID(word)

	key := s.stemmer.Stem(word)
	if key != "" {
		// The set is a copy, so the insert only takes effect
		// once it goes back into the map. tok is fresh from the
		// dict, so it is never already present.
		set := s.syns[key]
		set.Add(s.arena, tok)
		s.syns[key] = set
	}

	return tok
}

func (s *syndict) Len() int {
	return len(s.d.words)
}

// Syns returns the tokens whose words stem the same as word, in sorted
// order. It allocates; the reply path uses AppendSyns instead.
func (s *syndict) Syns(word string) []token {
	key := s.stemmer.Stem(word)
	set := s.syns[key]
	return set.Tokens(s.arena)
}

// AppendSyns appends the tokens whose words stem the same as word to
// dst, in unspecified order, without allocating beyond dst's growth.
func (s *syndict) AppendSyns(dst []token, word string) []token {
	key := s.stemmer.Stem(word)
	set := s.syns[key]
	return set.AppendTo(s.arena, dst)
}

func (s *syndict) Word(tok token) string {
	return s.d.Word(tok)
}

func newSyndict(s Stemmer) *syndict {
	return &syndict{
		d:       newDict(),
		syns:    make(map[string]tokset),
		arena:   &arena{},
		stemmer: s,
	}
}
