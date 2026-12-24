package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Guliveer/twitch-miner-go/internal/constants"
	"github.com/Guliveer/twitch-miner-go/internal/model"
)

func watchHealthStream(now time.Time, progressAt time.Time) *model.Stream {
	stream := model.NewStream()
	stream.LastMinuteAttemptedAt = now
	stream.LastMinuteCreditedAt = now
	drop := model.NewDrop("drop-1", "Reward", nil, 60, now.Add(-time.Hour), now.Add(time.Hour))
	met := true
	drop.HasPreconditionsMet = &met
	campaign := model.NewCampaign("campaign-1", "Campaign", "ACTIVE", nil, now.Add(-time.Hour), now.Add(time.Hour), nil)
	campaign.Drops = []*model.Drop{drop}
	stream.Campaigns = []model.Campaign{*campaign}
	stream.ObserveDropCredit(drop.ID, 9, progressAt.Add(-time.Minute))
	stream.ObserveDropCredit(drop.ID, 10, progressAt)
	return stream
}

func watchHealthMonitoringStream(now time.Time) *model.Stream {
	stream := model.NewStream()
	stream.LastMinuteAttemptedAt = now
	stream.LastMinuteCreditedAt = now

	drop := model.NewDrop("drop-1", "Reward", nil, 60, now.Add(-time.Hour), now.Add(time.Hour))
	met := true
	drop.HasPreconditionsMet = &met
	campaign := model.NewCampaign("campaign-1", "Campaign", "ACTIVE", nil, now.Add(-time.Hour), now.Add(time.Hour), nil)
	campaign.Drops = []*model.Drop{drop}
	stream.Campaigns = []model.Campaign{*campaign}
	stream.ObserveDropCredit("drop-1", 10, now)
	return stream
}

func TestDeriveWatchStatus(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name     string
		online   bool
		stream   *model.Stream
		want     string
	}{
		{name: "offline", online: false, stream: watchHealthStream(now, now), want: "offline"},
		{name: "missing telemetry", online: true, stream: model.NewStream(), want: "unknown"},
		{name: "not watching", online: true, stream: watchHealthStream(now.Add(-constants.DropCreditStallThreshold-time.Minute), now), want: "not_watching"},
		{name: "awaiting response", online: true, stream: func() *model.Stream { s := watchHealthStream(now, now); s.LastMinuteCreditedAt = time.Time{}; return s }(), want: "awaiting_response"},
		{name: "monitoring", online: true, stream: watchHealthMonitoringStream(now), want: "monitoring"},
		{name: "healthy", online: true, stream: watchHealthStream(now, now.Add(-time.Minute)), want: "healthy"},
		{name: "stalled", online: true, stream: watchHealthStream(now, now.Add(-constants.DropCreditStallThreshold-time.Minute)), want: "stalled"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := deriveWatchStatus(tt.online, tt.stream, now); got != tt.want {
				t.Fatalf("deriveWatchStatus() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStreamersExposeWatchHealthWithoutTreatingSpadeAcceptanceAsProgress(t *testing.T) {
	now := time.Now()
	streamer := model.NewStreamer("channel")
	streamer.AccountUsername = "account"
	streamer.IsOnline = true
	streamer.Stream = watchHealthStream(now, now.Add(-time.Minute))
	streamer.Stream.LastMinuteCreditedAt = now

	s := NewAnalyticsServer(":0", newTestLogger(t), nil, "")
	s.SetStreamers([]*model.Streamer{streamer})

	rec := httptest.NewRecorder()
	s.srv.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/streamers", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var rows []streamerSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
		t.Fatalf("decoding response: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("expected one streamer, got %d", len(rows))
	}
	if rows[0].WatchStatus != "healthy" {
		t.Fatalf("expected healthy status from observed Drop progress, got %q", rows[0].WatchStatus)
	}
	if rows[0].LastWatchAcceptedAt.IsZero() || rows[0].LastWatchAttemptAt.IsZero() {
		t.Fatal("expected watch-event attempt and Spade response timestamps")
	}
	if len(rows[0].ActiveDrops) != 1 || !rows[0].ActiveDrops[0].ProgressObserved {
		t.Fatalf("expected an observed progress snapshot, got %+v", rows[0].ActiveDrops)
	}
	if rows[0].ActiveDrops[0].LastObservedMinutes != 10 {
		t.Fatalf("expected last observed Twitch progress of 10 minutes, got %d", rows[0].ActiveDrops[0].LastObservedMinutes)
	}
}
