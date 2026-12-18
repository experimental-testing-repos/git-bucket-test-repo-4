// Package render provides markup and Markdown rendering utilities for Lantern SSG.
package render

import "strings"

// RenderPage wraps title and body in a minimal HTML document.
func RenderPage(title string, body string) string {
	var b strings.Builder
	b.WriteString("<!doctype html>\n<html>\n<head><title>")
	b.WriteString(title)
	b.WriteString("</title></head>\n<body>\n")
	b.WriteString(body)
	b.WriteString("\n</body>\n</html>\n")
	return b.String()
}
