package fate

import (
	"reflect"
	"testing"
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

func toks(toks ...token) *tokset {
	ts := &tokset{}
	for _, tok := range toks {
		ts.Add(tok)
	}
	return ts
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
		expected *tokset
	}{
		{[]string{"foo", "Foo", "bar", "baz"}, "FOO", toks(0, 1)},
	}

	for ti, tt := range tests {
		d := newSyndict(DefaultStemmer)

		for _, str := range tt.strs {
			d.ID(str)
		}

		res := d.Syns(tt.query)
		if !reflect.DeepEqual(res, tt.expected.Tokens()) {
			t.Errorf("[%d] Get(%q) => %d, want %d", ti, tt.query, res, tt.expected)
		}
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
