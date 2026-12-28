// Package mailparse turns a raw RFC 822 message into the plain text the extract
// engine works on. HTML is converted, never rendered.
package mailparse

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"strings"

	"github.com/emersion/go-message/mail"
	"github.com/mohan9182/envelo/internal/extract"
)

const maxPart = 8 << 20

// errTooLarge is an error rather than a truncation: half a statement would
// report "anchor not found", blaming the bank for our own limit.
var errTooLarge = errors.New("the message text is larger than 8 MB")

// Text returns the first text/plain part, or the HTML part converted to text when
// there is no plain alternative.
func Text(raw []byte) (string, error) {
	reader, err := mail.CreateReader(bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	defer reader.Close()

	var plain, html strings.Builder
	tooLarge := false
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", err
		}

		mediaType, _, _ := mime.ParseMediaType(part.Header.Get("Content-Type"))
		switch mediaType {
		case "text/plain":
			if plain.Len() == 0 {
				switch err := copyInto(&plain, part.Body); {
				case err == nil:
				case errors.Is(err, errTooLarge):
					tooLarge = true
				default:
					return "", err
				}
			}
		case "text/html":
			if html.Len() == 0 {
				switch err := copyInto(&html, part.Body); {
				case err == nil:
				case errors.Is(err, errTooLarge):
					tooLarge = true
				default:
					return "", err
				}
			}
		}
	}

	if text := strings.TrimSpace(plain.String()); text != "" {
		return extract.Normalize(text), nil
	}
	if text := strings.TrimSpace(html.String()); text != "" {
		return extract.Normalize(text), nil
	}
	if tooLarge {
		return "", errTooLarge
	}
	return "", errors.New("the message has no text part")
}

func copyInto(dst *strings.Builder, body io.Reader) error {
	written, err := io.Copy(dst, io.LimitReader(body, maxPart+1))
	if err != nil {
		dst.Reset()
		return err
	}
	if written > maxPart {
		// Nothing usable was read, so the half text is thrown away rather than returned
		// as if the message were complete.
		dst.Reset()
		return errTooLarge
	}
	return nil
}
