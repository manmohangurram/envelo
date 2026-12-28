package deliveryservice

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mohan9182/envelo/internal/repo"
)

func TestSendWebhookPostsThePayloadWithABearerToken(t *testing.T) {
	var gotPath, gotAuth, gotType, gotBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotType = r.Header.Get("Content-Type")
		gotBody = string(raw)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	notifier := repo.Notifier{Kind: "webhook", URL: server.URL + "/inbox"}
	result, err := NewSender().Send(context.Background(), notifier, "s3cret", []byte(`{"a":1}`))
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	if result.Status != http.StatusAccepted {
		t.Fatalf("status = %d", result.Status)
	}
	if gotPath != "/inbox" || gotAuth != "Bearer s3cret" {
		t.Fatalf("path/authorization = %q / %q", gotPath, gotAuth)
	}
	if gotType != "application/json" || gotBody != `{"a":1}` {
		t.Fatalf("type/body = %q / %q", gotType, gotBody)
	}
}

func TestSendNtfyPostsToServerAndTopic(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
	}))
	defer server.Close()

	notifier := repo.Notifier{Kind: "ntfy", URL: server.URL + "/", Topic: "envelo"}
	if _, err := NewSender().Send(context.Background(), notifier, "", []byte(`{}`)); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if gotPath != "/envelo" {
		t.Fatalf("path = %q", gotPath)
	}
}

func TestSendReportsANonTwoHundredAnswer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"error":"that document is not allowed"}`))
	}))
	defer server.Close()

	notifier := repo.Notifier{Kind: "webhook", URL: server.URL}
	result, err := NewSender().Send(context.Background(), notifier, "", []byte(`{}`))
	if err == nil {
		t.Fatal("a 422 was treated as success")
	}
	if result.Status != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d", result.Status)
	}
	if !strings.Contains(result.Body, "not allowed") {
		t.Fatalf("body = %q", result.Body)
	}
}

func TestSendKeepsTheResponseBodyShort(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(strings.Repeat("x", 5000)))
	}))
	defer server.Close()

	result, err := NewSender().Send(context.Background(), repo.Notifier{Kind: "webhook", URL: server.URL}, "", nil)
	if err == nil {
		t.Fatal("a 500 was treated as success")
	}
	if len(result.Body) > 500 {
		t.Fatalf("kept %d bytes of the response", len(result.Body))
	}
}

func TestSendRefusesAnIncompleteNotifier(t *testing.T) {
	if _, err := NewSender().Send(context.Background(), repo.Notifier{Kind: "ntfy", URL: "https://ntfy.sh"}, "", nil); err == nil {
		t.Fatal("an ntfy notifier with no topic sent")
	}
	if _, err := NewSender().Send(context.Background(), repo.Notifier{Kind: "carrier-pigeon", URL: "https://x.test"}, "", nil); err == nil {
		t.Fatal("an unknown notifier kind sent")
	}
}

func TestAFarSideAnswerIsMadeSafeToStore(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("bad \x1b[31mtoken\x00 here\nsecond line"))
	}))
	defer server.Close()

	result, err := NewSender().Send(context.Background(), repo.Notifier{Kind: "webhook", URL: server.URL}, "", nil)
	if err == nil {
		t.Fatal("a 400 was treated as success")
	}
	if strings.ContainsAny(result.Body, "\x1b\x00") {
		t.Fatalf("control characters survived: %q", result.Body)
	}
	if !strings.Contains(result.Body, "bad") || !strings.Contains(result.Body, "second line") {
		t.Fatalf("the readable part was lost: %q", result.Body)
	}
}
