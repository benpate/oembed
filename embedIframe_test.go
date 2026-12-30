package oembed

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestExtractIframe_SoleElement verifies that an iframe is extracted only when it is
// the only content in the document.
func TestExtractIframe_SoleElement(t *testing.T) {

	const iframe = `<iframe src="https://x.example/v"></iframe>`

	test := func(name string, markup string, expected bool) {
		t.Run(name, func(t *testing.T) {
			_, ok := extractIframe(markup)
			require.Equal(t, expected, ok)
		})
	}

	// Documents that contain nothing but one iframe
	test("iframe alone", iframe, true)
	test("surrounding whitespace", "\n\t "+iframe+" \n", true)
	test("surrounding comments", "<!-- before -->"+iframe+"<!-- after -->", true)
	test("full document", "<!DOCTYPE html><html><head></head><body>"+iframe+"</body></html>", true)
	test("blank iframe content", `<iframe src="https://x.example/v"> </iframe>`, true)

	// Documents that contain anything else
	test("empty", "", false)
	test("whitespace only", " \n ", false)
	test("comment only", "<!-- nothing -->", false)
	test("two iframes", iframe+iframe, false)
	test("text before", "hello"+iframe, false)
	test("text after", iframe+"hello", false)
	test("element before", "<p></p>"+iframe, false)
	test("element after", iframe+"<script></script>", false)
	test("wrapped iframe", "<div>"+iframe+"</div>", false)
	test("element in head", "<head><title>x</title></head>"+iframe, false)
	test("iframe fallback content", `<iframe src="https://x.example/v">fallback</iframe>`, false)
}

// FuzzExtractIframe asserts the iframe extractor never panics, and that any
// successful extraction yields an https src with no event handlers surviving.
func FuzzExtractIframe(f *testing.F) {

	f.Add(`<iframe src="https://x.example/v" width="1" height="2"></iframe>`)
	f.Add(`<iframe srcdoc="<b>x</b>"></iframe>`)
	f.Add(`<div><iframe src="https://x.example/v"></iframe></div>`)
	f.Add(`<<<>>`)

	f.Fuzz(func(t *testing.T, markup string) {

		iframe, ok := extractIframe(markup)

		if !ok {
			return
		}

		require.True(t, strings.HasPrefix(strings.ToLower(iframe.Src), "https://"))
		require.NotContains(t, strings.ToLower(string(iframe.Render())), " onload=")
	})
}
