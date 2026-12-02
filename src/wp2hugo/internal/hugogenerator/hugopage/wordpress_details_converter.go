package hugopage

import (
	"fmt"
	"strings"

	md "github.com/JohannesKaufmann/html-to-markdown"
	"github.com/PuerkitoBio/goquery"
	"github.com/rs/zerolog/log"
)

// convertDetailsToShortcode converts <details> elements, e.g. the Gutenberg Details block, to Hugo's built-in
// "details" shortcode (Hugo v0.140.0 or later). Without this rule, the summary and the content are flattened into
// ordinary paragraphs, and the collapsible section is lost.
//
// Example input:
//
//	<details class="wp-block-details"><summary>Question</summary><p>Answer</p></details>
//
// Output:
//
//	{{< details summary="Question" >}}
//	Answer
//	{{< /details >}}
//
// Ref: https://gohugo.io/shortcodes/details/
func convertDetailsToShortcode() md.Plugin {
	return func(c *md.Converter) []md.Rule {
		return []md.Rule{
			{
				// The summary is passed as a parameter of the shortcode by the "details" rule below
				Filter: []string{"summary"},
				Replacement: func(content string, selec *goquery.Selection, opt *md.Options) *string {
					if !isDetailsSummary(selec) {
						// Same as the default rule. Returning nil would drop the element.
						return &content
					}
					text := ""
					return &text
				},
			},
			{
				Filter: []string{"details"},
				Replacement: func(content string, selec *goquery.Selection, opt *md.Options) *string {
					if !isConvertedToShortcode(selec) {
						// Same as the default rule. Returning nil would drop the element.
						return &content
					}

					params := ""
					if summary := selec.ChildrenFiltered("summary").First(); summary.Length() > 0 {
						if text := getDetailsSummary(c, summary); text != "" {
							params += " summary=" + text
						}
					}
					if name := strings.TrimSpace(selec.AttrOr("name", "")); name != "" && !strings.ContainsAny(name, "\"\\") {
						params += ` name="` + name + `"`
					}
					if _, open := selec.Attr("open"); open {
						params += " open=true"
					}
					log.Debug().
						Str("params", params).
						Msg("Details element found")
					text := fmt.Sprintf("\n\n{{< details%s >}}\n%s\n{{< /details >}}\n\n", params, strings.TrimSpace(content))
					return &text
				},
			},
		}
	}
}

// isConvertedToShortcode reports whether the <details> element is converted to the shortcode.
// A Markdown table cell can't contain the multi-line shortcode, so <details> in a table is left to the default rules.
func isConvertedToShortcode(details *goquery.Selection) bool {
	return details.ParentsFiltered("td, th").Length() == 0
}

// isDetailsSummary reports whether selec is the summary of a <details> element (its first <summary> child),
// which is converted to the shortcode
func isDetailsSummary(selec *goquery.Selection) bool {
	parent := selec.Parent()
	return goquery.NodeName(parent) == "details" && isConvertedToShortcode(parent) &&
		parent.ChildrenFiltered("summary").First().IsSelection(selec)
}

// getDetailsSummary returns the summary as a shortcode parameter value, or an empty string if it is empty.
// Hugo renders the value as Markdown, so formatting like bold text and code is kept.
func getDetailsSummary(c *md.Converter, summary *goquery.Selection) string {
	text := c.Convert(summary)
	// A shortcode parameter can't span multiple lines
	text = strings.ReplaceAll(text, _doubleSpaceWithNewline, " ")
	text = strings.Join(strings.Fields(text), " ")
	if text == "" {
		return ""
	}

	// Hugo does not support all characters in parameter values:
	// - In a quoted value, `\"` is an escaped quote, but then Hugo removes every backslash of the value.
	//   A backslash before a backtick is an error. Other backslashes are kept as they are.
	// - A raw string literal (`...`) can contain any character except a backtick.
	// Ref: https://github.com/gohugoio/hugo/blob/v0.170.1/parser/pageparser/pagelexer_shortcode.go
	switch {
	case !strings.Contains(text, `"`) && !strings.Contains(text, "\\`") && !strings.HasSuffix(text, `\`):
		return `"` + text + `"`
	case !strings.Contains(text, "`"):
		return "`" + text + "`"
	default:
		// Rare: a backtick and a quote or a backslash. Drop the backticks, so code is shown as normal text.
		return "`" + strings.ReplaceAll(text, "`", "") + "`"
	}
}
