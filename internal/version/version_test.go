package version

import "testing"

func TestStringPrefersTheBuildStamp(t *testing.T) {
	previous := Version
	t.Cleanup(func() { Version = previous })

	Version = "v1.2.3"
	if got := String(); got != "v1.2.3" {
		t.Fatalf("String() = %q, want v1.2.3", got)
	}

	Version = "1.2.3"
	if got := String(); got != "v1.2.3" {
		t.Fatalf("String() = %q, want v1.2.3", got)
	}

	Version = ""
	if got := String(); got == "" {
		t.Fatal("String() returned an empty version without a stamp")
	}
}
