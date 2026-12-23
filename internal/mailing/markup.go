package mailing

import (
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

var htmlEntities = map[string]string{
	"b": Bold, "strong": Bold, "i": Italic, "em": Italic, "u": Underline, "ins": Underline, "s": Strikethrough,
	"strike": Strikethrough, "del": Strikethrough, "code": Code, "pre": Pre, "a": TextLink, "blockquote": Blockquote,
	"tg-spoiler": Spoiler, "span": Spoiler,
}

type openTag struct {
	name string
	// entity is its index, or -1 for a tag inside code: nothing is formatted there.
	entity int
	// code is the outermost tag of code around the content, nil when there is none.
	code *openTag
}

func (b *builder) html(source string) error {
	var stack []*openTag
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
			tag := &openTag{name: token.Data}
			if len(stack) > 0 {
				tag.code = stack[len(stack)-1].code
			}
			tag.entity = b.openHTML(tag.code, entity, token)
			if tag.code == nil && (tag.name == "pre" || tag.name == "code") {
				tag.code = tag
			}
			stack = append(stack, tag)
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
func (b *builder) openHTML(code *openTag, entity string, token html.Token) int {
	if code != nil {
		language, isNamed := strings.CutPrefix(attribute(token, "class"), "language-")
		if code.name == "pre" && token.Data == "code" && isNamed {
			b.entities[code.entity].Language = language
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
