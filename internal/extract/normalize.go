package extract

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	htmlHeuristic = regexp.MustCompile(`(?i)<(html|body|div|p|br|table|td|span|style)\b`)
	blockBreak    = regexp.MustCompile(`(?i)<br\s*/?>|</p>|</div>|</tr>|</li>|</h[1-6]>`)
	stylesAndCode = regexp.MustCompile(`(?is)<(style|script)[^>]*>.*?</(style|script)>`)
	tag           = regexp.MustCompile(`(?s)<[^>]+>`)
	entity        = regexp.MustCompile(`&(#[0-9]+|#[xX][0-9a-fA-F]+|[a-zA-Z]+);`)
	spaceRun      = regexp.MustCompile(`[ \f\v]+`)
	blankRun      = regexp.MustCompile(`\n{3,}`)
)

// Normalize turns a raw body into the one form templates are recorded against
// and matched against. HTML is converted to text, never rendered: the result is
// only ever used to find anchors and to display in the template editor.
func Normalize(raw string) string {
	text := raw

	if htmlHeuristic.MatchString(text) {
		text = stylesAndCode.ReplaceAllString(text, " ")
		text = blockBreak.ReplaceAllString(text, "\n")
		text = tag.ReplaceAllString(text, "")
	}
	text = decodeEntities(text)

	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = strings.ReplaceAll(text, "\t", " ")

	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(spaceRun.ReplaceAllString(line, " "))
	}
	text = strings.Join(lines, "\n")
	text = blankRun.ReplaceAllString(text, "\n\n")

	return strings.TrimSpace(text)
}

func decodeEntities(s string) string {
	return entity.ReplaceAllStringFunc(s, func(match string) string {
		switch match {
		case "&amp;":
			return "&"
		case "&lt;":
			return "<"
		case "&gt;":
			return ">"
		case "&quot;":
			return `"`
		case "&#39;", "&apos;":
			return "'"
		case "&nbsp;":
			return " "
		}

		body := strings.TrimSuffix(strings.TrimPrefix(match, "&"), ";")
		switch {
		case strings.HasPrefix(body, "#x"), strings.HasPrefix(body, "#X"):
			if value, err := strconv.ParseInt(body[2:], 16, 32); err == nil {
				return string(rune(value))
			}
		case strings.HasPrefix(body, "#"):
			if value, err := strconv.ParseInt(body[1:], 10, 32); err == nil {
				return string(rune(value))
			}
		}
		return match
	})
}
