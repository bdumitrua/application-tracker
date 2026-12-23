package mailing

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/net/html"

	"github.com/bdumitrua/application-tracker-go/internal/httpx"
)

// Format is the markup a text is written in.
type Format string

// The formats of a text.
const (
	Plain    Format = "plain"
	Markdown Format = "markdown"
	HTML     Format = "html"
)

var formats = []Format{Plain, Markdown, HTML}

// The types of entities, named as in the Bot API.
const (
	Bold          = "bold"
	Italic        = "italic"
	Underline     = "underline"
	Strikethrough = "strikethrough"
	Code          = "code"
	Pre           = "pre"
	TextLink      = "text_link"
	Blockquote    = "blockquote"
	Spoiler       = "spoiler"
)

// Entity is a formatted part of a text; its place is counted in UTF-16 units, as Telegram and browsers do.
type Entity struct {
	Type     string `json:"type"`
	Offset   int    `json:"offset"`
	Length   int    `json:"length"`
	URL      string `json:"url,omitempty"`
	Language string `json:"language,omitempty"`
}

// Preview is a text without its markup, as Telegram shows it.
type Preview struct {
	Text          string   `json:"text"`
	Entities      []Entity `json:"entities"`
	VisibleLength int      `json:"visible_length"`
}

// Parse turns a text with markup into what Telegram shows. An HTML tag that Telegram does not know is a refusal.
func Parse(format Format, source string) (*Preview, error) {
	b := &builder{entities: []Entity{}}
	switch format {
	case Markdown:
		b.markdown(source, 0)
	case HTML:
		if err := b.html(source); err != nil {
			return nil, err
		}
	default:
		b.append(source)
	}
	text := b.text.String()
	entities := slices.DeleteFunc(b.entities, func(one Entity) bool { return one.Length == 0 })
	return &Preview{Text: text, Entities: entities, VisibleLength: utf8.RuneCountInString(text)}, nil
}

type builder struct {
	text     strings.Builder
	offset   int
	entities []Entity
}

func (b *builder) append(text string) {
	b.text.WriteString(text)
	for _, symbol := range text {
		b.offset += utf16.RuneLen(symbol)
	}
}

// open starts an entity and returns its index for close: an outer entity comes before those inside it.
func (b *builder) open(entity Entity) int {
	entity.Offset = b.offset
	b.entities = append(b.entities, entity)
	return len(b.entities) - 1
}

func (b *builder) close(index int) { b.entities[index].Length = b.offset - b.entities[index].Offset }

func (b *builder) wrap(entity Entity, content func()) {
	index := b.open(entity)
	content()
	b.close(index)
}

// maxDepth bounds the nesting of Markdown; deeper markers stay as they are written.
const maxDepth = 16

var (
	codeBlock   = regexp.MustCompile("^```([^\r\n`]*)\r?\n(?s:(.*?))(?m:^)```(\r?\n|\r?$)")
	quote       = regexp.MustCompile("^>[^\r\n]*(?:\r?\n>[^\r\n]*)*")
	quotePrefix = regexp.MustCompile("(?m)^> ?")
	codeSpan    = regexp.MustCompile("^`([^\r\n`]+)`")
	linkText    = regexp.MustCompile(`^\[([^\]\r\n]+)\]\(([^\s)]+)\)`)
	markers     = []struct{ sign, entity string }{
		{"**", Bold}, {"__", Underline}, {"~~", Strikethrough}, {"||", Spoiler}, {"*", Italic},
	}
)

// markdown reads the dialect of the mailings; a marker without its pair stays in the text.
func (b *builder) markdown(source string, depth int) {
	plain := 0
	for i := 0; i < len(source); {
		length, render := 0, func() {}
		if depth < maxDepth {
			length, render = b.construct(source, i, depth+1)
		}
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
func (b *builder) construct(source string, at, depth int) (int, func()) {
	rest := source[at:]
	if at == 0 || source[at-1] == '\n' {
		if found := codeBlock.FindStringSubmatch(rest); found != nil {
			block := Entity{Type: Pre, Language: strings.TrimSpace(found[1])}
			return len(found[0]) - len(found[3]), func() {
				b.wrap(block, func() { b.append(strings.TrimRight(found[2], "\r\n")) })
			}
		}
		if found := quote.FindString(rest); found != "" {
			return len(found), func() {
				b.wrap(Entity{Type: Blockquote}, func() { b.markdown(quotePrefix.ReplaceAllString(found, ""), depth) })
			}
		}
	}
	if found := codeSpan.FindStringSubmatch(rest); found != nil {
		return len(found[0]), func() { b.wrap(Entity{Type: Code}, func() { b.append(found[1]) }) }
	}
	if found := linkText.FindStringSubmatch(rest); found != nil {
		return len(found[0]), func() { b.wrap(Entity{Type: TextLink, URL: found[2]}, func() { b.markdown(found[1], depth) }) }
	}
	for _, marker := range markers {
		if !strings.HasPrefix(rest, marker.sign) {
			continue
		}
		size := len(marker.sign)
		length := closing(rest[size:], marker.sign)
		if length == 0 {
			return 0, nil
		}
		return size + length + size, func() {
			b.wrap(Entity{Type: marker.entity}, func() { b.markdown(rest[size:size+length], depth) })
		}
	}
	return 0, nil
}

// closing is where the pair of a marker stands in the rest of its line, 0 when it has none.
func closing(text, sign string) int {
	line, _, _ := strings.Cut(text, "\n")
	for i := 1; i < len(line); i++ {
		if !strings.HasPrefix(line[i:], sign) {
			continue
		}
		if sign != "*" {
			// Of "***" the last two close the outer marker
			for strings.HasPrefix(line[i+1:], sign) {
				i++
			}
			return i
		}
		// A star next to another one is a part of a bold marker
		run := len(line[i:]) - len(strings.TrimLeft(line[i:], "*"))
		if run == 1 {
			return i
		}
		i += run - 1
	}
	return 0
}

var htmlEntities = map[string]string{
	"b": Bold, "strong": Bold, "i": Italic, "em": Italic, "u": Underline, "ins": Underline, "s": Strikethrough,
	"strike": Strikethrough, "del": Strikethrough, "code": Code, "pre": Pre, "a": TextLink, "blockquote": Blockquote,
	"tg-spoiler": Spoiler, "span": Spoiler,
}

type openTag struct {
	name string
	// entity is its index, or -1 for a tag inside code: nothing is formatted there.
	entity int
}

func (b *builder) html(source string) error {
	var stack []openTag
	leave := func(depth int) {
		for i := len(stack) - 1; i >= depth; i-- {
			if stack[i].entity >= 0 {
				b.close(stack[i].entity)
			}
		}
		stack = stack[:depth]
	}
	tokens := html.NewTokenizer(strings.NewReader(source))
	for {
		kind := tokens.Next()
		if kind == html.ErrorToken {
			// The end; a tag cut off there is only text
			b.append(string(tokens.Raw()))
			leave(0)
			return nil
		}
		token := tokens.Token()
		if kind == html.TextToken {
			b.append(token.Data)
			continue
		}
		if kind != html.StartTagToken && kind != html.EndTagToken && kind != html.SelfClosingTagToken {
			continue
		}
		entity, isKnown := htmlEntities[token.Data]
		if !isKnown || (token.Data == "span" && kind != html.EndTagToken && attribute(token, "class") != "tg-spoiler") {
			return httpx.Refuse("text", "Тег <"+token.Data+"> Telegram не поддерживает")
		}
		switch kind {
		case html.StartTagToken:
			stack = append(stack, openTag{token.Data, b.openHTML(stack, entity, token)})
		case html.EndTagToken:
			for i := len(stack) - 1; i >= 0; i-- {
				if stack[i].name == token.Data {
					leave(i)
					break
				}
			}
		}
	}
}

// openHTML starts the entity of a tag. Inside code only the language of a code block means anything.
func (b *builder) openHTML(stack []openTag, entity string, token html.Token) int {
	for _, outer := range stack {
		if outer.name != "pre" && outer.name != "code" {
			continue
		}
		language, isNamed := strings.CutPrefix(attribute(token, "class"), "language-")
		if outer.name == "pre" && outer.entity >= 0 && token.Data == "code" && isNamed {
			b.entities[outer.entity].Language = language
		}
		return -1
	}
	link := attribute(token, "href")
	if entity == TextLink && link == "" {
		return -1
	}
	if entity != TextLink {
		link = ""
	}
	return b.open(Entity{Type: entity, URL: link})
}

func attribute(token html.Token, name string) string {
	for _, one := range token.Attr {
		if one.Key == name {
			return one.Val
		}
	}
	return ""
}
