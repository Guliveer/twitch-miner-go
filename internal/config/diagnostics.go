package config

import (
	"strconv"
	"strings"

	"github.com/Guliveer/twitch-miner-go/internal/model"
)

// Diagnostic describes a non-blocking configuration concern.
type Diagnostic struct {
	Field      string `json:"field"`
	Severity   string `json:"severity"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion,omitempty"`
}

// Diagnose reports suspicious or ineffective settings without rejecting an
// otherwise valid configuration.
func Diagnose(cfg *AccountConfig) []Diagnostic {
	if cfg == nil {
		return nil
	}

	diagnostics := make([]Diagnostic, 0)
	add := func(field, message, suggestion string) {
		diagnostics = append(diagnostics, Diagnostic{
			Field:      field,
			Severity:   "warning",
			Message:    message,
			Suggestion: suggestion,
		})
	}

	if cfg.MaxWatchStreams != nil && *cfg.MaxWatchStreams > 2 {
		add("max_watch_streams",
			"Values above 2 may not produce additional Twitch watch credit because Twitch typically credits only a small number of concurrent streams.",
			"Use 2 unless you are intentionally testing a wider watch set.")
	}
	if cfg.StreakWatchStreams != nil && *cfg.StreakWatchStreams > 2 {
		add("streak_watch_streams",
			"Values above 2 may reduce watch-streak reliability because Twitch typically credits only a small number of concurrent streams.",
			"Use 2 or less.")
	}
	if cfg.MaxWatchStreams != nil && *cfg.MaxWatchStreams > 0 &&
		cfg.StreakWatchStreams != nil && *cfg.StreakWatchStreams > *cfg.MaxWatchStreams {
		add("streak_watch_streams",
			"streak_watch_streams exceeds max_watch_streams, so the configured streak watch set cannot be reached.",
			"Set streak_watch_streams to max_watch_streams or lower.")
	}

	hasBadgesPriority := false
	validPriorities := make(map[string]struct{})
	for _, priority := range model.AllPriorities() {
		validPriorities[priority.String()] = struct{}{}
	}
	seenPriorities := make(map[string]struct{}, len(cfg.Priority))
	duplicateWarned := false
	for _, priority := range cfg.Priority {
		normalized := strings.ToUpper(strings.TrimSpace(priority))
		if normalized == "BADGES" {
			hasBadgesPriority = true
		}
		if normalized == "" {
			continue
		}
		if _, exists := validPriorities[normalized]; !exists {
			add("priority", "Unknown priority entry: "+normalized+".", "Choose one of the supported priorities.")
		}
		if _, exists := seenPriorities[normalized]; exists && !duplicateWarned {
			add("priority", "The priority list contains duplicate entries: "+normalized+".", "Keep each priority only once.")
			duplicateWarned = true
		}
		seenPriorities[normalized] = struct{}{}
	}
	if cfg.BadgeWatcher.Enabled && !hasBadgesPriority {
		add("badge_watcher",
			"badge_watcher is enabled, but BADGES is missing from priority, so discovered badge channels may not receive a watch slot.",
			"Add BADGES to priority, preferably near the top.")
	}
	if !cfg.BadgeWatcher.Enabled && hasBadgesPriority {
		add("priority",
			"BADGES is present in priority while badge_watcher is disabled, so this priority currently has no effect.",
			"Enable badge_watcher or remove BADGES from priority.")
	}

	if cfg.StreamerDefaults.MakePredictions != nil &&
		*cfg.StreamerDefaults.MakePredictions && cfg.StreamerDefaults.Bet == nil {
		add("streamer_defaults.bet",
			"Predictions are enabled in streamer_defaults, but no default bet settings are configured.",
			"Add streamer_defaults.bet or disable make_predictions.")
	}
	for i, streamer := range cfg.Streamers {
		if streamer.Settings == nil || streamer.Settings.MakePredictions == nil ||
			!*streamer.Settings.MakePredictions || streamer.Settings.Bet != nil {
			continue
		}
		add("streamers["+strconv.Itoa(i)+"].settings.bet",
			"Predictions are enabled for this streamer, but no bet settings are configured.",
			"Add per-streamer bet settings or disable make_predictions.")
	}

	return diagnostics
}
