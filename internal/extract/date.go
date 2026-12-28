package extract

import (
	"fmt"
	"strings"
	"time"
)

// dateLayouts is the set of date shapes a captured value may be, tried in order.
// Unambiguous formats that carry a zone come first; ambiguous numeric day/month
// forms come last. A date-only value parses to midnight; a value with an offset
// is converted to UTC; a value with no offset is already treated as UTC.
var dateLayouts = []string{
	time.RFC3339Nano,
	time.RFC3339,
	time.RFC1123Z,
	time.RFC1123,
	time.RFC822Z,
	time.RFC822,
	"02 Jan 2006 15:04:05 -0700",
	"02 Jan 2006 15:04 -0700",
	"02 Jan 2006 15:04:05",
	"02 Jan 2006 15:04",
	"02 Jan 2006",
	"2 Jan 2006",
	"02 Jan 06",
	"Jan 2, 2006 15:04:05",
	"Jan 2, 2006",
	"January 2, 2006",
	"2 January 2006",
	"02 January 2006",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05",
	"2006-01-02",
	"2006/01/02",
	"2006.01.02",
	"02/01/2006",
	"02-01-2006",
	"02.01.2006",
	"01/02/2006",
	"02/01/06",
}

// NormalizeDate parses a captured date in any recognised layout and returns it
// as RFC 3339 UTC, which is what a date-typed field stores in the document.
func NormalizeDate(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("the date is empty")
	}
	for _, layout := range dateLayouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.UTC().Format(time.RFC3339), nil
		}
	}
	return "", fmt.Errorf("unrecognised date format")
}
