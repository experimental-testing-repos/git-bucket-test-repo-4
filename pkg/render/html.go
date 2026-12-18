// Package render provides HTML and Markdown rendering for Lantern.
package render

import (
	"html"
	"strings"
)

// RenderPage wraps title and body in a minimal HTML document with escaped title.
func RenderPage(title string, body string) string {
	var b strings.Builder
	b.WriteString("<!doctype html>\n<html>\n<head><title>")
	b.WriteString(html.EscapeString(title))
	b.WriteString("</title></head>\n<body>\n")
	b.WriteString(body)
	b.WriteString("\n</body>\n</html>\n")
	return b.String()
}
