// Package render provides HTML and Markdown rendering for Lantern.
package render

import "strings"

func RenderPage(title string, body string) string {
	var b strings.Builder
	b.WriteString("<!doctype html><html><head><title>")
	b.WriteString(title)
	b.WriteString("</title></head><body>")
	b.WriteString(body)
	b.WriteString("</body></html>")
	return b.String()
}
