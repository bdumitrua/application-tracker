package search

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/kljensen/snowball/english"
	"github.com/kljensen/snowball/russian"
	"golang.org/x/text/unicode/norm"
)

// The marks around a match in a highlight; the interface turns them into markup.
const (
	markStart = "\u0001"
	markEnd   = "\u0002"
)

// fragmentLength is the length of one highlight of a long text in characters; lead is how much of it goes before the
// first match.
const (
	fragmentLength = 160
	lead           = 40
)

// token is one word of a text: where it is and how it is compared.
type token struct {
	start, end int
	word       string
}

// tokens splits a text into words of letters and digits, the same way the index does.
func tokens(text string) []token {
	var found []token
	start := -1
	for i, char := range text {
		inWord := unicode.IsLetter(char) || unicode.IsNumber(char)
		if inWord && start < 0 {
			start = i
		}
		if !inWord && start >= 0 {
			found = append(found, token{start, i, normal(text[start:i])})
			start = -1
		}
	}
	if start >= 0 {
		found = append(found, token{start, len(text), normal(text[start:])})
	}
	return found
}

func normal(word string) string {
	return strings.ReplaceAll(strings.ToLower(word), "ё", "е")
}

// stemmer reduces words to their stem and remembers them: texts repeat the same words.
type stemmer map[string]string

func (s stemmer) stem(word string) string {
	stem, ok := s[word]
	if !ok {
		if first, _ := utf8.DecodeRuneInString(word); unicode.Is(unicode.Cyrillic, first) {
			stem = russian.Stem(word, true)
		} else {
			stem = english.Stem(word, true)
		}
		s[word] = stem
	}
	return stem
}

// query is what a user looks for: every word in any form, the last one also as the beginning of a word.
type query struct {
	words, stems []string
}

func (s stemmer) query(text string) *query {
	found := &query{}
	for _, one := range tokens(norm.NFC.String(text)) {
		found.words, found.stems = append(found.words, one.word), append(found.stems, s.stem(one.word))
	}
	if len(found.words) == 0 {
		return nil
	}
	return found
}

func (q *query) prefix() string { return q.words[len(q.words)-1] }

// match is the query in the language of FTS5. The words hold letters and digits only, so quotes are enough. A word is
// compared with the stems too and the other way round: the stemmer cuts «опыт» to «оп», but «опыта» to «опыт».
func (q *query) match() string {
	parts := make([]string, len(q.words))
	for i, word := range q.words {
		parts[i] = `{words stems} : ("` + word + `" OR "` + q.stems[i] + `")`
	}
	last := len(parts) - 1
	parts[last] = `(` + parts[last] + ` OR words : "` + q.prefix() + `" *)`
	return strings.Join(parts, " AND ")
}

// matches returns the words of a text the query is found by.
func (s stemmer) matches(q *query, text string) []token {
	var found []token
	for _, one := range tokens(text) {
		stem := s.stem(one.word)
		if strings.HasPrefix(one.word, q.prefix()) || slices.Contains(q.stems, stem) || slices.Contains(q.stems, one.word) ||
			slices.Contains(q.words, stem) || slices.Contains(q.words, one.word) {
			found = append(found, one)
		}
	}
	return found
}

// highlight returns the fragments of the texts of one field that have a match: whole texts when limit is 0, otherwise at
// most limit fragments.
func (s stemmer) highlight(q *query, texts []string, limit int) []string {
	var fragments []string
	for _, text := range texts {
		hits := s.matches(q, text)
		for len(hits) > 0 && (limit == 0 || len(fragments) < limit) {
			start, end := 0, len(text)
			if limit > 0 {
				start, end = window(text, hits[0])
			}
			var fragment strings.Builder
			at := start
			for len(hits) > 0 && hits[0].end <= end {
				fragment.WriteString(text[at:hits[0].start] + markStart + text[hits[0].start:hits[0].end] + markEnd)
				at, hits = hits[0].end, hits[1:]
			}
			fragments = append(fragments, strings.TrimSpace(fragment.String()+text[at:end]))
		}
	}
	return fragments
}

// window picks the part of a text around a match, cut between words. It always holds the match.
func window(text string, hit token) (start, end int) {
	start = hit.start
	for range lead {
		_, size := utf8.DecodeLastRuneInString(text[:start])
		start -= size
	}
	if start > 0 {
		if space := strings.IndexFunc(text[start:hit.start], unicode.IsSpace); space >= 0 {
			start += space
		} else {
			start = hit.start
		}
	}
	end = start
	for range fragmentLength {
		_, size := utf8.DecodeRuneInString(text[end:])
		end += size
	}
	if end < hit.end {
		return start, hit.end
	}
	if end < len(text) {
		if space := strings.LastIndexFunc(text[hit.end:end], unicode.IsSpace); space >= 0 {
			end = hit.end + space
		}
	}
	return start, end
}
