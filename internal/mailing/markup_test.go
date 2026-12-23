package mailing_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/bdumitrua/application-tracker-go/internal/mailing"
)

// marks prints entities as "type offset+length attribute".
func marks(entities []mailing.Entity) []string {
	printed := []string{}
	for _, one := range entities {
		printed = append(printed, strings.TrimSpace(fmt.Sprintf("%s %d+%d %s", one.Type, one.Offset, one.Length, one.URL+one.Language)))
	}
	return printed
}

func TestMAIL_4_MarkupBecomesTextAndEntities(t *testing.T) {
	tests := map[string]struct {
		format mailing.Format
		source string
		text   string
		want   []string
	}{
		"plain keeps the markers": {mailing.Plain, "**x** <b>", "**x** <b>", nil},
		"every markdown construct": {
			mailing.Markdown, "**B** *I* __U__ ~~S~~ `C` [L](https://example.org) ||X||\n> Q\n```php\nP\n```", "B I U S C L X\nQ\nP",
			[]string{
				"bold 0+1", "italic 2+1", "underline 4+1", "strikethrough 6+1", "code 8+1", "text_link 10+1 https://example.org",
				"spoiler 12+1", "blockquote 14+1", "pre 16+1 php",
			},
		},
		"offsets count UTF-16 units":          {mailing.Markdown, "🙂 **x** *", "🙂 x *", []string{"bold 3+1"}},
		"nested markers":                      {mailing.Markdown, "*a **b** c*", "a b c", []string{"italic 0+5", "bold 2+1"}},
		"three stars are bold and italic":     {mailing.Markdown, "***x***", "x", []string{"bold 0+1", "italic 0+1"}},
		"nothing is formatted inside code":    {mailing.Markdown, "`**x**`", "**x**", []string{"code 0+5"}},
		"a quote joins its lines":             {mailing.Markdown, "a\n> b\n>**c**\nd", "a\nb\nc\nd", []string{"blockquote 2+3", "bold 4+1"}},
		"unclosed markers stay":               {mailing.Markdown, "**a __b `c [d](e", "**a __b `c [d](e", nil},
		"a marker does not cross a line":      {mailing.Markdown, "**a\nb**", "**a\nb**", nil},
		"an unclosed code block stays":        {mailing.Markdown, "```go\nx", "```go\nx", nil},
		"a sign that is not a quote":          {mailing.Markdown, "a > b", "a > b", nil},
		"windows line ends":                   {mailing.Markdown, "```\r\nx\r\n```\r\ny", "x\r\ny", []string{"pre 0+1"}},
		"a star with spaces is not a marker":  {mailing.Markdown, "2 ** 3", "2 ** 3", nil},
		"html entities and a sign below":      {mailing.HTML, "a &amp; b &lt; c < d", "a & b < c < d", nil},
		"html code block with a language":     {mailing.HTML, `<pre><code class="language-go">x</code></pre>`, "x", []string{"pre 0+1 go"}},
		"html spoilers":                       {mailing.HTML, `<tg-spoiler>a</tg-spoiler><span class="tg-spoiler">b</span>`, "ab", []string{"spoiler 0+1", "spoiler 1+1"}},
		"html tags closed in the wrong order": {mailing.HTML, "<b>a<i>b</b>c</i>", "abc", []string{"bold 0+2", "italic 1+1"}},
		"html tags left open":                 {mailing.HTML, "<b>a", "a", []string{"bold 0+1"}},
		"html empty tags leave nothing":       {mailing.HTML, "a<b></b>", "a", nil},
		"every html tag": {
			mailing.HTML,
			`<strong>B</strong><em>I</em><ins>U</ins><del>S</del><strike>S</strike><code>C</code><a href="https://example.org">L</a>` +
				`<blockquote>Q</blockquote>`,
			"BIUSSCLQ",
			[]string{
				"bold 0+1", "italic 1+1", "underline 2+1", "strikethrough 3+1", "strikethrough 4+1", "code 5+1",
				"text_link 6+1 https://example.org", "blockquote 7+1",
			},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := mailing.Parse(test.format, test.source)
			if err != nil {
				t.Fatal(err)
			}
			if got.Text != test.text || !slices.Equal(marks(got.Entities), append([]string{}, test.want...)) {
				t.Fatalf("parsed = %q %q, want %q %q", got.Text, marks(got.Entities), test.text, test.want)
			}
		})
	}
}

func TestMAIL_5_AnUnsupportedTagIsNamed(t *testing.T) {
	for source, tag := range map[string]string{
		"<table>hi</table>": "table", "a<br>b": "br", "a</p>": "p", "<span>x</span>": "span", "<pre><div>x</div></pre>": "div",
	} {
		_, err := mailing.Parse(mailing.HTML, source)
		if want := "Тег <" + tag + "> Telegram не поддерживает"; err == nil || err.Error() != want {
			t.Errorf("%s: error = %v, want %s", source, err, want)
		}
	}
}
