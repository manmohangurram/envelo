package model

import (
	"encoding/json"
	"testing"

	"github.com/mohan9182/envelo/internal/repo"
)

func TestMatchViewNormalisesNullLists(t *testing.T) {
	view := MatchView(repo.MatchRow{
		ID:          "m1",
		TiedWith:    "null",
		Diagnostics: "null",
		Document:    `{"amount":"4.05"}`,
	})

	if view.TiedWith == nil || len(view.TiedWith) != 0 {
		t.Fatalf("tiedWith = %#v, want an empty list", view.TiedWith)
	}
	if view.Diagnostics == nil || len(view.Diagnostics) != 0 {
		t.Fatalf("diagnostics = %#v, want an empty list", view.Diagnostics)
	}

	encoded, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("marshalling view: %v", err)
	}
	var raw map[string]any
	if err := json.Unmarshal(encoded, &raw); err != nil {
		t.Fatalf("decoding view: %v", err)
	}
	if raw["tiedWith"] == nil {
		t.Fatalf("tiedWith serialised as null: %s", encoded)
	}
	if raw["diagnostics"] == nil {
		t.Fatalf("diagnostics serialised as null: %s", encoded)
	}
}
