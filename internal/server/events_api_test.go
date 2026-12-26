package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Guliveer/twitch-miner-go/internal/model"
)

func TestEventLogsIncludeLastAt(t *testing.T) {
	s := NewAnalyticsServer(":0", newTestLogger(t), nil, "")

	streamer := model.NewStreamer("channel")
	streamer.AccountUsername = "account"
	streamer.DisplayName = "Channel"
	streamer.UpdateHistory("GAIN_FOR_WATCH_STREAK", 0, 1)

	before := time.Now().Add(-time.Second)
	s.SetStreamers([]*model.Streamer{streamer})

	rec := httptest.NewRecorder()
	s.srv.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/events", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var entries []eventLogEntry
	if err := json.Unmarshal(rec.Body.Bytes(), &entries); err != nil {
		t.Fatalf("decoding response: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Event != "GAIN_FOR_WATCH_STREAK" || entries[0].Count != 1 {
		t.Fatalf("unexpected entry: %+v", entries[0])
	}
	if entries[0].LastAt.Before(before) || entries[0].LastAt.After(time.Now()) {
		t.Fatalf("unexpected last_at: %v", entries[0].LastAt)
	}
}

func TestEventLogsEmptyHistoryHasNoLastAt(t *testing.T) {
	s := NewAnalyticsServer(":0", newTestLogger(t), nil, "")

	streamer := model.NewStreamer("channel")
	streamer.AccountUsername = "account"
	s.SetStreamers([]*model.Streamer{streamer})

	rec := httptest.NewRecorder()
	s.srv.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/events", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var entries []eventLogEntry
	if err := json.Unmarshal(rec.Body.Bytes(), &entries); err != nil {
		t.Fatalf("decoding response: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected no entries, got %d", len(entries))
	}
}


func TestEventLogsTimeRangeFiltersEntries(t *testing.T) {
	s := NewAnalyticsServer(":0", newTestLogger(t), nil, "")

	streamer := model.NewStreamer("channel")
	streamer.AccountUsername = "account"
	streamer.UpdateHistory("GAIN_FOR_WATCH", 10, 1)
	streamer.UpdateHistory("BET_WIN", 20, 1)
	streamer.History["GAIN_FOR_WATCH"].LastAt = time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	streamer.History["BET_WIN"].LastAt = time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	s.SetStreamers([]*model.Streamer{streamer})

	req := httptest.NewRequest(http.MethodGet, "/api/events?from=2026-12-19T09:00:00Z&to=2026-12-19T11:00:00Z", nil)
	rec := httptest.NewRecorder()
	s.srv.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var entries []eventLogEntry
	if err := json.Unmarshal(rec.Body.Bytes(), &entries); err != nil {
		t.Fatalf("decoding response: %v", err)
	}
	if len(entries) != 1 || entries[0].Event != "GAIN_FOR_WATCH" {
		t.Fatalf("expected only the event inside the time range, got %+v", entries)
	}
}

func TestEventLogsCSVExportUsesActiveFilters(t *testing.T) {
	s := NewAnalyticsServer(":0", newTestLogger(t), nil, "")

	first := model.NewStreamer("first")
	first.AccountUsername = "account-one"
	first.UpdateHistory("GAIN_FOR_WATCH", 10, 1)
	second := model.NewStreamer("second")
	second.AccountUsername = "account-two"
	second.UpdateHistory("BET_WIN", 20, 1)
	s.SetStreamers([]*model.Streamer{first, second})

	rec := httptest.NewRecorder()
	s.srv.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/events?account=account-one&format=csv", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/csv") {
		t.Fatalf("expected CSV content type, got %q", got)
	}
	if !strings.Contains(rec.Body.String(), "account-one") || strings.Contains(rec.Body.String(), "account-two") {
		t.Fatalf("CSV export did not preserve the active account filter: %s", rec.Body.String())
	}
}

func TestEventLogsRejectInvalidTimeRange(t *testing.T) {
	s := NewAnalyticsServer(":0", newTestLogger(t), nil, "")

	for _, query := range []string{
		"from=not-a-time",
		"from=2026-12-20T00:00:00Z&to=2026-12-19T00:00:00Z",
	} {
		rec := httptest.NewRecorder()
		s.srv.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/events?"+query, nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("query %q: expected 400, got %d", query, rec.Code)
		}
	}
}

func TestEventLogsPaginationReturnsBoundedPage(t *testing.T) {
	s := NewAnalyticsServer(":0", newTestLogger(t), nil, "")

	streamer := model.NewStreamer("channel")
	streamer.AccountUsername = "account"
	streamer.UpdateHistory("GAIN_FOR_WATCH", 10, 1)
	streamer.UpdateHistory("BET_WIN", 20, 1)
	s.SetStreamers([]*model.Streamer{streamer})

	rec := httptest.NewRecorder()
	s.srv.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/events?limit=1&offset=0", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var page paginatedResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("decoding response: %v", err)
	}
	if page.Total != 2 || page.Limit != 1 {
		t.Fatalf("unexpected pagination metadata: %+v", page)
	}
}
