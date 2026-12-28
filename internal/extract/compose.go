package extract

import (
	"fmt"
	"sort"
	"strings"
)

// Anchor windows. A shorter anchor still matches, since it only has to be a substring
// of the body, so the windows keep a template readable rather than binding it to a whole
// paragraph.
const (
	maxPrefixAnchor  = 80
	maxSuffixAnchor  = 80
	maxBetweenAnchor = 200
)

// Selection is one thing the user highlighted in the body and the field it belongs to.
// Offsets are into the normalized body.
type Selection struct {
	Start int
	End   int
	Field string
}

// Compose turns selections into a template. Selections may be made in any
// order: they are sorted by position, and the text between them becomes anchors.
func Compose(body string, selections []Selection) ([]Segment, error) {
	if len(selections) == 0 {
		return nil, fmt.Errorf("nothing is selected")
	}

	sorted := append([]Selection(nil), selections...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Start < sorted[j].Start })

	seen := make(map[string]bool, len(sorted))
	for i, selection := range sorted {
		if selection.Field == "" {
			return nil, fmt.Errorf("selection %d has no field", i)
		}
		if seen[selection.Field] {
			return nil, fmt.Errorf("field %q is selected twice", selection.Field)
		}
		seen[selection.Field] = true

		if selection.Start < 0 || selection.End > len(body) || selection.Start >= selection.End {
			return nil, fmt.Errorf("selection for %q is outside the body", selection.Field)
		}
		if i == 0 {
			continue
		}
		previous := sorted[i-1]
		if selection.Start < previous.End {
			return nil, fmt.Errorf("selections for %q and %q overlap", previous.Field, selection.Field)
		}
		if selection.Start == previous.End {
			return nil, fmt.Errorf("selections for %q and %q are adjacent; leave one character between them", previous.Field, selection.Field)
		}
	}

	segments := make([]Segment, 0, len(sorted)*2+1)
	if prefix := anchorBefore(body[:sorted[0].Start], maxPrefixAnchor); prefix != "" {
		segments = append(segments, Segment{Kind: KindText, Value: prefix})
	}
	for i, selection := range sorted {
		segments = append(segments, Segment{Kind: KindSlot, Field: selection.Field})

		if i == len(sorted)-1 {
			if suffix := anchorAfter(body[selection.End:], maxSuffixAnchor); suffix != "" {
				segments = append(segments, Segment{Kind: KindText, Value: suffix})
			}
			break
		}

		between := strings.TrimSpace(body[selection.End:sorted[i+1].Start])
		if len(between) > maxBetweenAnchor {
			// Keep the part adjacent to the value; the rest only makes the anchor harder to
			// match when a bank reflows the line.
			between = strings.TrimRight(between[:maxBetweenAnchor], " ")
		}
		segments = append(segments, Segment{Kind: KindText, Value: between})
	}

	return segments, nil
}

func anchorBefore(text string, limit int) string {
	text = strings.TrimSpace(text)
	if len(text) > limit {
		text = text[len(text)-limit:]
	}
	return strings.TrimLeft(text, " ")
}

func anchorAfter(text string, limit int) string {
	if newline := strings.IndexByte(text, '\n'); newline >= 0 {
		text = text[:newline]
	}
	text = strings.TrimSpace(text)
	if len(text) > limit {
		text = strings.TrimRight(text[:limit], " ")
	}
	return text
}
