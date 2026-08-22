package fate

import (
	"strings"
	"sync"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// Stemmer normalizes a string to its stem.
type Stemmer interface {
	Stem(string) string
}

// DefaultStemmer makes reply inputs insensitive to case, accents, and
// punctuation.
var DefaultStemmer = &cleaner{
	pool: sync.Pool{
		New: func() interface{} {
			return transform.Chain(norm.NFD, runes.Remove(runes.Predicate(isNonWord)), norm.NFC)
		},
	},
}

type cleaner struct {
	pool sync.Pool
}

func (c *cleaner) Stem(s string) string {
	// Most words in most corpora are already plain lowercase ASCII,
	// for which the whole pipeline below -- ToLower, NFD, mark and
	// punctuation removal, NFC -- is the identity. Skip it.
	if isLowerASCII(s) {
		return s
	}

	tran := c.pool.Get().(transform.Transformer)
	tran.Reset()
	ret, _, err := transform.String(tran, strings.ToLower(s))
	c.pool.Put(tran)
	if err != nil {
		return s
	}
	return ret
}

// isLowerASCII reports whether s consists entirely of ASCII lowercase
// letters and digits, characters that Stem's transform chain passes
// through unchanged.
func isLowerASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if ('a' > c || c > 'z') && ('0' > c || c > '9') {
			return false
		}
	}
	return true
}

// isNonWord returns strippable Unicode characters: non-spacing marks
// and other punctuation.
func isNonWord(r rune) bool {
	return unicode.In(r, unicode.Mn, unicode.P)
}
