package parserservice

import (
	"regexp"
	"strings"

	"github.com/mohan9182/envelo/internal/repo"
)

// Matches applies a parser's conditions to a stored envelope. An empty set never
// matches: a parser is not a wildcard.
func Matches(parser repo.Parser, message repo.Message) bool {
	if len(parser.Conditions) == 0 {
		return false
	}

	all := parser.ConditionsMode != ModeAny
	for _, condition := range parser.Conditions {
		matched := conditionMatches(condition, message)
		if all && !matched {
			return false
		}
		if !all && matched {
			return true
		}
	}
	return all
}

func conditionMatches(condition repo.ParserCondition, message repo.Message) bool {
	switch condition.Field {
	case "from":
		return matchValue(condition.Operator, message.From, condition.Value)
	case "subject":
		return matchValue(condition.Operator, message.Subject, condition.Value)
	case "to":
		return anyRecipient(message.To, condition)
	case "cc":
		return anyRecipient(message.Cc, condition)
	default:
		return false
	}
}

// anyRecipient is why to and cc conditions are useful: one address in the header
// is enough, regardless of where it sits in the list.
func anyRecipient(list string, condition repo.ParserCondition) bool {
	for _, address := range strings.Split(list, ",") {
		if matchValue(condition.Operator, strings.TrimSpace(address), condition.Value) {
			return true
		}
	}
	return false
}

func matchValue(operator, haystack, needle string) bool {
	switch operator {
	case "equals":
		return strings.EqualFold(haystack, needle)
	case "contains":
		return strings.Contains(strings.ToLower(haystack), strings.ToLower(needle))
	case "startsWith":
		return strings.HasPrefix(strings.ToLower(haystack), strings.ToLower(needle))
	case "endsWith":
		return strings.HasSuffix(strings.ToLower(haystack), strings.ToLower(needle))
	case "matches":
		compiled, err := regexp.Compile("(?i)" + needle)
		if err != nil {
			return false
		}
		return compiled.MatchString(haystack)
	default:
		return false
	}
}
