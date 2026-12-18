package render

import "strings"

func RenderMarkdown(src string) string {
	lines := strings.Split(src, "\n")
	for i, l := range lines {
		if strings.HasPrefix(l, "# ") {
			lines[i] = "<h1>" + strings.TrimPrefix(l, "# ") + "</h1>"
		} else if strings.HasPrefix(l, "## ") {
			lines[i] = "<h2>" + strings.TrimPrefix(l, "## ") + "</h2>"
		}
	}
	return strings.Join(lines, "\n")
}
