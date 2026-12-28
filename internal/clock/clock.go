// Package clock keeps stored timestamps in one shape: UTC, RFC 3339, seconds.
package clock

import "time"

const Layout = time.RFC3339

func Now() time.Time {
	return time.Now().UTC().Truncate(time.Second)
}

func Stamp(t time.Time) string {
	return t.UTC().Format(Layout)
}

func NowStamp() string {
	return Stamp(Now())
}

func Parse(s string) (time.Time, error) {
	return time.Parse(Layout, s)
}
