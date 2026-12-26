package twitch

import (
	"time"

	"github.com/Guliveer/twitch-miner-go/internal/constants"
	"github.com/Guliveer/twitch-miner-go/internal/model"
)

// detectStalledDropCredit cools down streamers whose watched drops stopped
// advancing.
//
// Twitch acknowledges minute-watched events it does not count, so spade
// acceptance alone cannot prove the account is being credited. Drop progress
// comes from inventory and only moves when watch time is actually counted,
// which makes it the reliable signal.
//
// Progress is account-wide, not per channel, so two watched streamers sharing
// a campaign would make an advancing drop look like credit for both. Only
// campaigns matched to a single watched streamer are used, where a missed
// advance can be attributed to that streamer. Streamers that are not being
// watched right now cannot earn credit, so they do not count as sharing.
func (c *Client) detectStalledDropCredit(streamers []*model.Streamer, now time.Time) {
	matched := make(map[string]int, len(streamers))
	for _, streamer := range streamers {
		streamer.Mu.RLock()
		if streamer.Settings != nil && streamer.Settings.ClaimDrops && beingWatched(streamer.Stream, now) {
			for i := range streamer.Stream.Campaigns {
				matched[streamer.Stream.Campaigns[i].ID]++
			}
		}
		streamer.Mu.RUnlock()
	}

	for _, streamer := range streamers {
		streamer.Mu.Lock()
		if streamer.Settings == nil || !streamer.Settings.ClaimDrops {
			streamer.Mu.Unlock()
			continue
		}
		drop, idle := stalledDropCredit(streamer, matched, now)
		if drop != nil {
			streamer.Stream.StalledCooldownUntil = now.Add(constants.StalledCooldownDuration)
		}
		username := streamer.Username
		streamer.Mu.Unlock()

		if drop != nil {
			c.Log.Warn("Streamer drops stopped advancing, cooling down",
				"streamer", username,
				"drop", drop.Name,
				"progress", drop.ProgressBar(),
				"stalled_for", idle.Round(time.Minute))
		}
	}
}

// stalledDropCredit returns the drop whose progress has not moved for longer
// than DropCreditStallThreshold while the streamer was still being watched.
func stalledDropCredit(streamer *model.Streamer, matched map[string]int, now time.Time) (*model.Drop, time.Duration) {
	// Without a recent attempt the channel was not being watched, so a frozen
	// drop says nothing about its credit.
	if !beingWatched(streamer.Stream, now) {
		return nil, 0
	}
	cooldownActive := now.Before(streamer.Stream.StalledCooldownUntil)
	cooldownStartedAt := streamer.Stream.StalledCooldownUntil.Add(-constants.StalledCooldownDuration)
	progressResumed := false
	var stalledDrop *model.Drop
	var stalledFor time.Duration

	for i := range streamer.Stream.Campaigns {
		campaign := &streamer.Stream.Campaigns[i]
		if matched[campaign.ID] != 1 {
			continue
		}
		for _, drop := range campaign.Drops {
			if drop == nil || !drop.AwaitingWatchCredit(now) {
				continue
			}
			idle := streamer.Stream.ObserveDropCredit(drop.ID, drop.CurrentMinutesWatched, now)
			_, progressAt, advanced, observed := streamer.Stream.DropCreditSnapshot(drop.ID)
			if cooldownActive && observed && advanced && progressAt.After(cooldownStartedAt) {
				progressResumed = true
			}
			if idle > constants.DropCreditStallThreshold && stalledDrop == nil {
				stalledDrop = drop
				stalledFor = idle
			}
		}
	}

	if cooldownActive {
		if !progressResumed {
			return nil, 0
		}
		streamer.Stream.StalledCooldownUntil = time.Time{}
	}
	return stalledDrop, stalledFor
}

// beingWatched reports whether minute-watched events are flowing for the
// streamer right now, which is what makes a frozen drop evidence of missing
// credit rather than of a channel that was simply left alone.
func beingWatched(stream *model.Stream, now time.Time) bool {
	if stream.LastMinuteAttemptedAt.IsZero() || stream.LastMinuteCreditedAt.IsZero() {
		return false
	}
	return now.Sub(stream.LastMinuteAttemptedAt) <= constants.DropCreditStallThreshold &&
		now.Sub(stream.LastMinuteCreditedAt) <= constants.DropCreditStallThreshold
}
