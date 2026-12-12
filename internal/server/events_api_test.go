package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
