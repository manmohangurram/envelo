package parserservice

import (
	"testing"

	"github.com/mohan9182/envelo/internal/repo"
)

func testMessage() repo.Message {
	return repo.Message{
		ID:      "m1",
		From:    "Alerts <alerts@idfcfirstbank.com>",
		To:      "mohan@example.com, statements@example.com",
		Cc:      "spouse@example.com",
		Subject: "Your IDFC FIRST Bank card was used",
	}
}

func parserWith(mode string, conditions ...repo.ParserCondition) repo.Parser {
	return repo.Parser{ConditionsMode: mode, Conditions: conditions}
}

func condition(field, operator, value string) repo.ParserCondition {
	return repo.ParserCondition{Field: field, Operator: operator, Value: value}
}

func TestMatchesAllAndAny(t *testing.T) {
	message := testMessage()

	all := parserWith(ModeAll,
		condition("from", "contains", "idfcfirstbank"),
		condition("subject", "contains", "card was used"),
	)
	if !Matches(all, message) {
		t.Fatal("ALL with two true conditions did not match")
	}

	failing := parserWith(ModeAll,
		condition("from", "contains", "idfcfirstbank"),
		condition("subject", "contains", "never appears"),
	)
	if Matches(failing, message) {
		t.Fatal("ALL matched while one condition was false")
	}

	either := parserWith(ModeAny,
		condition("from", "contains", "nobody"),
		condition("subject", "contains", "card was used"),
	)
	if !Matches(either, message) {
		t.Fatal("ANY did not match on one true condition")
	}

	neither := parserWith(ModeAny,
		condition("from", "contains", "nobody"),
		condition("subject", "contains", "nothing"),
	)
	if Matches(neither, message) {
		t.Fatal("ANY matched with no true condition")
	}
}

func TestAnEmptyConditionSetNeverMatches(t *testing.T) {
	if Matches(parserWith(ModeAll), testMessage()) {
		t.Fatal("a parser with no conditions matched every message")
	}
}

func TestRecipientConditionsMatchAnyAddress(t *testing.T) {
	message := testMessage()

	// Same condition, but the address is the second recipient.
	to := parserWith(ModeAll, condition("to", "equals", "statements@example.com"))
	if !Matches(to, message) {
		t.Fatal("to did not match the second recipient")
	}

	cc := parserWith(ModeAll, condition("cc", "endsWith", "@example.com"))
	if !Matches(cc, message) {
		t.Fatal("cc did not match")
	}

	if Matches(parserWith(ModeAll, condition("to", "equals", "someone@else.com")), message) {
		t.Fatal("to matched an address that is not a recipient")
	}
}

func TestEveryOperator(t *testing.T) {
	message := testMessage()

	cases := []struct {
		name     string
		operator string
		value    string
		want     bool
	}{
		{"equals is case-insensitive", "equals", "your idfc first bank card was used", true},
		{"equals needs the whole value", "equals", "idfc", false},
		{"contains finds a substring", "contains", "FIRST Bank", true},
		{"contains misses", "contains", "hdfc", false},
		{"startsWith", "startsWith", "your idfc", true},
		{"startsWith misses", "startsWith", "idfc", false},
		{"endsWith", "endsWith", "card was used", true},
		{"endsWith misses", "endsWith", "card", false},
		{"matches uses a regex", "matches", `(?i)card\s+was\s+used`, true},
		{"matches rejects a non-match", "matches", `^INR \d+`, false},
		{"an unknown operator never matches", "equalsIgnoreCase", "anything", false},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			parser := parserWith(ModeAll, condition("subject", testCase.operator, testCase.value))
			if got := Matches(parser, message); got != testCase.want {
				t.Fatalf("Matches(%s %q) = %v, want %v", testCase.operator, testCase.value, got, testCase.want)
			}
		})
	}
}

func TestAnInvalidRegexNeverMatches(t *testing.T) {
	parser := parserWith(ModeAll, condition("subject", "matches", "([unclosed"))
	if Matches(parser, testMessage()) {
		t.Fatal("an invalid regex matched")
	}
}
