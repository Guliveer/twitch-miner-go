package config

import "testing"

func TestDiagnoseReturnsNonBlockingWarnings(t *testing.T) {
	makePredictions := true
	maxWatch := 5
	streakWatch := 4
	cfg := &AccountConfig{
		Username:          "tester",
		MaxWatchStreams:   &maxWatch,
		StreakWatchStreams: &streakWatch,
		Priority:          []string{"DROPS", "DROPS", "ORDER"},
		BadgeWatcher:      BadgeWatcherConfig{Enabled: true, StreamerLimit: 1},
		StreamerDefaults: StreamerSettingsConfig{MakePredictions: &makePredictions},
		Streamers: []StreamerConfig{
			{Username: "one", Settings: &StreamerSettingsConfig{MakePredictions: &makePredictions}},
		},
	}

	if err := Validate(cfg); err != nil {
		t.Fatalf("advisory settings must not invalidate config: %v", err)
	}

	diagnostics := Diagnose(cfg)
	if len(diagnostics) < 5 {
		t.Fatalf("expected multiple actionable warnings, got %+v", diagnostics)
	}
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity != "warning" || diagnostic.Message == "" || diagnostic.Suggestion == "" {
			t.Errorf("incomplete diagnostic: %+v", diagnostic)
		}
	}
}

func TestDiagnoseWarnsWhenBadgesPriorityIsInactive(t *testing.T) {
	cfg := &AccountConfig{Username: "tester", Priority: []string{"BADGES"}}
	diagnostics := Diagnose(cfg)
	if len(diagnostics) != 1 || diagnostics[0].Field != "priority" {
		t.Fatalf("expected inactive BADGES priority warning, got %+v", diagnostics)
	}
}
