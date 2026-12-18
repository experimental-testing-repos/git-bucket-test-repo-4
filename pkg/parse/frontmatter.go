package parse

import "strings"

type Frontmatter struct {
	Title string
	Draft bool
}

func ExtractFrontmatter(raw string) (Frontmatter, string) {
	if !strings.HasPrefix(raw, "---\n") {
		return Frontmatter{}, raw
	}
	parts := strings.SplitN(raw[4:], "\n---\n", 2)
	if len(parts) != 2 {
		return Frontmatter{}, raw
	}
	fm := Frontmatter{}
	for _, line := range strings.Split(parts[0], "\n") {
		if strings.HasPrefix(line, "title:") {
			fm.Title = strings.TrimSpace(strings.TrimPrefix(line, "title:"))
		}
	}
	return fm, parts[1]
}
