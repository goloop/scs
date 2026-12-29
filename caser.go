package scs

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Caser is a reusable, immutable converter configuration. The package-level
// functions (ToCamel, ToSnake, ...) use a zero-configuration Caser that always
// renders Title-cased words; build a custom one with New when you need extra
// behavior such as preserved initialisms.
//
// A Caser is safe for concurrent use by multiple goroutines: it is never
// mutated after New returns.
type Caser struct {
	// acronyms maps a lowercased word to its preferred all-caps rendering.
	// nil means "no initialisms", the canonical default.
	acronyms map[string]string
}

// Option configures a Caser. Options are applied by New in order.
type Option func(*Caser)

// WithAcronyms makes the Caser render the given words as all-caps initialisms
// in the camelCase, PascalCase and Title styles, matching the Go convention of
// writing "ID", "URL" or "HTTP" instead of "Id", "Url" or "Http". Matching is
// case-insensitive on word boundaries detected by the tokenizer.
//
//	c := scs.New(scs.WithAcronyms("ID", "URL", "HTTP"))
//	c.ToPascal("user_id_url") // "UserIDURL"
//	c.ToCamel("http_server")  // "httpServer"  (first word stays lowercase)
//
// Initialisms are an opt-in convenience, not the default, because adjacent
// all-caps acronyms cannot always be split back apart: "HTTPAPI" is ambiguous
// between [HTTP, API] and other partitions. The zero-configuration Caser keeps
// Title casing, which always round-trips.
func WithAcronyms(words ...string) Option {
	return func(c *Caser) {
		for _, w := range words {
			key := strings.ToLower(strings.TrimSpace(w))
			if key == "" {
				continue
			}
			if c.acronyms == nil { // allocate only once a real key appears
				c.acronyms = make(map[string]string, len(words))
			}
			c.acronyms[key] = strings.ToUpper(key)
		}
	}
}

// New returns a Caser configured by the given options. With no options it is
// equivalent to the package-level functions.
func New(opts ...Option) *Caser {
	c := &Caser{}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// defaultCaser backs the package-level functions. It has no initialisms.
var defaultCaser = &Caser{}

// writeCapital writes the word w with its first letter capitalized and the
// rest in lower case, whatever the case of w. A Caser with initialisms writes
// a word of its set in upper case instead.
func (c *Caser) writeCapital(b *strings.Builder, w string) {
	if c.acronyms != nil {
		w = normalize(w)
		if up, ok := c.acronyms[w]; ok {
			b.WriteString(up)
			return
		}
	}

	writeCapital(b, w)
}

// writeWord writes the word w in lower case, or in upper case when it is one
// of the Caser's initialisms. It is used for the trailing words of Sentence
// case, which stay lowercase except for acronyms.
func (c *Caser) writeWord(b *strings.Builder, w string) {
	if c.acronyms != nil {
		w = normalize(w)
		if up, ok := c.acronyms[w]; ok {
			b.WriteString(up)
			return
		}
	}

	writeLower(b, w)
}

// writeLower writes w in lower case. The result is strings.ToLower(w), with
// no string made on the way: an identifier is mostly ASCII, and its bytes go
// straight to the builder.
func writeLower(b *strings.Builder, w string) {
	for i := 0; i < len(w); i++ {
		c := w[i]
		if c >= utf8.RuneSelf {
			for _, r := range w[i:] {
				b.WriteRune(unicode.ToLower(r))
			}
			return
		}
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		b.WriteByte(c)
	}
}

// writeUpper writes w as the upper case of its lower case, which is what
// SCREAMING_SNAKE_CASE is: strings.ToUpper(strings.ToLower(w)).
func writeUpper(b *strings.Builder, w string) {
	for i := 0; i < len(w); i++ {
		c := w[i]
		if c >= utf8.RuneSelf {
			for _, r := range w[i:] {
				b.WriteRune(unicode.ToUpper(unicode.ToLower(r)))
			}
			return
		}
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		b.WriteByte(c)
	}
}

// writeCapital writes w with its first letter in title case and the rest in
// lower case.
func writeCapital(b *strings.Builder, w string) {
	if w == "" {
		return
	}

	r, size := rune(w[0]), 1
	if r >= utf8.RuneSelf {
		r, size = utf8.DecodeRuneInString(w)
		r = unicode.ToLower(r) // may land in ASCII: the Kelvin sign is 'k'
	}

	switch {
	case r >= utf8.RuneSelf:
		b.WriteRune(unicode.ToTitle(r))
	case r >= 'a' && r <= 'z':
		b.WriteByte(byte(r) - ('a' - 'A'))
	default:
		b.WriteByte(byte(r))
	}

	writeLower(b, w[size:])
}

// ToCamel renders s as camelCase.
func (c *Caser) ToCamel(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	sc := scanner{s: s}
	if w, ok := sc.next(); ok {
		writeLower(&b, w) // first word stays lowercase, even if an acronym
	}
	for w, ok := sc.next(); ok; w, ok = sc.next() {
		c.writeCapital(&b, w)
	}
	return b.String()
}

// ToPascal renders s as PascalCase.
func (c *Caser) ToPascal(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	sc := scanner{s: s}
	for w, ok := sc.next(); ok; w, ok = sc.next() {
		c.writeCapital(&b, w)
	}
	return b.String()
}

// ToSentence renders s as Sentence case: the first word is capitalized, the
// rest stay lowercase (initialisms excepted), joined by single spaces.
func (c *Caser) ToSentence(s string) string {
	var b strings.Builder
	b.Grow(grown(len(s)))
	sc := scanner{s: s}
	if w, ok := sc.next(); ok {
		c.writeCapital(&b, w)
	}
	for w, ok := sc.next(); ok; w, ok = sc.next() {
		b.WriteByte(' ')
		c.writeWord(&b, w)
	}
	return b.String()
}

// ToTitle renders s as Title Case (capitalized words joined by spaces).
func (c *Caser) ToTitle(s string) string {
	var b strings.Builder
	b.Grow(grown(len(s)))
	sc := scanner{s: s}
	if w, ok := sc.next(); ok {
		c.writeCapital(&b, w)
	}
	for w, ok := sc.next(); ok; w, ok = sc.next() {
		b.WriteByte(' ')
		c.writeCapital(&b, w)
	}
	return b.String()
}

// ToSnake renders s as snake_case.
func (c *Caser) ToSnake(s string) string { return joinLower(s, '_') }

// ToKebab renders s as kebab-case.
func (c *Caser) ToKebab(s string) string { return joinLower(s, '-') }

// ToDot renders s as dot.case.
func (c *Caser) ToDot(s string) string { return joinLower(s, '.') }

// ToScreamingSnake renders s as SCREAMING_SNAKE_CASE.
func (c *Caser) ToScreamingSnake(s string) string {
	var b strings.Builder
	b.Grow(grown(len(s)))
	sc := scanner{s: s}
	if w, ok := sc.next(); ok {
		writeUpper(&b, w)
	}
	for w, ok := sc.next(); ok; w, ok = sc.next() {
		b.WriteByte('_')
		writeUpper(&b, w)
	}
	return b.String()
}

// Convert renders s in the requested style. An Unknown or out-of-range style
// returns s unchanged, so Convert is always total.
func (c *Caser) Convert(to Style, s string) string {
	switch to {
	case Camel:
		return c.ToCamel(s)
	case Pascal:
		return c.ToPascal(s)
	case Snake:
		return c.ToSnake(s)
	case Kebab:
		return c.ToKebab(s)
	case ScreamingSnake:
		return c.ToScreamingSnake(s)
	case Dot:
		return c.ToDot(s)
	case Title:
		return c.ToTitle(s)
	case Sentence:
		return c.ToSentence(s)
	default:
		return s
	}
}

// joinLower joins the words of s, in lower case, with the delimiter. The
// lowercase separated styles do not depend on the acronym set, so this is a
// free function shared by every Caser.
func joinLower(s string, delim byte) string {
	var b strings.Builder
	b.Grow(grown(len(s)))
	sc := scanner{s: s}
	if w, ok := sc.next(); ok {
		writeLower(&b, w)
	}
	for w, ok := sc.next(); ok; w, ok = sc.next() {
		b.WriteByte(delim)
		writeLower(&b, w)
	}
	return b.String()
}

// grown is the room to set aside for a style that puts a delimiter between
// words: a word of camelCase is seldom shorter than four letters, so a
// quarter more than the input holds the result in one allocation.
func grown(n int) int {
	return n + n/4 + 2
}
