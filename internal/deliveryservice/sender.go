package deliveryservice

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/mohan9182/envelo/internal/repo"
)

const (
	requestTimeout = 10 * time.Second
	errorBodyLimit = 500
)

// Result is what the far side answered; Status is 0 when the request never got an
// answer.
type Result struct {
	Status int
	Body   string
}

// Sender posts a payload and never retries; retry policy belongs to one place.
type Sender struct {
	client *http.Client
}

func NewSender() *Sender {
	return &Sender{client: &http.Client{Timeout: requestTimeout}}
}

// Send posts one payload: any 2xx is success, anything else an error carrying the
// status and the start of the response body.
func (s *Sender) Send(ctx context.Context, notifier repo.Notifier, token string, payload []byte) (Result, error) {
	endpoint, err := endpointFor(notifier)
	if err != nil {
		return Result{}, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return Result{}, fmt.Errorf("building the request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("User-Agent", "envelo/0.1")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	response, err := s.client.Do(request)
	if err != nil {
		return Result{}, fmt.Errorf("sending to %s: %w", endpoint, err)
	}
	defer response.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(response.Body, errorBodyLimit))
	result := Result{Status: response.StatusCode, Body: readable(raw)}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return result, fmt.Errorf("%s answered %d: %s", endpoint, result.Status, result.Body)
	}
	return result, nil
}

// readable keeps a far side's answer safe to store and to show: control characters
// are dropped, and the text is capped.
func readable(raw []byte) string {
	var out strings.Builder
	for _, char := range string(raw) {
		switch {
		case char == '\n' || char == '\r' || char == '\t':
			out.WriteByte(' ')
		case char < 0x20 || char == 0x7f:
			// Dropped: a control character carries no information to a human.
		default:
			out.WriteRune(char)
		}
	}

	text := strings.TrimSpace(out.String())
	for len(text) > errorBodyLimit {
		text = text[:len(text)-1]
	}
	return strings.TrimSpace(strings.ToValidUTF8(text, ""))
}

// endpointFor is where the two notifier kinds meet one contract: ntfy stores a server
// and a topic, a webhook stores the whole URL.
func endpointFor(notifier repo.Notifier) (string, error) {
	switch notifier.Kind {
	case "ntfy":
		if notifier.URL == "" || notifier.Topic == "" {
			return "", fmt.Errorf("the ntfy notifier has no server or topic")
		}
		return strings.TrimRight(notifier.URL, "/") + "/" + notifier.Topic, nil
	case "webhook":
		if notifier.URL == "" {
			return "", fmt.Errorf("the webhook notifier has no URL")
		}
		return notifier.URL, nil
	default:
		return "", fmt.Errorf("unknown notifier kind %q", notifier.Kind)
	}
}
