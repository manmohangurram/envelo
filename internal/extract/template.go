// Package extract turns a normalized mail body into a document by walking a
// template: literal anchors locate the text, and the text between two anchors
// is the value of the field at that position. There is no regex in the happy
// path and no IO in this package.
package extract

import (
	"errors"
	"fmt"
	"strings"
)

const (
	KindText = "text"
	KindSlot = "slot"
)

// Segment is one element of a template: an anchor, or a field to capture.
type Segment struct {
	Kind  string `json:"kind"`
	Value string `json:"value,omitempty"`
	Field string `json:"field,omitempty"`
}

type Template struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Segments []Segment `json:"segments"`
}

// FieldError explains why one template failed, in the terms the UI shows: which
// field, and which anchor it was looking for.
type FieldError struct {
	Field  string
	Anchor string
	Reason string
}

func (e *FieldError) Error() string {
	switch {
	case e.Field != "" && e.Anchor != "":
		return fmt.Sprintf("field %q: %s (anchor %q)", e.Field, e.Reason, e.Anchor)
	case e.Field != "":
		return fmt.Sprintf("field %q: %s", e.Field, e.Reason)
	case e.Anchor != "":
		return fmt.Sprintf("%s (anchor %q)", e.Reason, e.Anchor)
	default:
		return e.Reason
	}
}

// Extract walks the template left to right. Values are captured with
// strings.Index, so a repeated anchor such as " at " is unambiguous only
// because the sequence fixes its turn.
func (t Template) Extract(body string) (map[string]string, error) {
	if len(t.Segments) == 0 {
		return nil, &FieldError{Reason: "the template has no segments"}
	}

	document := make(map[string]string)
	position := 0

	for i, segment := range t.Segments {
		switch segment.Kind {
		case KindText:
			if segment.Value == "" {
				return nil, &FieldError{Reason: fmt.Sprintf("segment %d is an empty anchor", i)}
			}
			found := strings.Index(body[position:], segment.Value)
			if found < 0 {
				return nil, &FieldError{Anchor: segment.Value, Reason: "anchor not found"}
			}
			position += found + len(segment.Value)

		case KindSlot:
			if segment.Field == "" {
				return nil, &FieldError{Reason: fmt.Sprintf("segment %d has no field", i)}
			}
			if _, seen := document[segment.Field]; seen {
				return nil, &FieldError{Field: segment.Field, Reason: "the field is mapped twice"}
			}
			if i+1 < len(t.Segments) && t.Segments[i+1].Kind == KindSlot {
				return nil, &FieldError{Field: segment.Field, Reason: "two fields are adjacent, so the first has no closing anchor"}
			}

			capture, next, err := captureAt(body, position, t.Segments, i)
			if err != nil {
				return nil, err
			}
			value := strings.TrimSpace(capture)
			if value == "" {
				return nil, &FieldError{Field: segment.Field, Reason: "the captured value is empty"}
			}
			document[segment.Field] = value
			position = next

		default:
			return nil, &FieldError{Reason: fmt.Sprintf("unknown segment kind %q", segment.Kind)}
		}
	}

	return document, nil
}

// captureAt returns the text from position up to the next anchor; the last slot has
// no following anchor and runs to the end of its line.
func captureAt(body string, position int, segments []Segment, index int) (string, int, error) {
	for next := index + 1; next < len(segments); next++ {
		if segments[next].Kind != KindText {
			continue
		}
		anchor := segments[next].Value
		found := strings.Index(body[position:], anchor)
		if found < 0 {
			return "", 0, &FieldError{Field: segments[index].Field, Anchor: anchor, Reason: "closing anchor not found"}
		}
		return body[position : position+found], position + found, nil
	}

	end := strings.IndexByte(body[position:], '\n')
	if end < 0 {
		end = len(body) - position
	}
	return body[position : position+end], position + end, nil
}

// MissingFields reports declared fields this template does not map, which is what
// makes a template incomplete rather than merely unlucky.
func (t Template) MissingFields(fields []Field) []string {
	mapped := make(map[string]bool, len(t.Segments))
	for _, segment := range t.Segments {
		if segment.Kind == KindSlot {
			mapped[segment.Field] = true
		}
	}
	var missing []string
	for _, field := range fields {
		if !mapped[field.Key] {
			missing = append(missing, field.Key)
		}
	}
	return missing
}

var ErrNoTemplate = errors.New("no template filled every field")
