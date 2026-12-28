package model

import (
	"encoding/json"

	"github.com/mohan9182/envelo/internal/extract"
	"github.com/mohan9182/envelo/internal/repo"
)

type Parser struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Enabled         bool              `json:"enabled"`
	NotifierID      string            `json:"notifierId"`
	ConditionsMode  string            `json:"conditionsMode"`
	State           string            `json:"state"`
	PayloadTemplate string            `json:"payloadTemplate"`
	MailboxIDs      []string          `json:"mailboxIds"`
	Fields          []ParserField     `json:"fields"`
	Conditions      []ParserCondition `json:"conditions"`
	Templates       []ParserTemplate  `json:"templates"`
	CreatedAt       string            `json:"createdAt"`
	UpdatedAt       string            `json:"updatedAt"`
}

type ParserField struct {
	Key  string `json:"key"`
	Type string `json:"type"`
}

type ParserCondition struct {
	Field    string `json:"field"`
	Operator string `json:"operator"`
	Value    string `json:"value"`
}

type ParserTemplate struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Segments      []extract.Segment `json:"segments"`
	Complete      bool              `json:"complete"`
	LastMatchedAt string            `json:"lastMatchedAt,omitempty"`
	MatchCount    int               `json:"matchCount"`
}

type ParserInput struct {
	Name            string                `json:"name"`
	Enabled         *bool                 `json:"enabled"`
	NotifierID      string                `json:"notifierId"`
	ConditionsMode  string                `json:"conditionsMode"`
	MailboxIDs      []string              `json:"mailboxIds"`
	Fields          []ParserField         `json:"fields"`
	Conditions      []ParserCondition     `json:"conditions"`
	Templates       []ParserTemplateInput `json:"templates"`
	PayloadTemplate string                `json:"payloadTemplate"`
}

type ParserTemplateInput struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Segments []extract.Segment `json:"segments"`
}

func ParserView(parser repo.Parser) Parser {
	fields := make([]ParserField, 0, len(parser.Fields))
	for _, field := range parser.Fields {
		fields = append(fields, ParserField{Key: field.Key, Type: field.Type})
	}

	conditions := make([]ParserCondition, 0, len(parser.Conditions))
	for _, condition := range parser.Conditions {
		conditions = append(conditions, ParserCondition{
			Field: condition.Field, Operator: condition.Operator, Value: condition.Value,
		})
	}

	templates := make([]ParserTemplate, 0, len(parser.Templates))
	for _, template := range parser.Templates {
		var segments []extract.Segment
		if template.Segments != "" {
			_ = json.Unmarshal([]byte(template.Segments), &segments)
		}
		templates = append(templates, ParserTemplate{
			ID:            template.ID,
			Name:          template.Name,
			Segments:      segments,
			Complete:      template.Complete,
			LastMatchedAt: template.LastMatchedAt,
			MatchCount:    template.MatchCount,
		})
	}

	return Parser{
		ID:              parser.ID,
		Name:            parser.Name,
		Enabled:         parser.Enabled,
		NotifierID:      parser.NotifierID,
		ConditionsMode:  parser.ConditionsMode,
		State:           parser.State,
		PayloadTemplate: parser.PayloadTemplate,
		MailboxIDs:      parser.MailboxIDs,
		Fields:          fields,
		Conditions:      conditions,
		Templates:       templates,
		CreatedAt:       parser.CreatedAt,
		UpdatedAt:       parser.UpdatedAt,
	}
}
