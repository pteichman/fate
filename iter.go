package fate

import (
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
		str: str,
	}
}

func (w *words) Next() bool {
	s := w.str
	start := 0

	// Skip leading whitespace. Keep the ASCII path inline because it
	// accounts for nearly all input in the Learn hot path.
	for start < len(s) {
		c := s[start]
		if c < utf8.RuneSelf {
			if c != ' ' && (c < '\t' || c > '\r') {
				break
			}
			start++
			continue
		}

		r, size := utf8.DecodeRuneInString(s[start:])
		if !unicode.IsSpace(r) {
			break
		}
		start += size
	}

	if start == len(s) {
		w.str = ""
		return false
	}

	for i := start; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			if c == ' ' || '\t' <= c && c <= '\r' {
				w.word = s[start:i]
				w.str = s[i+1:]
				return true
			}
			i++
			continue
		}

		r, size := utf8.DecodeRuneInString(s[i:])
		if unicode.IsSpace(r) {
			w.word = s[start:i]
			w.str = s[i+size:]
			return true
		}
		i += size
	}

	w.word = s[start:]
	w.str = ""

	return true
}

func (w *words) Word() string {
	return w.word
}
