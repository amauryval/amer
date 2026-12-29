package api

import (
	"html"
	"regexp"
	"strings"
)

var (
	headEnd   = regexp.MustCompile(`(?i)</head\s*>`)
	titleTag  = regexp.MustCompile(`(?is)(<title\b[^>]*>).*?(</title\s*>)`)
	metaTag   = regexp.MustCompile(`(?is)<meta\b(?:"[^"]*"|'[^']*'|[^'">])*>`)
	metaNamed = regexp.MustCompile(`(?is)\s(?:name|property)\s*=\s*["']?([a-z:_-]+)`)
)

type meta struct{ attribute, name, value string }

// writeHead puts what a page says in the head of the index, as text and never as markup; ok is false
// for an index without </head>, returned as it is.
func writeHead(index []byte, page Page) (written []byte, ok bool) {
	end := headEnd.FindIndex(index)
	if end == nil {
		return index, false
	}
	head, rest := string(index[:end[0]]), string(index[end[0]:])
	added := strings.Builder{}
	if page.Title != "" {
		head = withTitle(head, html.EscapeString(page.Title), &added)
	}
	metas := metasOf(page)
	head = withoutMetas(head, metas)
	for _, m := range metas {
		added.WriteString(`<meta ` + m.attribute + `="` + m.name + `" content="` + html.EscapeString(m.value) + `">`)
	}
	return []byte(head + added.String() + rest), true
}

// withTitle replaces the content of the title, or adds one.
func withTitle(head, title string, added *strings.Builder) string {
	found := titleTag.FindStringSubmatchIndex(head)
	if found == nil {
		added.WriteString("<title>" + title + "</title>")
		return head
	}
	return head[:found[3]] + title + head[found[4]:]
}

func metasOf(page Page) []meta {
	var metas []meta
	add := func(attribute, name, value string) {
		if value != "" {
			metas = append(metas, meta{attribute, name, value})
		}
	}
	add("name", "description", page.Description)
	add("property", "og:title", page.Title)
	add("property", "og:description", page.Description)
	add("property", "og:image", page.Image)
	switch {
	case page.Image != "":
		add("name", "twitter:card", "summary_large_image")
	case page.Title != "" || page.Description != "":
		add("name", "twitter:card", "summary")
	}
	return metas
}

// withoutMetas removes the tags the added ones replace.
func withoutMetas(head string, replaced []meta) string {
	return metaTag.ReplaceAllStringFunc(head, func(tag string) string {
		named := metaNamed.FindStringSubmatch(tag)
		for _, m := range replaced {
			if named != nil && strings.EqualFold(named[1], m.name) {
				return ""
			}
		}
		return tag
	})
}
