package deliveryservice

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// messageFields is the one list of message placeholders: validation and injection
// both read it, so a name cannot be accepted at save time and refused at send time.
var messageFields = map[string]bool{
	"id": true, "messageId": true, "from": true, "to": true,
	"cc": true, "subject": true, "sentAt": true, "receivedAt": true, "mailbox": true,
	"folder": true, "uid": true,
}

var placeholderPattern = regexp.MustCompile(`\{\{\s*([^{}\s]+)\s*\}\}`)

// ValidatePayload reports the first placeholder a payload may not use, given the
// parser's declared field keys; the save-time half of injection.
func ValidatePayload(template string, fields []string) error {
	declared := make(map[string]bool, len(fields))
	for _, field := range fields {
		declared[field] = true
	}

	for _, match := range placeholderPattern.FindAllStringSubmatch(template, -1) {
		name := match[1]
		switch {
		case name == "data", name == "parser.id", name == "parser.name":
		case strings.HasPrefix(name, "message.") && messageFields[strings.TrimPrefix(name, "message.")]:
		case strings.HasPrefix(name, "data.") && declared[strings.TrimPrefix(name, "data.")]:
		default:
			return fmt.Errorf("unknown placeholder {{%s}}", name)
		}
	}
	return nil
}

// Context is everything a payload template may name.
type Context struct {
	ParserID    string
	ParserName  string
	MessageID   string
	MessageMail string // the RFC 5322 Message-ID header
	From        string
	To          string
	Cc          string
	Subject     string
	SentAt      string
	ReceivedAt  string
	Mailbox     string
	Folder      string
	UID         uint32
	Data        map[string]string
}

// Render injects placeholders and returns a payload that parses as JSON: a quoted
// literal that is exactly one placeholder becomes a JSON value, a placeholder inside a
// larger string is escaped text, and a bare placeholder is a JSON value.
func Render(template string, c Context) ([]byte, error) {
	var out strings.Builder
	out.Grow(len(template) + 64)
	inString := false

	for i := 0; i < len(template); {
		char := template[i]

		if !inString && char == '"' {
			if name, width := wholeLiteral(template[i:]); width > 0 {
				encoded, err := c.encode(name)
				if err != nil {
					return nil, err
				}
				out.Write(encoded)
				i += width
				continue
			}
			inString = true
			out.WriteByte(char)
			i++
			continue
		}

		if inString {
			switch {
			case char == '\\':
				out.WriteByte(char)
				if i+1 < len(template) {
					out.WriteByte(template[i+1])
				}
				i += 2
			case char == '"':
				inString = false
				out.WriteByte(char)
				i++
			case strings.HasPrefix(template[i:], "{{"):
				end := strings.Index(template[i:], "}}")
				if end < 0 {
					return nil, fmt.Errorf("the payload has an unclosed placeholder")
				}
				name := strings.TrimSpace(template[i+2 : i+end])
				text, err := c.text(name)
				if err != nil {
					return nil, err
				}
				quoted, err := json.Marshal(text)
				if err != nil {
					return nil, err
				}
				out.Write(quoted[1 : len(quoted)-1])
				i += end + 2
			default:
				out.WriteByte(char)
				i++
			}
			continue
		}

		if strings.HasPrefix(template[i:], "{{") {
			end := strings.Index(template[i:], "}}")
			if end < 0 {
				return nil, fmt.Errorf("the payload has an unclosed placeholder")
			}
			name := strings.TrimSpace(template[i+2 : i+end])
			encoded, err := c.encode(name)
			if err != nil {
				return nil, err
			}
			out.Write(encoded)
			i += end + 2
			continue
		}

		out.WriteByte(char)
		i++
	}

	rendered := []byte(out.String())
	if !json.Valid(rendered) {
		return nil, fmt.Errorf("the payload is not valid JSON after injection")
	}
	return rendered, nil
}

// wholeLiteral reports the placeholder name when the text starts with a quoted string
// whose only content is one placeholder, plus the width of that literal.
func wholeLiteral(text string) (string, int) {
	if len(text) < 6 || text[0] != '"' {
		return "", 0
	}
	rest := text[1:]
	trimmed := strings.TrimLeft(rest, " ")
	offset := len(rest) - len(trimmed)
	if !strings.HasPrefix(trimmed, "{{") {
		return "", 0
	}
	end := strings.Index(trimmed, "}}")
	if end < 0 {
		return "", 0
	}
	name := strings.TrimSpace(trimmed[2:end])
	if name == "" || strings.ContainsAny(name, "{}") {
		return "", 0
	}
	after := strings.TrimLeft(trimmed[end+2:], " ")
	if !strings.HasPrefix(after, `"`) {
		return "", 0
	}
	return name, 1 + offset + end + 2 + (len(trimmed[end+2:]) - len(after)) + 1
}

func (c Context) encode(name string) ([]byte, error) {
	if name == "data" {
		if c.Data == nil {
			c.Data = map[string]string{}
		}
		return json.Marshal(c.Data)
	}
	text, err := c.text(name)
	if err != nil {
		return nil, err
	}
	return json.Marshal(text)
}

func (c Context) text(name string) (string, error) {
	switch name {
	case "parser.id":
		return c.ParserID, nil
	case "parser.name":
		return c.ParserName, nil
	case "data":
		if c.Data == nil {
			c.Data = map[string]string{}
		}
		encoded, err := json.Marshal(c.Data)
		if err != nil {
			return "", err
		}
		return string(encoded), nil
	}

	if field, ok := strings.CutPrefix(name, "message."); ok {
		if value, known := c.messageValue(field); known {
			return value, nil
		}
		return "", fmt.Errorf("unknown placeholder %q", name)
	}

	if field, ok := strings.CutPrefix(name, "data."); ok {
		value, found := c.Data[field]
		if !found {
			return "", fmt.Errorf("the payload names data.%s, which the document does not contain", field)
		}
		return value, nil
	}
	return "", fmt.Errorf("unknown placeholder %q", name)
}

func (c Context) messageValue(field string) (string, bool) {
	switch field {
	case "id":
		return c.MessageID, true
	case "messageId":
		return c.MessageMail, true
	case "from":
		return c.From, true
	case "to":
		return c.To, true
	case "cc":
		return c.Cc, true
	case "subject":
		return c.Subject, true
	case "sentAt":
		return c.SentAt, true
	case "receivedAt":
		return c.ReceivedAt, true
	case "mailbox":
		return c.Mailbox, true
	case "folder":
		return c.Folder, true
	case "uid":
		return strconv.FormatUint(uint64(c.UID), 10), true
	default:
		return "", false
	}
}
