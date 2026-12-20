package server

import (
	"net/http"
	"runtime"
	"time"

	"github.com/Guliveer/twitch-miner-go/internal/model"
)

type runtimeMetrics struct {
	UptimeSeconds  float64 `json:"uptime_seconds"`
	Goroutines     int     `json:"goroutines"`
	HeapAllocBytes uint64  `json:"heap_alloc_bytes"`
	HeapInUseBytes uint64  `json:"heap_in_use_bytes"`
	SysBytes       uint64  `json:"sys_bytes"`
	NumGC          uint32  `json:"num_gc"`
	ActiveAccounts int     `json:"active_accounts"`
	TotalStreamers int     `json:"total_streamers"`
	OnlineStreamers int    `json:"online_streamers"`
}

func (s *AnalyticsServer) handleRuntime(w http.ResponseWriter, _ *http.Request) {
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)

	s.mu.RLock()
	startedAt := s.startedAt
	minerCount := s.minerCountFunc
	s.mu.RUnlock()

	metrics := runtimeMetrics{
		Goroutines:     runtime.NumGoroutine(),
		HeapAllocBytes: memory.HeapAlloc,
		HeapInUseBytes: memory.HeapInuse,
		SysBytes:       memory.Sys,
		NumGC:          memory.NumGC,
	}
	if !startedAt.IsZero() {
		metrics.UptimeSeconds = time.Since(startedAt).Seconds()
	}

	streamers := s.getStreamers()
	accounts := make(map[string]struct{})
	for _, streamer := range streamers {
		if streamer == nil {
			continue
		}
		streamer.Mu.RLock()
		metrics.TotalStreamers++
		if streamer.IsOnline {
			metrics.OnlineStreamers++
		}
		if streamer.AccountUsername != "" {
			accounts[streamer.AccountUsername] = struct{}{}
		}
		streamer.Mu.RUnlock()
	}

	metrics.ActiveAccounts = len(accounts)
	if minerCount != nil {
		metrics.ActiveAccounts = minerCount()
	}

	writeJSON(w, http.StatusOK, metrics)
}

var _ = model.Streamer{}
