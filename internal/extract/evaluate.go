package extract

import (
	"errors"
	"fmt"
	"strings"
)

// Failure is one template's reason for not producing a document, in the terms the
// match detail screen shows.
type Failure struct {
	TemplateID   string `json:"templateId,omitempty"`
	TemplateName string `json:"templateName,omitempty"`
	Field        string `json:"field,omitempty"`
	Anchor       string `json:"anchor,omitempty"`
	Reason       string `json:"reason"`
}

// Field declares one key of the output document and how the captured text is
// interpreted: "date" normalises to RFC 3339 UTC, "string" keeps it verbatim.
type Field struct {
	Key  string
	Type string
}

// Result is either a document from one template, or the reasons every template
// failed. TiedWith names the others that also completed, which the UI reports as a tie.
type Result struct {
	Document map[string]string
	Template *Template
	TiedWith []string
	Failures []Failure
}

// Evaluate tries templates in the order given, newest first, so a template added to
// repair a bank's wording wins over the older one. The first template that fills every
// declared field wins; the rest are still checked so a tie can be reported.
func Evaluate(templates []Template, fields []Field, body string) (Result, error) {
	if len(fields) == 0 {
		return Result{}, fmt.Errorf("the parser declares no fields")
	}
	if len(templates) == 0 {
		return Result{}, ErrNoTemplate
	}

	var result Result
	for _, template := range templates {
		if missing := template.MissingFields(fields); len(missing) > 0 {
			result.Failures = append(result.Failures, Failure{
				TemplateID:   template.ID,
				TemplateName: template.Name,
				Field:        strings.Join(missing, ", "),
				Reason:       "the template does not map every declared field",
			})
			continue
		}

		document, err := template.Extract(body)
		if err != nil {
			result.Failures = append(result.Failures, failureFrom(template, err))
			continue
		}

		if missing := unmapped(document, fields); len(missing) > 0 {
			result.Failures = append(result.Failures, Failure{
				TemplateID:   template.ID,
				TemplateName: template.Name,
				Field:        strings.Join(missing, ", "),
				Reason:       "the extraction left a declared field empty",
			})
			continue
		}

		if fieldErr := coerce(document, fields); fieldErr != nil {
			result.Failures = append(result.Failures, Failure{
				TemplateID:   template.ID,
				TemplateName: template.Name,
				Field:        fieldErr.Field,
				Reason:       fieldErr.Reason,
			})
			continue
		}

		if result.Template == nil {
			winner := template
			result.Template = &winner
			result.Document = document
			continue
		}
		result.TiedWith = append(result.TiedWith, template.Name)
	}

	if result.Template == nil {
		return result, ErrNoTemplate
	}
	return result, nil
}

func failureFrom(template Template, err error) Failure {
	failure := Failure{
		TemplateID:   template.ID,
		TemplateName: template.Name,
		Reason:       err.Error(),
	}
	var fieldError *FieldError
	if errors.As(err, &fieldError) {
		failure.Field = fieldError.Field
		failure.Anchor = fieldError.Anchor
		failure.Reason = fieldError.Reason
	}
	return failure
}

func unmapped(document map[string]string, fields []Field) []string {
	var missing []string
	for _, field := range fields {
		if _, ok := document[field.Key]; !ok {
			missing = append(missing, field.Key)
		}
	}
	return missing
}

// coerce interprets each captured value by its declared type; an unparseable date
// fails the template exactly like an empty capture.
func coerce(document map[string]string, fields []Field) *FieldError {
	for _, field := range fields {
		switch field.Type {
		case "", "string":
			continue
		case "date":
			normalized, err := NormalizeDate(document[field.Key])
			if err != nil {
				return &FieldError{
					Field:  field.Key,
					Reason: fmt.Sprintf("the captured value %q is not a date", document[field.Key]),
				}
			}
			document[field.Key] = normalized
		default:
			return &FieldError{Field: field.Key, Reason: fmt.Sprintf("unknown field type %q", field.Type)}
		}
	}
	return nil
}
