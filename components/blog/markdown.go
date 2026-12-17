package blog

import (
	"fmt"
	"html"
	"html/template"
	"regexp"
	"strings"
)

var (
	reCode   = regexp.MustCompile("`([^`]+)`")
	reImage  = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)\)`)
	reLink   = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)
	reStrong = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	reEm     = regexp.MustCompile(`\*([^*\n]+)\*`)
	reOL     = regexp.MustCompile(`^(\d+)\.\s+(.*)$`)
	reSpaces = regexp.MustCompile(`\s+`)
	reMDLink = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	reMDMark = regexp.MustCompile("[#>*_`~]")
)

func safeURL(u string) string {
	low := strings.ToLower(u)
	switch {
	case strings.HasPrefix(low, "http://"),
		strings.HasPrefix(low, "https://"),
		strings.HasPrefix(low, "mailto:"),
		strings.HasPrefix(low, "/"),
		strings.HasPrefix(low, "#"):
		return u
	default:
		return ""
	}
}

func renderInline(s string) string {
	esc := html.EscapeString(s)

	// Los `códigos` se apartan para que no se aplique negrita/enlaces dentro.
	var codes []string
	esc = reCode.ReplaceAllStringFunc(esc, func(m string) string {
		codes = append(codes, "<code>"+m[1:len(m)-1]+"</code>")
		return fmt.Sprintf("\x00CODE%d\x00", len(codes)-1)
	})

	esc = reImage.ReplaceAllStringFunc(esc, func(m string) string {
		sub := reImage.FindStringSubmatch(m)
		alt, url := sub[1], safeURL(sub[2])
		if url == "" {
			return alt
		}
		return `<img src="` + url + `" alt="` + alt + `" loading="lazy">`
	})

	esc = reLink.ReplaceAllStringFunc(esc, func(m string) string {
		sub := reLink.FindStringSubmatch(m)
		text, url := sub[1], safeURL(sub[2])
		if url == "" {
			return text
		}
		extra := ""
		if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
			extra = ` target="_blank" rel="noopener"`
		}
		return `<a href="` + url + `"` + extra + `>` + text + `</a>`
	})

	esc = reStrong.ReplaceAllString(esc, `<strong>$1</strong>`)
	esc = reEm.ReplaceAllString(esc, `<em>$1</em>`)

	for i, c := range codes {
		esc = strings.ReplaceAll(esc, fmt.Sprintf("\x00CODE%d\x00", i), c)
	}
	return esc
}

func isUL(line string) bool {
	t := strings.TrimSpace(line)
	return strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ")
}

func headingLevel(line string) (int, string, bool) {
	t := strings.TrimSpace(line)
	n := 0
	for n < len(t) && t[n] == '#' {
		n++
	}
	if n >= 1 && n <= 6 && n < len(t) && t[n] == ' ' {
		level := n
		if level < 2 {
			level = 2 // la página ya tiene su h1 con el título del post
		} else if level > 4 {
			level = 4
		}
		return level, strings.TrimSpace(t[n:]), true
	}
	return 0, "", false
}

// renderMarkdown convierte un subconjunto de Markdown en HTML seguro.
func renderMarkdown(src string) template.HTML {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	var out strings.Builder

	blockStart := func(line string) bool {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "```") || strings.HasPrefix(t, ">") || isUL(line) || reOL.MatchString(t) {
			return true
		}
		if _, _, ok := headingLevel(line); ok {
			return true
		}
		return t == "---" || t == "***" || t == "___"
	}

	for i := 0; i < len(lines); {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		if trimmed == "" {
			i++
			continue
		}

		if strings.HasPrefix(trimmed, "```") {
			lang := strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))
			var code []string
			i++
			for i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
				code = append(code, lines[i])
				i++
			}
			if i < len(lines) {
				i++
			}
			class := ""
			if lang != "" {
				class = ` class="language-` + html.EscapeString(lang) + `"`
			}
			out.WriteString("<pre><code" + class + ">" + html.EscapeString(strings.Join(code, "\n")) + "</code></pre>\n")
			continue
		}

		if trimmed == "---" || trimmed == "***" || trimmed == "___" {
			out.WriteString("<hr>\n")
			i++
			continue
		}

		if level, text, ok := headingLevel(line); ok {
			tag := fmt.Sprintf("h%d", level)
			out.WriteString("<" + tag + ">" + renderInline(text) + "</" + tag + ">\n")
			i++
			continue
		}

		if strings.HasPrefix(trimmed, ">") {
			var parts []string
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">") {
				parts = append(parts, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[i]), ">")))
				i++
			}
			out.WriteString("<blockquote><p>" + renderInline(strings.Join(parts, " ")) + "</p></blockquote>\n")
			continue
		}

		if isUL(line) {
			out.WriteString("<ul>\n")
			for i < len(lines) && isUL(lines[i]) {
				item := strings.TrimSpace(strings.TrimSpace(lines[i])[2:])
				i++
				for i < len(lines) && strings.TrimSpace(lines[i]) != "" && !blockStart(lines[i]) {
					item += " " + strings.TrimSpace(lines[i])
					i++
				}
				out.WriteString("<li>" + renderInline(item) + "</li>\n")
			}
			out.WriteString("</ul>\n")
			continue
		}

		if sub := reOL.FindStringSubmatch(trimmed); sub != nil {
			out.WriteString("<ol>\n")
			for i < len(lines) {
				t := strings.TrimSpace(lines[i])
				m := reOL.FindStringSubmatch(t)
				if m == nil {
					break
				}
				item := m[2]
				i++
				for i < len(lines) && strings.TrimSpace(lines[i]) != "" && !blockStart(lines[i]) {
					item += " " + strings.TrimSpace(lines[i])
					i++
				}
				out.WriteString("<li>" + renderInline(strings.TrimSpace(item)) + "</li>\n")
			}
			out.WriteString("</ol>\n")
			continue
		}

		// Párrafo: hasta una línea en blanco o el inicio de otro bloque.
		var para []string
		for i < len(lines) && !blockStart(lines[i]) {
			para = append(para, strings.TrimSpace(lines[i]))
			i++
		}
		if len(para) > 0 {
			out.WriteString("<p>" + renderInline(strings.Join(para, " ")) + "</p>\n")
		}
	}

	return template.HTML(out.String())
}

// plainText quita el marcado Markdown para calcular extractos y tiempo de lectura.
func plainText(md string) string {
	t := reMDLink.ReplaceAllString(md, "$1")
	t = reMDMark.ReplaceAllString(t, "")
	t = strings.ReplaceAll(t, "```", "")
	return strings.TrimSpace(reSpaces.ReplaceAllString(t, " "))
}

func excerptFrom(md string) string {
	text := plainText(md)
	const maxRunes = 180
	runes := []rune(text)
	if len(runes) <= maxRunes {
		return text
	}
	cut := string(runes[:maxRunes])
	if idx := strings.LastIndex(cut, " "); idx > 0 {
		cut = cut[:idx]
	}
	return strings.TrimRight(cut, ",.;:") + "…"
}
