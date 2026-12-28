package server

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/mohan9182/envelo/internal/repo"
)

func seedTiedMessages(t *testing.T, h *harness, mailboxID string, count int) []string {
	t.Helper()
	stamp := "2026-12-18T10:00:00Z"
	ids := make([]string, 0, count)
	for index := 1; index <= count; index++ {
		id := "m-" + string(rune('0'+index))
		ids = append(ids, id)
		inserted, err := h.messages.Insert(t.Context(), repo.Message{
			ID:          id,
			MailboxID:   mailboxID,
			Folder:      "INBOX",
			UIDValidity: 1,
			UID:         uint32(index),
			MessageID:   id + "@test",
			From:        "alerts@test",
			To:          "me@test",
			Subject:     "Message " + id,
			SentAt:      stamp,
			ReceivedAt:  stamp,
			StoredAt:    stamp,
		})
		if err != nil || !inserted {
			t.Fatalf("seed message %s: inserted=%v err=%v", id, inserted, err)
		}
	}
	return ids
}

type listPage struct {
	ids     []string
	total   float64
	next    string
	prev    string
	hasNext bool
	hasPrev bool
	status  int
	body    map[string]any
}

func getListPage(t *testing.T, h *harness, path, field string) listPage {
	t.Helper()
	res, body := h.do(t, http.MethodGet, path, nil)
	page := listPage{status: res.StatusCode, body: body}
	if total, ok := body["total"].(float64); ok {
		page.total = total
	}
	if next, ok := body["nextCursor"].(string); ok {
		page.next = next
		page.hasNext = true
	}
	if prev, ok := body["prevCursor"].(string); ok {
		page.prev = prev
		page.hasPrev = true
	}
	rows, _ := body[field].([]any)
	for _, row := range rows {
		item, _ := row.(map[string]any)
		id, _ := item["id"].(string)
		page.ids = append(page.ids, id)
	}
	return page
}

func withCursor(path, cursor string) string {
	return path + "&cursor=" + url.QueryEscape(cursor)
}

func TestMessageCursorWalksBothWays(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)
	mailboxID := createMailboxID(t, h)
	seedTiedMessages(t, h, mailboxID, 5)

	first := getListPage(t, h, "/api/messages?limit=2", "messages")
	if first.status != http.StatusOK || first.total != 5 {
		t.Fatalf("first page = %d total=%v", first.status, first.total)
	}
	if want := []string{"m-5", "m-4"}; !equalStrings(first.ids, want) {
		t.Fatalf("first ids = %v, want %v", first.ids, want)
	}
	if !first.hasNext || first.hasPrev {
		t.Fatalf("first cursors next=%v prev=%v", first.hasNext, first.hasPrev)
	}

	second := getListPage(t, h, withCursor("/api/messages?limit=2", first.next), "messages")
	if want := []string{"m-3", "m-2"}; !equalStrings(second.ids, want) {
		t.Fatalf("second ids = %v, want %v", second.ids, want)
	}
	if !second.hasNext || !second.hasPrev || second.total != 5 {
		t.Fatalf("second cursors next=%v prev=%v total=%v", second.hasNext, second.hasPrev, second.total)
	}

	third := getListPage(t, h, withCursor("/api/messages?limit=2", second.next), "messages")
	if want := []string{"m-1"}; !equalStrings(third.ids, want) {
		t.Fatalf("third ids = %v, want %v", third.ids, want)
	}
	if third.hasNext || !third.hasPrev {
		t.Fatalf("third cursors next=%v prev=%v", third.hasNext, third.hasPrev)
	}

	backToSecond := getListPage(t, h, withCursor("/api/messages?limit=2", third.prev), "messages")
	if !equalStrings(backToSecond.ids, second.ids) {
		t.Fatalf("back to second ids = %v, want %v", backToSecond.ids, second.ids)
	}
	if !backToSecond.hasNext || !backToSecond.hasPrev {
		t.Fatalf("back to second cursors next=%v prev=%v", backToSecond.hasNext, backToSecond.hasPrev)
	}

	backToFirst := getListPage(t, h, withCursor("/api/messages?limit=2", backToSecond.prev), "messages")
	if !equalStrings(backToFirst.ids, first.ids) {
		t.Fatalf("back to first ids = %v, want %v", backToFirst.ids, first.ids)
	}
	if backToFirst.hasPrev || !backToFirst.hasNext {
		t.Fatalf("back to first cursors next=%v prev=%v", backToFirst.hasNext, backToFirst.hasPrev)
	}
}

func TestMessageCursorIgnoresOffsetAndRejectsGarbage(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)
	mailboxID := createMailboxID(t, h)
	seedTiedMessages(t, h, mailboxID, 3)

	first := getListPage(t, h, "/api/messages?limit=1", "messages")
	page := getListPage(t, h, withCursor("/api/messages?limit=1&offset=99", first.next), "messages")
	if want := []string{"m-2"}; !equalStrings(page.ids, want) {
		t.Fatalf("cursor page with offset = %v, want %v", page.ids, want)
	}

	res, body := h.do(t, http.MethodGet, "/api/messages?cursor=not-a-cursor", nil)
	if res.StatusCode != http.StatusBadRequest || body["code"] != "invalid_cursor" {
		t.Fatalf("garbage cursor = %d (%v)", res.StatusCode, body)
	}
}

func TestMatchCursorWalksBothWays(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)
	mailboxID := createMailboxID(t, h)
	notifierID := createNotifierID(t, h, "http://127.0.0.1:9/never")
	parserID := createParserID(t, h, mailboxID, notifierID)
	seedTiedMessages(t, h, mailboxID, 3)

	created := "2026-12-18T10:00:00Z"
	for index, messageID := range []string{"m-1", "m-2", "m-3"} {
		id := "match-" + string(rune('1'+index))
		inserted, err := h.matches.Insert(t.Context(), repo.Match{
			ID:          id,
			ParserID:    parserID,
			MessageID:   messageID,
			Status:      "DELIVERED",
			Document:    `{"amount":"1"}`,
			TiedWith:    `[]`,
			Diagnostics: `[]`,
			Attempts:    1,
			CreatedAt:   created,
		})
		if err != nil || !inserted {
			t.Fatalf("seed match %s: inserted=%v err=%v", id, inserted, err)
		}
	}

	first := getListPage(t, h, "/api/matches?limit=2", "matches")
	if want := []string{"match-3", "match-2"}; !equalStrings(first.ids, want) {
		t.Fatalf("first ids = %v, want %v", first.ids, want)
	}
	if !first.hasNext || first.hasPrev {
		t.Fatalf("first cursors next=%v prev=%v", first.hasNext, first.hasPrev)
	}

	second := getListPage(t, h, withCursor("/api/matches?limit=2", first.next), "matches")
	if want := []string{"match-1"}; !equalStrings(second.ids, want) {
		t.Fatalf("second ids = %v, want %v", second.ids, want)
	}
	if second.hasNext || !second.hasPrev {
		t.Fatalf("second cursors next=%v prev=%v", second.hasNext, second.hasPrev)
	}

	back := getListPage(t, h, withCursor("/api/matches?limit=2", second.prev), "matches")
	if !equalStrings(back.ids, first.ids) {
		t.Fatalf("back ids = %v, want %v", back.ids, first.ids)
	}
	if back.hasPrev || !back.hasNext {
		t.Fatalf("back cursors next=%v prev=%v", back.hasNext, back.hasPrev)
	}

	res, body := h.do(t, http.MethodGet, "/api/matches?cursor=%25%25", nil)
	if res.StatusCode != http.StatusBadRequest || body["code"] != "invalid_cursor" {
		t.Fatalf("garbage match cursor = %d (%v)", res.StatusCode, body)
	}
}

func TestParserCursorWalksBothWays(t *testing.T) {
	h := newHarness(t)
	setupAccount(t, h)
	mailboxID := createMailboxID(t, h)
	notifierID := seedNotifier(t, h)
	for _, name := range []string{"Echo", "Alpha", "Charlie", "Bravo", "Delta"} {
		body := parserBody(mailboxID, notifierID)
		body["name"] = name
		res, decoded := h.do(t, http.MethodPost, "/api/parsers", body)
		if res.StatusCode != http.StatusCreated {
			t.Fatalf("create parser %s = %d (%v)", name, res.StatusCode, decoded)
		}
	}

	fetch := func(path string) (names []string, next, prev string, total float64) {
		t.Helper()
		res, body := h.do(t, http.MethodGet, path, nil)
		if res.StatusCode != http.StatusOK {
			t.Fatalf("list %s = %d (%v)", path, res.StatusCode, body)
		}
		total, _ = body["total"].(float64)
		next, _ = body["nextCursor"].(string)
		prev, _ = body["prevCursor"].(string)
		rows, _ := body["parsers"].([]any)
		for _, row := range rows {
			parser, _ := row.(map[string]any)
			name, _ := parser["name"].(string)
			names = append(names, name)
		}
		return names, next, prev, total
	}

	first, firstNext, firstPrev, total := fetch("/api/parsers?limit=2")
	if !equalStrings(first, []string{"Alpha", "Bravo"}) || total != 5 {
		t.Fatalf("first = %v total=%v", first, total)
	}
	if firstNext == "" || firstPrev != "" {
		t.Fatalf("first cursors next=%q prev=%q", firstNext, firstPrev)
	}

	second, secondNext, secondPrev, _ := fetch("/api/parsers?limit=2&cursor=" + url.QueryEscape(firstNext))
	if !equalStrings(second, []string{"Charlie", "Delta"}) {
		t.Fatalf("second = %v", second)
	}
	if secondNext == "" || secondPrev == "" {
		t.Fatalf("second cursors next=%q prev=%q", secondNext, secondPrev)
	}

	third, thirdNext, thirdPrev, _ := fetch("/api/parsers?limit=2&cursor=" + url.QueryEscape(secondNext))
	if !equalStrings(third, []string{"Echo"}) {
		t.Fatalf("third = %v", third)
	}
	if thirdNext != "" || thirdPrev == "" {
		t.Fatalf("third cursors next=%q prev=%q", thirdNext, thirdPrev)
	}

	back, backNext, backPrev, _ := fetch("/api/parsers?limit=2&cursor=" + url.QueryEscape(thirdPrev))
	if !equalStrings(back, second) {
		t.Fatalf("back = %v, want %v", back, second)
	}
	if backNext == "" || backPrev == "" {
		t.Fatalf("back cursors next=%q prev=%q", backNext, backPrev)
	}
	firstAgain, _, firstAgainPrev, _ := fetch("/api/parsers?limit=2&cursor=" + url.QueryEscape(backPrev))
	if !equalStrings(firstAgain, first) || firstAgainPrev != "" {
		t.Fatalf("first again = %v prev=%q", firstAgain, firstAgainPrev)
	}

	res, body := h.do(t, http.MethodGet, "/api/parsers?cursor=%25%25", nil)
	if res.StatusCode != http.StatusBadRequest || body["code"] != "invalid_cursor" {
		t.Fatalf("garbage parser cursor = %d (%v)", res.StatusCode, body)
	}
}

func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for index := range got {
		if got[index] != want[index] {
			return false
		}
	}
	return true
}
