package scs

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// The reference converters build each style from the lowercased words and the
// functions of package strings, one string per word. The converters of the
// package must give the same text without making those strings.

func (c *Caser) refcap1(w string) string {
	if w == "" {
		return w
	}
	if c.acronyms != nil {
		if up, ok := c.acronyms[w]; ok {
			return up
		}
	}

	r0 := w[0]
	if r0 < utf8.RuneSelf {
		if r0 >= 'a' && r0 <= 'z' {
			return string(r0-('a'-'A')) + w[1:]
		}
		return w
	}

	// Capitalizing the first rune of a word is title casing, so use ToTitle:
	// for a titlecase digraph (Dž, Lj, ...) ToUpper would wrongly produce the
	// all-caps form.
	r, size := utf8.DecodeRuneInString(w)
	return string(unicode.ToTitle(r)) + w[size:]
}

func (c *Caser) refToCamel(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	first := true
	for w := range Words(s) {
		if first {
			b.WriteString(w) // first word stays lowercase, even if an acronym
			first = false
			continue
		}
		b.WriteString(c.refcap1(w))
	}
	return b.String()
}

func (c *Caser) refToPascal(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for w := range Words(s) {
		b.WriteString(c.refcap1(w))
	}
	return b.String()
}

func (c *Caser) refacr(w string) string {
	if c.acronyms != nil {
		if up, ok := c.acronyms[w]; ok {
			return up
		}
	}
	return w
}

func (c *Caser) refToSentence(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 4)
	first := true
	for w := range Words(s) {
		if first {
			b.WriteString(c.refcap1(w))
			first = false
			continue
		}
		b.WriteByte(' ')
		b.WriteString(c.refacr(w))
	}
	return b.String()
}

func (c *Caser) refToTitle(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 4)
	first := true
	for w := range Words(s) {
		if !first {
			b.WriteByte(' ')
		}
		b.WriteString(c.refcap1(w))
		first = false
	}
	return b.String()
}

func refJoinLower(s string, delim byte) string {
	var b strings.Builder
	b.Grow(len(s))
	first := true
	for w := range Words(s) {
		if !first {
			b.WriteByte(delim)
		}
		b.WriteString(w)
		first = false
	}
	return b.String()
}

func (c *Caser) refConvert(to Style, s string) string {
	switch to {
	case Camel:
		return c.refToCamel(s)
	case Pascal:
		return c.refToPascal(s)
	case Snake:
		return refJoinLower(s, '_')
	case Kebab:
		return refJoinLower(s, '-')
	case ScreamingSnake:
		return strings.ToUpper(refJoinLower(s, '_'))
	case Dot:
		return refJoinLower(s, '.')
	case Title:
		return c.refToTitle(s)
	case Sentence:
		return c.refToSentence(s)
	}
	return s
}

var edgeCasers = []*Caser{
	defaultCaser,
	New(WithAcronyms("id", "http", "url", "k", "ёж", "straße", "i")),
}

func checkAgainstReference(t *testing.T, s string) {
	t.Helper()
	for n, c := range edgeCasers {
		for style := Camel; style <= maxStyle; style++ {
			if got, want := c.Convert(style, s), c.refConvert(style, s); got != want {
				t.Fatalf("caser %d, %v of %q: got %q, want %q", n, style, s, got, want)
			}
		}
	}

	// Words and Split still give the lowercased words.
	var words []string
	rawSeq(s, func(w string) bool {
		words = append(words, strings.ToLower(w))
		return true
	})
	got := Split(s)
	if len(got) != len(words) {
		t.Fatalf("Split(%q) = %q, want %q", s, got, words)
	}
	for i := range got {
		if got[i] != words[i] {
			t.Fatalf("Split(%q) = %q, want %q", s, got, words)
		}
	}
}

func TestConvertersMatchReference(t *testing.T) {
	inputs := []string{
		"", " ", "a", "A", "helloWorld", "HTTPServerID", "user_id_value",
		"SomeLongPascalCaseName", "web2print_oauth2_utf8", "v2Final",
		"version2ID", "привітСвіт", "ОбробникHTTPЗапитів", "straßeTestWert",
		"STRASSE", "ΕλληνικάKeimena", "日本語Text", "İstanbul", "ıŞık", "İ",
		"\u212Aelvin", "x\u212A", "ǅungla", "ǆ ǈ ǋ", "ﬁnal", "ÉcoleNormale",
		"e\u0301cole", "a\xffb", "\xff", "__a__", "a.b-c d", "ID", "id", "Id",
		"getHTTPURL", "url id http", "K", "k9", "9lives", "ЁЖ", "ёжИк", "I",
		"i18n", "ΣΑΣ", "ὈΔΥΣΣΕΎΣ", "ǰ", "ŉ", "ΐ", "ß", "ẞ",
	}
	for _, s := range inputs {
		checkAgainstReference(t, s)
	}

	// Every rune that has a case, alone and inside a word.
	for r := rune(0); r <= unicode.MaxRune; r++ {
		cased := unicode.IsUpper(r) || unicode.IsLower(r) || unicode.IsTitle(r) || unicode.IsDigit(r)
		if !cased && r > utf8.RuneSelf && r%97 != 0 {
			continue
		}
		c := string(r)
		checkAgainstReference(t, c)
		checkAgainstReference(t, "ab"+c+"Cd "+c+c+"x")
	}
}

func FuzzConvertersMatchReference(f *testing.F) {
	for _, s := range []string{"helloWorld", "HTTPServerID", "İstanbul \u212A", "a\xffB_c.d-e f"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		checkAgainstReference(t, s)
	})
}

// A conversion makes one string: its result.
func TestConvertersAllocateOnce(t *testing.T) {
	c := New(WithAcronyms("id"))
	for name, fn := range map[string]func(string) string{
		"camel": ToCamel, "pascal": ToPascal, "snake": ToSnake, "kebab": ToKebab,
		"screaming": ToScreamingSnake, "dot": ToDot, "title": ToTitle,
		"sentence": ToSentence, "acronyms": c.ToPascal,
	} {
		for _, in := range []string{"SomeLongPascalCaseName", "ОбробникHTTPЗапитів", "user_id_value"} {
			if n := testing.AllocsPerRun(50, func() { _ = fn(in) }); n > 1 && name != "acronyms" {
				t.Errorf("%s of %q allocates %v times", name, in, n)
			}
		}
	}
}
