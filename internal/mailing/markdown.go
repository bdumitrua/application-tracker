package mailing

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// maxDepth bounds the nesting of Markdown; deeper markers stay as they are written.
	maxDepth = 16
	// maxLink is the longest address of a link in bytes.
	maxLink = 2048
	fence   = "```"
)

var (
	quotePrefix = regexp.MustCompile("(?m)^> ?")
	bareURL     = regexp.MustCompile("https?://[^\\s\\[\\]()<>\"`]+")
	markers     = []struct{ sign, entity string }{
		{"**", Bold}, {"__", Underline}, {"~~", Strikethrough}, {"||", Spoiler}, {"*", Italic},
	}
)

// scanner reads a text from its start to its end. It remembers what the rest of the text does not have, so no part of it is
// searched again at each marker.
type scanner struct {
	source string
	depth  int
	// lineEnd is where the current line ends.
	lineEnd int
	// unpaired holds the end of the line where a marker has no pair any more.
	unpaired map[string]int
	// bracket is the next "]" of the line, or where the search for it ended; brokenLink is one that no address follows.
	bracket, brokenLink int
	hasNoFence          bool
	// urls are the addresses that stand in the text as they are.
	urls [][]int
}

// markdown reads the dialect of the mailings; a marker without its pair stays in the text.
func (b *builder) markdown(source string, depth int) {
	if depth >= maxDepth {
		b.append(source)
		return
	}
	s := &scanner{source: source, depth: depth + 1, lineEnd: -1, unpaired: map[string]int{}, brokenLink: -1, urls: bareURL.FindAllStringIndex(source, -1)}
	plain := 0
	for i := 0; i < len(source); {
		length, render := s.construct(b, i)
		if length == 0 {
			i++
			continue
		}
		b.append(source[plain:i])
		render()
		i += length
		plain = i
	}
	b.append(source[plain:])
}

// construct finds what starts at a place of the source: its length there, 0 when nothing does, and how it is written.
func (s *scanner) construct(b *builder, at int) (int, func()) {
	if at > s.lineEnd {
		s.lineEnd = s.endOfLine(at)
	}
	rest := s.source[at:]
	if at == 0 || s.source[at-1] == '\n' {
		if length, language, content := s.codeBlock(at); length > 0 {
			return length, func() { b.wrap(Entity{Type: Pre, Language: language}, func() { b.append(content) }) }
		}
		if found := quoteAt(rest); found != "" {
			return len(found), func() {
				b.wrap(Entity{Type: Blockquote}, func() { b.markdown(quotePrefix.ReplaceAllString(found, ""), s.depth) })
			}
		}
	}
	switch s.source[at] {
	case '`':
		// The search ends at the next mark, so it does not repeat itself
		length := strings.IndexAny(rest[1:], "`\r\n")
		if length <= 0 || rest[1+length] != '`' {
			return 0, nil
		}
		return length + 2, func() { b.wrap(Entity{Type: Code}, func() { b.append(rest[1 : 1+length]) }) }
	case '[':
		text, url := s.link(at)
		if url == "" {
			return 0, nil
		}
		return len(text) + len(url) + len("[]()"), func() { b.wrap(Entity{Type: TextLink, URL: url}, func() { b.markdown(text, s.depth) }) }
	}
	for _, marker := range markers {
		if !strings.HasPrefix(rest, marker.sign) {
			continue
		}
		start := at + len(marker.sign)
		end := s.closing(start, marker.sign)
		if end == 0 {
			return 0, nil
		}
		return end + len(marker.sign) - at, func() {
			b.wrap(Entity{Type: marker.entity}, func() { b.markdown(s.source[start:end], s.depth) })
		}
	}
	return 0, nil
}

func (s *scanner) endOfLine(at int) int {
	if length := strings.IndexByte(s.source[at:], '\n'); length >= 0 {
		return at + length
	}
	return len(s.source)
}

// codeBlock reads the block that starts with a line; its length is 0 when there is none. The line end after it is not a part
// of it.
func (s *scanner) codeBlock(at int) (length int, language, content string) {
	header, isFence := strings.CutPrefix(s.source[at:s.lineEnd], fence)
	header = strings.TrimSuffix(header, "\r")
	if !isFence || s.hasNoFence || s.lineEnd == len(s.source) || strings.ContainsAny(header, "`\r") {
		return 0, "", ""
	}
	for start := s.lineEnd + 1; start < len(s.source); {
		end := s.endOfLine(start)
		if strings.TrimSuffix(s.source[start:end], "\r") == fence {
			return start + len(fence) - at, strings.TrimSpace(header), strings.TrimRight(s.source[s.lineEnd+1:start], "\r\n")
		}
		start = end + 1
	}
	s.hasNoFence = true
	return 0, "", ""
}

// quoteAt returns the lines with ">" that a text starts with.
func quoteAt(text string) string {
	end := 0
	for next := 0; strings.HasPrefix(text[next:], ">"); {
		length := strings.IndexAny(text[next:], "\r\n")
		if length < 0 {
			return text
		}
		end = next + length
		next = end + 1
		if strings.HasPrefix(text[end:], "\r\n") {
			next++
		} else if text[end] == '\r' {
			break
		}
	}
	return text[:end]
}

// link reads "[text](address)"; the address is empty when there is none.
func (s *scanner) link(at int) (text, url string) {
	if at >= s.bracket {
		s.bracket = s.lineEnd
		if length := strings.IndexAny(s.source[at:s.lineEnd], "]\r"); length >= 0 {
			s.bracket = at + length
		}
	}
	if s.bracket == at+1 || s.bracket == s.brokenLink {
		return "", ""
	}
	address, isLink := strings.CutPrefix(s.source[s.bracket:s.lineEnd], "](")
	if isLink {
		url = addressOf(address)
	}
	if url == "" {
		s.brokenLink = s.bracket
	}
	return s.source[at+1 : s.bracket], url
}

// addressOf reads an address up to its closing bracket. Brackets inside it go in pairs, as in the addresses of Wikipedia; when
// they do not, it ends at the first closing one.
func addressOf(text string) string {
	first, depth := 0, 0
	for i := 0; i < min(len(text), maxLink+1); i++ {
		switch text[i] {
		case ' ', '\t', '\r', '\f':
			return text[:first]
		case '(':
			depth++
		case ')':
			if depth == 0 {
				return text[:i]
			}
			depth--
			if first == 0 {
				first = i
			}
		}
	}
	return text[:first]
}

// closing is where the pair of a marker stands in the rest of its line, 0 when it has none. There is something between them.
func (s *scanner) closing(start int, sign string) int {
	if end, isKnown := s.unpaired[sign]; isKnown && end == s.lineEnd {
		return 0
	}
	if sign == "__" && s.isInURL(start-len(sign)) {
		return 0
	}
	line := s.source[:s.lineEnd]
	for i := start + 1; i < len(line); i++ {
		if !strings.HasPrefix(line[i:], sign) {
			continue
		}
		if sign == "*" {
			// A star next to another one is a part of a bold marker
			run := len(line[i:]) - len(strings.TrimLeft(line[i:], "*"))
			if run == 1 {
				return i
			}
			i += run - 1
			continue
		}
		// Of "***" the last two close the outer marker
		for strings.HasPrefix(line[i+1:], sign) {
			i++
		}
		if sign != "__" || !s.isInURL(i) {
			return i
		}
	}
	s.unpaired[sign] = s.lineEnd
	return 0
}

// isInURL tells whether the underscores at a place belong to an address in the text. Those at its end are a marker.
func (s *scanner) isInURL(at int) bool {
	index := sort.Search(len(s.urls), func(i int) bool { return s.urls[i][1] > at })
	if index == len(s.urls) || at < s.urls[index][0] {
		return false
	}
	after := at + len("__")
	next, _ := utf8.DecodeRuneInString(s.source[after:max(after, s.urls[index][1])])
	return unicode.IsLetter(next) || unicode.IsDigit(next)
}
