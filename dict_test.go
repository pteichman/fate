package fate

import (
	"reflect"
	"testing"
	"unsafe"
)

func TestDict_ID(t *testing.T) {
	var tests = []struct {
		strs     []string
		q        string
		expected token
	}{
		{[]string{}, "foo", 0},
		{[]string{"foo"}, "foo", 0},
		{[]string{"foo"}, "bar", 1},
	}

	for ti, tt := range tests {
		d := newDict()
		for _, str := range tt.strs {
			d.ID(str)
		}

		res := d.ID(tt.q)
		if res != tt.expected {
			t.Errorf("[%d] Id(%q) => %d, want %d", ti, tt.q, res, tt.expected)
		}
	}
}

func TestDict_CheckID(t *testing.T) {
	d := newDict()

	// Unknown word should return false.
	_, ok := d.CheckID("unknown")
	if ok {
		t.Error("CheckID(unknown) should return false")
	}

	// Known word should return its token.
	d.ID("hello")
	tok, ok := d.CheckID("hello")
	if !ok {
		t.Error("CheckID(hello) should return true after ID()")
	}
	if tok != 0 {
		t.Errorf("CheckID(hello) => %d, want 0", tok)
	}
}

func TestDict_Word(t *testing.T) {
	d := newDict()
	d.ID("foo")
	d.ID("bar")

	if d.Word(0) != "foo" {
		t.Errorf("Word(0) => %q, want %q", d.Word(0), "foo")
	}
	if d.Word(1) != "bar" {
		t.Errorf("Word(1) => %q, want %q", d.Word(1), "bar")
	}
}

func TestDict_Syndict(t *testing.T) {
	var tests = []struct {
		strs     []string
		query    string
		expected []token
	}{
		{[]string{"foo", "Foo", "bar", "baz"}, "FOO", []token{0, 1}},
	}

	for ti, tt := range tests {
		d := newSyndict(DefaultStemmer)

		for _, str := range tt.strs {
			d.ID(str)
		}

		res := d.Syns(tt.query)
		if !reflect.DeepEqual(res, tt.expected) {
			t.Errorf("[%d] Get(%q) => %d, want %d", ti, tt.query, res, tt.expected)
		}
	}
}

func TestSyndict_LazyIdentityStem(t *testing.T) {
	d := newSyndict(DefaultStemmer)
	tok := d.ID("hello")

	if len(d.syns) != 0 {
		t.Fatalf("one identity stem created %d synonym groups, want 0", len(d.syns))
	}
	if got := d.Syns("HELLO"); !reflect.DeepEqual(got, []token{tok}) {
		t.Errorf("Syns(HELLO) => %v, want [%d]", got, tok)
	}

	other := d.ID("Hello")
	if len(d.syns) != 1 {
		t.Fatalf("synonym collision created %d groups, want 1", len(d.syns))
	}
	if got := d.Syns("HELLO"); !reflect.DeepEqual(got, []token{tok, other}) {
		t.Errorf("Syns(HELLO) => %v, want [%d %d]", got, tok, other)
	}
}

func TestDict_ClonesWords(t *testing.T) {
	input := "hello and the rest of a much longer input"
	word := input[:len("hello")]

	d := newDict()
	tok := d.ID(word)
	stored := d.Word(tok)

	inputData := (*reflect.StringHeader)(unsafe.Pointer(&input)).Data
	storedData := (*reflect.StringHeader)(unsafe.Pointer(&stored)).Data
	if storedData == inputData {
		t.Error("dictionary word shares its backing storage with the input")
	}
}

type suffixStemmer struct{}

func (suffixStemmer) Stem(s string) string {
	if len(s) > 0 && s[len(s)-1] == 's' {
		return s[:len(s)-1]
	}
	return s
}

func TestSyndict_NonIdempotentStemmer(t *testing.T) {
	d := newSyndict(suffixStemmer{})
	cats := d.ID("cats")
	catss := d.ID("catss")

	if got := d.Syns("catss"); !reflect.DeepEqual(got, []token{catss}) {
		t.Errorf("Syns(catss) => %v, want [%d]", got, catss)
	}
	if got := d.Syns("cats"); !reflect.DeepEqual(got, []token{cats}) {
		t.Errorf("Syns(cats) => %v, want [%d]", got, cats)
	}
}

func TestSyndict_SynsUnknown(t *testing.T) {
	d := newSyndict(DefaultStemmer)
	d.ID("hello")

	// Querying syns for a word with no matching stem should return nil.
	res := d.Syns("zzzzz")
	if res != nil {
		t.Errorf("Syns(unknown) => %v, want nil", res)
	}
}

func TestSyndict_Len(t *testing.T) {
	d := newSyndict(DefaultStemmer)
	if d.Len() != 0 {
		t.Errorf("empty syndict Len() => %d, want 0", d.Len())
	}

	d.ID("foo")
	d.ID("bar")
	if d.Len() != 2 {
		t.Errorf("syndict Len() => %d, want 2", d.Len())
	}

	// Adding same word again shouldn't increase len.
	d.ID("foo")
	if d.Len() != 2 {
		t.Errorf("syndict Len() after dup => %d, want 2", d.Len())
	}
}

func TestSyndict_Word(t *testing.T) {
	d := newSyndict(DefaultStemmer)
	d.ID("hello")
	d.ID("world")

	if d.Word(0) != "hello" {
		t.Errorf("Word(0) => %q, want %q", d.Word(0), "hello")
	}
	if d.Word(1) != "world" {
		t.Errorf("Word(1) => %q, want %q", d.Word(1), "world")
	}
}
