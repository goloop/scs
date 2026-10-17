package scs

import "testing"

var splitResult []string

func BenchmarkSplitUnicodeWords(b *testing.B) {
	for i := 0; i < b.N; i++ {
		splitResult = Split("ПРИВІТ_світе_ДовгийІдентифікатор")
	}
}
