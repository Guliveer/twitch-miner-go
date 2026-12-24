package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Guliveer/twitch-miner-go/internal/model"
)

func TestRuntimeMetricsExposeProcessAndMinerCounts(t *testing.T) {
	s := NewAnalyticsServer(":0", newTestLogger(t), nil, "")
	s.SetMinerCountFunc(func() int { return 3 })

	first := model.NewStreamer("first")
	first.AccountUsername = "account-one"
	first.IsOnline = true
	second := model.NewStreamer("second")
	second.AccountUsername = "account-two"
	s.SetStreamers([]*model.Streamer{first, second})

	rec := httptest.NewRecorder()
	s.srv.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/runtime", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var metrics runtimeMetrics
	if err := json.Unmarshal(rec.Body.Bytes(), &metrics); err != nil {
		t.Fatalf("decoding response: %v", err)
	}
	if metrics.UptimeSeconds < 0 || metrics.Goroutines < 1 {
		t.Fatalf("expected valid process uptime and goroutine count, got %+v", metrics)
	}
	if metrics.HeapAllocBytes == 0 || metrics.HeapInUseBytes == 0 || metrics.SysBytes == 0 {
		t.Fatalf("expected process memory metrics, got %+v", metrics)
	}
	if metrics.ActiveAccounts != 3 {
		t.Fatalf("expected active account count from manager, got %d", metrics.ActiveAccounts)
	}
	if metrics.TotalStreamers != 2 || metrics.OnlineStreamers != 1 {
		t.Fatalf("unexpected streamer counts: %+v", metrics)
	}
}

func TestRuntimeMetricsCountDistinctAccountsWithoutManager(t *testing.T) {
	s := NewAnalyticsServer(":0", newTestLogger(t), nil, "")
	first := model.NewStreamer("first")
	first.AccountUsername = "account"
	second := model.NewStreamer("second")
	second.AccountUsername = "account"
	third := model.NewStreamer("third")
	third.AccountUsername = "other"
	s.SetStreamers([]*model.Streamer{first, second, third})

	rec := httptest.NewRecorder()
	s.srv.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/runtime", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var metrics runtimeMetrics
	if err := json.Unmarshal(rec.Body.Bytes(), &metrics); err != nil {
		t.Fatalf("decoding response: %v", err)
	}
	if metrics.ActiveAccounts != 2 {
		t.Fatalf("expected two distinct accounts, got %d", metrics.ActiveAccounts)
	}
}
