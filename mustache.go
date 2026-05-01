package anki

import "strings"

// renderMustache is a minimal Mustache renderer used only for req computation.
// It handles {{var}}, {{#section}}…{{/section}}, and {{^inverted}}…{{/inverted}}.
// Triple-mustache and partials are not needed for this use case.
func renderMustache(tmpl string, data map[string]string) string {
	var b strings.Builder
	i := 0
	for i < len(tmpl) {
		idx := strings.Index(tmpl[i:], "{{")
		if idx == -1 {
			b.WriteString(tmpl[i:])
			break
		}
		b.WriteString(tmpl[i : i+idx])
		i += idx

		end := strings.Index(tmpl[i+2:], "}}")
		if end == -1 {
			b.WriteString(tmpl[i:])
			break
		}
		tag := tmpl[i+2 : i+2+end]
		fullLen := 2 + end + 2

		switch {
		case strings.HasPrefix(tag, "#"):
			field := strings.TrimSpace(tag[1:])
			closeTag := "{{/" + field + "}}"
			rest := tmpl[i+fullLen:]
			ci := strings.Index(rest, closeTag)
			if ci == -1 {
				b.WriteString(tmpl[i : i+fullLen])
				i += fullLen
			} else {
				if data[field] != "" {
					b.WriteString(renderMustache(rest[:ci], data))
				}
				i += fullLen + ci + len(closeTag)
			}

		case strings.HasPrefix(tag, "^"):
			field := strings.TrimSpace(tag[1:])
			closeTag := "{{/" + field + "}}"
			rest := tmpl[i+fullLen:]
			ci := strings.Index(rest, closeTag)
			if ci == -1 {
				b.WriteString(tmpl[i : i+fullLen])
				i += fullLen
			} else {
				if data[field] == "" {
					b.WriteString(renderMustache(rest[:ci], data))
				}
				i += fullLen + ci + len(closeTag)
			}

		case strings.HasPrefix(tag, "/"), strings.HasPrefix(tag, "!"):
			i += fullLen

		default:
			b.WriteString(data[strings.TrimSpace(tag)])
			i += fullLen
		}
	}
	return b.String()
}
