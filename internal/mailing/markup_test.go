package mailing_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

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
		"offsets count UTF-16 units":         {mailing.Markdown, "🙂 **x** *", "🙂 x *", []string{"bold 3+1"}},
		"nested markers":                     {mailing.Markdown, "*a **b** c*", "a b c", []string{"italic 0+5", "bold 2+1"}},
		"three stars are bold and italic":    {mailing.Markdown, "***x***", "x", []string{"bold 0+1", "italic 0+1"}},
		"nothing is formatted inside code":   {mailing.Markdown, "`**x**`", "**x**", []string{"code 0+5"}},
		"a quote joins its lines":            {mailing.Markdown, "a\n> b\n>**c**\nd", "a\nb\nc\nd", []string{"blockquote 2+3", "bold 4+1"}},
		"unclosed markers stay":              {mailing.Markdown, "**a __b `c [d](e", "**a __b `c [d](e", nil},
		"a marker does not cross a line":     {mailing.Markdown, "**a\nb**", "**a\nb**", nil},
		"an unclosed code block stays":       {mailing.Markdown, "```go\nx", "```go\nx", nil},
		"a sign that is not a quote":         {mailing.Markdown, "a > b", "a > b", nil},
		"windows line ends":                  {mailing.Markdown, "```\r\nx\r\n```\r\ny", "x\r\ny", []string{"pre 0+1"}},
		"a star with spaces is not a marker": {mailing.Markdown, "2 ** 3", "2 ** 3", nil},
		"a link with brackets in its address": {
			mailing.Markdown, "([Go](https://example.org/Go_(язык)))", "(Go)", []string{"text_link 1+2 https://example.org/Go_(язык)"},
		},
		"a link with an open bracket in its address": {mailing.Markdown, "[a](https://example.org/(b) c", "a c", []string{"text_link 0+1 https://example.org/(b"}},
		"an address keeps its underscores": {
			mailing.Markdown, "https://example.org/a__b__c __d__", "https://example.org/a__b__c d", []string{"underline 28+1"},
		},
		"an underlined address": {
			mailing.Markdown, "__https://example.org/a__b__ c", "https://example.org/a__b c", []string{"underline 0+24"},
		},
		"signs after a link":                        {mailing.Markdown, "[a](https://example.org)__b__", "ab", []string{"text_link 0+1 https://example.org", "underline 1+1"}},
		"a marker without a pair, then one":         {mailing.Markdown, "a __b\n__c__ **d\n**e**", "a __b\nc **d\ne", []string{"underline 6+1", "bold 12+1"}},
		"a code block after an unclosed quote mark": {mailing.Markdown, "```\n`\n```\n> a\n\n> b", "`\na\n\nb", []string{"pre 0+1", "blockquote 2+1", "blockquote 5+1"}},
		"html entities and a sign below":            {mailing.HTML, "a &amp; b &lt; c < d", "a & b < c < d", nil},
		"html code block with a language":           {mailing.HTML, `<pre><code class="language-go">x</code></pre>`, "x", []string{"pre 0+1 go"}},
		"html spoilers":                             {mailing.HTML, `<tg-spoiler>a</tg-spoiler><span class="tg-spoiler">b</span>`, "ab", []string{"spoiler 0+1", "spoiler 1+1"}},
		"html tags closed in the wrong order":       {mailing.HTML, "<b>a<i>b</b>c</i>", "abc", []string{"bold 0+2", "italic 1+1"}},
		"html tags left open":                       {mailing.HTML, "<b>a", "a", []string{"bold 0+1"}},
		"html empty tags leave nothing":             {mailing.HTML, "a<b></b>", "a", nil},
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

// Work on a text of a request must not grow with the square of its length. The time is compared with that of a text ten
// times shorter, so the test does not depend on the machine.
func TestMAIL_4_MarkupIsReadInOnePass(t *testing.T) {
	read := func(format mailing.Format, unit string, length int) time.Duration {
		source, best := strings.Repeat(unit, length/len(unit)), time.Hour
		for range 5 {
			began := time.Now()
			_, _ = mailing.Parse(format, source)
			best = min(best, time.Since(began))
		}
		return best
	}
	for format, units := range map[mailing.Format][]string{
		mailing.Markdown: {"[", "`", "`a ", "**a", "*", "> ", "|", "[a](", "[a](b", "```\n", "```a\n", "a **b** *", "__x", "> a\n\n", "https://a__"},
		mailing.HTML:     {"<b>", "</b>", "<", "&"},
	} {
		for _, unit := range units {
			short, long := read(format, unit, 6_000), read(format, unit, 60_000)
			if long > 40*short+20*time.Millisecond {
				t.Errorf("%q: %s for 6000 characters, %s for 60000", unit, short, long)
			}
		}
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
