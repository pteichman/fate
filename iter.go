package fate

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// words splits a string into words using unicode.IsSpace.
type words struct {
	str  string
	word string
}

func newWords(str string) *words {
	return &words{
		str: strings.TrimFunc(str, unicode.IsSpace),
	}
}

func (w *words) Next() bool {
	s := w.str

	fieldStart := -1
	fieldEnd := len(s)

	for i := 0; i < len(s); {
		space, size := isSpaceAt(s, i)
		if space {
			if fieldStart >= 0 {
				fieldEnd = i
				break
			}
		} else if fieldStart == -1 {
			fieldStart = i
		}
		i += size
	}

	if fieldStart == -1 {
		return false
	}

	// have a word from s[fieldStart:fieldEnd]
	w.word = s[fieldStart:fieldEnd]
	w.str = s[fieldEnd:]

	return true
}

func (w *words) Word() string {
	return w.word
}

// isSpaceAt reports whether the character at s[i] is a space, and how
// many bytes it occupies. Text is overwhelmingly ASCII, for which the
// space check is a pair of byte comparisons; only multibyte runes take
// the unicode tables.
func isSpaceAt(s string, i int) (space bool, size int) {
	if c := s[i]; c < utf8.RuneSelf {
		return c == ' ' || '\t' <= c && c <= '\r', 1
	}

	r, size := utf8.DecodeRuneInString(s[i:])
	return unicode.IsSpace(r), size
}
