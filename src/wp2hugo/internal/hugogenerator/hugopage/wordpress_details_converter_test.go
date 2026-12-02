package hugopage

import (
	"testing"
)

func TestDetailsConversion(t *testing.T) {
	t.Parallel()
	// Test case name -> (input HTML, expected Markdown)
	testCases := map[string]struct {
		html     string
		expected string
	}{
		"Gutenberg Details block": {
			html: `<!-- wp:details -->
<details class="wp-block-details"><summary>What is Hugo?</summary><!-- wp:paragraph {"placeholder":"Type / to add a hidden block"} -->
<p>A <strong>static</strong> site generator.</p>
<!-- /wp:paragraph -->

<!-- wp:list -->
<ul class="wp-block-list"><li>fast</li><li>simple</li></ul>
<!-- /wp:list --></details>
<!-- /wp:details -->
<p>After</p>`,
			expected: "{{< details summary=\"What is Hugo?\" >}}\nA **static** site generator.\n\n- fast\n- simple\n{{< /details >}}\n\nAfter",
		},
		"open by default and name": {
			html:     `<details class="wp-block-details" name="faq" open><summary>Question</summary><p>Answer</p></details>`,
			expected: "{{< details summary=\"Question\" name=\"faq\" open=true >}}\nAnswer\n{{< /details >}}",
		},
		"formatting and links in the summary": {
			html:     `<details><summary>See <em>the</em> <a href="https://example.com/docs/">docs</a> and <code>a\b</code></summary><p>Text</p></details>`,
			expected: "{{< details summary=\"See _the_ [docs](/docs/) and `a\\b`\" >}}\nText\n{{< /details >}}",
		},
		"quotes in the summary": {
			html:     `<details><summary>Say "hi" &amp; wave</summary><p>Text</p></details>`,
			expected: "{{< details summary=`Say \"hi\" & wave` >}}\nText\n{{< /details >}}",
		},
		"summary ending with a backslash": {
			html:     `<details><summary>Path C:\</summary><p>Text</p></details>`,
			expected: "{{< details summary=`Path C:\\` >}}\nText\n{{< /details >}}",
		},
		"quotes and code in the summary": {
			html:     `<details><summary>Run <code>echo "hi"</code></summary><p>Text</p></details>`,
			expected: "{{< details summary=`Run echo \"hi\"` >}}\nText\n{{< /details >}}",
		},
		"line breaks in the summary": {
			html:     "<details><summary>Line one<br>line two\nline three</summary><p>Text</p></details>",
			expected: "{{< details summary=\"Line one line two line three\" >}}\nText\n{{< /details >}}",
		},
		"no summary": {
			html:     `<details><p>Text</p></details>`,
			expected: "{{< details >}}\nText\n{{< /details >}}",
		},
		"nested details": {
			html:     `<details><summary>Outer</summary><p>a</p><details><summary>Inner</summary><p>b</p></details></details>`,
			expected: "{{< details summary=\"Outer\" >}}\na\n\n{{< details summary=\"Inner\" >}}\nb\n{{< /details >}}\n{{< /details >}}",
		},
		"details in a list item": {
			html:     `<ul><li>Item<details><summary>Summary</summary><p>Text</p></details></li></ul>`,
			expected: "- Item\n\n  {{< details summary=\"Summary\" >}}\n  Text\n  {{< /details >}}",
		},
		"code block in details": {
			html:     "<details><summary>Code</summary><pre><code>a\n\n  b</code></pre></details>",
			expected: "{{< details summary=\"Code\" >}}\n```\na\n\n  b\n```\n{{< /details >}}",
		},
		"details in a table cell is not converted": {
			html:     `<table><tr><th>H</th></tr><tr><td><details><summary>Summary</summary><p>Text</p></details></td></tr></table>`,
			expected: "| H |\n| --- |\n| Summary<br>Text |",
		},
		"summary outside of details is kept": {
			html:     `<p>A <summary>stray</summary> summary</p>`,
			expected: "A\n\nstray summary",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			testMarkdownExtractor(t, tc.html, tc.expected)
		})
	}
}
