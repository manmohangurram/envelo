package deliveryservice

import (
	"encoding/json"
	"strings"
	"testing"
)

func sampleContext() Context {
	return Context{
		ParserID:    "p1",
		ParserName:  "IDFC card spend",
		MessageID:   "m1",
		MessageMail: "<abc@idfc>",
		From:        "alerts@idfcfirstbank.com",
		To:          "me@example.com",
		Cc:          "",
		Subject:     `Card "used" at AMAZON`,
		SentAt:      "2026-11-29T05:44:00Z",
		ReceivedAt:  "2026-11-29T11:14:00Z",
		Mailbox:     "IDFC",
		Data:        map[string]string{"amount": "4,500.00", "merchant": "AMAZON"},
	}
}

func decode(t *testing.T, payload []byte) map[string]any {
	t.Helper()
	var decoded map[string]any
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("payload is not a JSON object: %v (%s)", err, payload)
	}
	return decoded
}

func TestRenderTheWebhookDefault(t *testing.T) {
	template := `{
  "parser": { "id": "{{parser.id}}", "name": "{{parser.name}}" },
  "message": { "id": "{{message.id}}", "subject": "{{message.subject}}" },
  "data": {{data}}
}`

	payload, err := Render(template, sampleContext())
	if err != nil {
		t.Fatalf("Render: %v", err)
	}

	decoded := decode(t, payload)
	parser := decoded["parser"].(map[string]any)
	if parser["name"] != "IDFC card spend" {
		t.Fatalf("parser = %v", parser)
	}

	// The subject carries quotes, so this also proves escaping works.
	message := decoded["message"].(map[string]any)
	if message["subject"] != `Card "used" at AMAZON` {
		t.Fatalf("subject = %v", message["subject"])
	}

	data := decoded["data"].(map[string]any)
	if data["amount"] != "4,500.00" || data["merchant"] != "AMAZON" {
		t.Fatalf("data = %v", data)
	}
}

func TestRenderAWholeLiteralStaysTheSameType(t *testing.T) {
	payload, err := Render(`{"amount": "{{data.amount}}", "note": "{{message.cc}}"}`,
		sampleContext())
	if err != nil {
		t.Fatalf("Render: %v", err)
	}

	decoded := decode(t, payload)
	if decoded["amount"] != "4,500.00" {
		t.Fatalf("amount = %v", decoded["amount"])
	}
	// A missing header substitutes as an empty string, not as an error.
	if decoded["note"] != "" {
		t.Fatalf("note = %v", decoded["note"])
	}
}

func TestRenderInsideALargerStringIsTextual(t *testing.T) {
	payload, err := Render(`{"line": "Total: {{data.amount}} INR from {{data.merchant}}"}`,
		sampleContext())
	if err != nil {
		t.Fatalf("Render: %v", err)
	}

	decoded := decode(t, payload)
	if decoded["line"] != "Total: 4,500.00 INR from AMAZON" {
		t.Fatalf("line = %v", decoded["line"])
	}
}

func TestRenderEscapesAValueInsideAString(t *testing.T) {
	ctx := sampleContext()
	ctx.Data["merchant"] = `A "quoted" shop` + "\nsecond line"

	payload, err := Render(`{"merchant": "{{data.merchant}}"}`, ctx)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if !strings.Contains(string(payload), `\"quoted\"`) || !strings.Contains(string(payload), `\n`) {
		t.Fatalf("the value was not escaped: %s", payload)
	}
	if decoded := decode(t, payload); decoded["merchant"] != ctx.Data["merchant"] {
		t.Fatalf("round trip lost the value: %v", decoded["merchant"])
	}
}

func TestRenderRefusesAMissingDataKey(t *testing.T) {
	_, err := Render(`{"x": "{{data.tax}}"}`,
		sampleContext())
	if err == nil {
		t.Fatal("a missing data key rendered")
	}
	if !strings.Contains(err.Error(), "data.tax") {
		t.Fatalf("error does not name the field: %v", err)
	}
}

func TestRenderRefusesAnUnknownPlaceholder(t *testing.T) {
	if _, err := Render(`{"x": "{{nope}}"}`, sampleContext()); err == nil {
		t.Fatal("an unknown placeholder rendered")
	}
}

func TestRenderRefusesSomethingThatWillNotParse(t *testing.T) {
	if _, err := Render(`{"x": "unclosed`, sampleContext()); err == nil {
		t.Fatal("an unparsable payload rendered")
	}
}

func TestRenderAnEmptyDocumentIsStillAnObject(t *testing.T) {
	ctx := sampleContext()
	ctx.Data = nil

	payload, err := Render(`{"data": "{{data}}"}`, ctx)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	// A quoted whole-literal becomes a JSON value, so this is an object, not a
	// string containing braces.
	if string(payload) != `{"data": {}}` {
		t.Fatalf("payload = %s", payload)
	}
}

func TestValidatePayloadAcceptsEveryKnownPlaceholder(t *testing.T) {
	template := `{
  "parser": { "id": "{{parser.id}}", "name": "{{parser.name}}" },
  "message": {
    "id": "{{message.id}}",
    "messageId": "{{message.messageId}}",
    "from": "{{message.from}}",
    "to": "{{message.to}}",
    "cc": "{{message.cc}}",
    "subject": "{{message.subject}}",
    "sentAt": "{{message.sentAt}}",
    "receivedAt": "{{message.receivedAt}}",
    "mailbox": "{{message.mailbox}}"
  },
  "data": {{data}},
  "amount": "{{data.amount}}"
}`
	if err := ValidatePayload(template, []string{"amount"}); err != nil {
		t.Fatalf("ValidatePayload refused a valid template: %v", err)
	}
	// Everything it accepts must also render, or the two halves have drifted.
	if _, err := Render(template, sampleContext()); err != nil {
		t.Fatalf("a payload that passed validation did not render: %v", err)
	}
}

func TestValidatePayloadRefusesWhatItCannotRender(t *testing.T) {
	cases := []struct {
		name     string
		template string
	}{
		{"an unknown namespace", `{"x": "{{mailbox.name}}"}`},
		{"an unknown message field", `{"x": "{{message.bogus}}"}`},
		{"an undeclared field", `{"x": "{{data.tax}}"}`},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if err := ValidatePayload(testCase.template, []string{"amount"}); err == nil {
				t.Fatal("a payload that cannot render was accepted")
			}
		})
	}
}

func TestMessagePlaceholdersCarryTheStoredEnvelope(t *testing.T) {
	template := `{"folder": "{{message.folder}}", "uid": "{{message.uid}}", "mailbox": "{{message.mailbox}}", "sentAt": "{{message.sentAt}}"}`

	context := sampleContext()
	context.Folder = "Bills"
	context.UID = 42

	payload, err := Render(template, context)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	decoded := decode(t, payload)
	if decoded["folder"] != "Bills" || decoded["uid"] != "42" || decoded["mailbox"] != "IDFC" {
		t.Fatalf("payload = %v", decoded)
	}
	if decoded["sentAt"] != "2026-11-29T05:44:00Z" {
		t.Fatalf("sentAt = %v, want the stored UTC value", decoded["sentAt"])
	}

	if err := ValidatePayload(template, nil); err != nil {
		t.Fatalf("ValidatePayload refused the new placeholders: %v", err)
	}
}
