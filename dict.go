package fate

import "strings"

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

func (d *dict) intern(w string) (token, bool) {
	if id, ok := d.ids[w]; ok {
		return id, false
	}

	id := token(len(d.words))
	word := cloneString(w)
	d.words = append(d.words, word)
	d.ids[word] = id
	return id, true
}

func cloneString(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	b.WriteString(s)
	return b.String()
}

func (d *dict) ID(w string) token {
	id, _ := d.intern(w)
	return id
}

func (d *dict) Word(tok token) string {
	return d.words[tok]
}

// syndict maintains lists of token synonyms.
//
// Synonym groups are created only for non-identity stems or actual
// collisions. Their sets live in the map by value, and token buffers
// too big to fit inline live in the syndict's own arena.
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
	tok, fresh := s.d.intern(word)
	if !fresh {
		return tok
	}

	// Stem the canonical copy held by the dictionary, not the
	// substring supplied by Learn, so synonym keys cannot retain
	// the caller's entire input string.
	word = s.d.Word(tok)
	key := s.stemmer.Stem(word)
	if key == "" {
		return tok
	}

	set, ok := s.syns[key]
	if !ok {
		if canonical, found := s.canonicalStem(key); found {
			// Identity stems are already represented by the main
			// dictionary. Materialize a synonym set only when a
			// second spelling joins that stem.
			if canonical == tok {
				return tok
			}
			set.Add(s.arena, canonical)
		} else if key == word {
			return tok
		}
	}

	// The set is a copy, so the insert only takes effect once it
	// goes back into the map. tok is fresh from the dict, so it is
	// never already present.
	set.Add(s.arena, tok)
	s.syns[key] = set

	return tok
}

func (s *syndict) Len() int {
	return len(s.d.words)
}

// Syns returns the tokens whose words stem the same as word, in sorted
// order. It allocates; the reply path uses AppendSyns instead.
func (s *syndict) Syns(word string) []token {
	key := s.stemmer.Stem(word)
	if key == "" {
		return nil
	}
	if set, ok := s.syns[key]; ok {
		return set.Tokens(s.arena)
	}
	if tok, ok := s.canonicalStem(key); ok {
		return []token{tok}
	}
	return nil
}

// AppendSyns appends the tokens whose words stem the same as word to
// dst, in unspecified order, without allocating beyond dst's growth.
func (s *syndict) AppendSyns(dst []token, word string) []token {
	key := s.stemmer.Stem(word)
	if key == "" {
		return dst
	}
	if set, ok := s.syns[key]; ok {
		return set.AppendTo(s.arena, dst)
	}
	if tok, ok := s.canonicalStem(key); ok {
		return append(dst, tok)
	}
	return dst
}

func (s *syndict) canonicalStem(key string) (token, bool) {
	tok, ok := s.d.CheckID(key)
	if !ok || s.stemmer.Stem(s.d.Word(tok)) != key {
		return 0, false
	}
	return tok, true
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
