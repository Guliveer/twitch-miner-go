package twitch

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Guliveer/twitch-miner-go/internal/model"
)

func TestParseViewerRewardCampaigns(t *testing.T) {
	start := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	end := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	available := []json.RawMessage{json.RawMessage(`{"id":"campaign-1","name":"Snowball Showdown","startsAt":"`+start+`","endsAt":"`+end+`","isSitewide":false,"rewardGroups":[{"id":"group-1","unlockRequirements":{"minuteWatchedGoal":60,"subsGoal":0},"categories":[{"id":"game-1","displayName":"Minecraft","slug":"minecraft"}],"rewards":[{"name":"Snowball code"}]}]}`)}
	inventory := []json.RawMessage{json.RawMessage(`{"id":"campaign-1","rewardGroups":[{"id":"group-1","self":{"status":"CLAIMABLE","currentMinutesWatched":60,"hasPreconditionsMet":true}}]}`)}
	campaigns := parseViewerRewardCampaigns(available, inventory, "123", map[string]map[string]string{"campaign-1": {"group-1": "CODE"}}, nil)
	if len(campaigns) != 1 || !campaigns[0].IsViewerReward { t.Fatalf("unexpected campaigns: %#v", campaigns) }
	if len(campaigns[0].Drops) != 1 { t.Fatalf("expected one reward group, got %d", len(campaigns[0].Drops)) }
	drop := campaigns[0].Drops[0]
	if !drop.IsClaimable || drop.Status != "CLAIMABLE" || drop.CurrentMinutesWatched != 60 || drop.MinutesRequired != 60 { t.Fatalf("unexpected progress: %#v", drop) }
	if drop.DropInstanceID != "123#campaign-1#group-1" { t.Fatalf("unexpected instance ID: %q", drop.DropInstanceID) }
	if drop.DistributionType != "CODE" { t.Fatalf("unexpected distribution type: %q", drop.DistributionType) }
}

func TestParseViewerRewardCampaignsKeepsCompletedGroupsVisible(t *testing.T) {
	start := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	end := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	available := []json.RawMessage{json.RawMessage(`{"id":"campaign-done","name":"Completed campaign","startsAt":"`+start+`","endsAt":"`+end+`","isSitewide":true,"rewardGroups":[{"id":"group-done","unlockRequirements":{"minuteWatchedGoal":30,"subsGoal":0},"rewards":[{"name":"Reward"}]}]}`)}
	campaigns := parseViewerRewardCampaigns(available, nil, "123", nil, map[string]struct{}{"campaign-done": {}})
	if len(campaigns) != 1 || len(campaigns[0].Drops) != 1 {
		t.Fatalf("expected completed reward to remain visible, got %#v", campaigns)
	}
	drop := campaigns[0].Drops[0]
	if !drop.IsClaimed || drop.Status != "CLAIMED" {
		t.Fatalf("expected completed reward state, got %#v", drop)
	}
	if rewardCampaignNeedsWatch(campaigns[0], model.NewStreamer("streamer"), time.Now()) {
		t.Fatal("completed campaign must not retain a watch slot")
	}
}

func TestRewardCampaignNeedsWatch(t *testing.T) {
	streamer := model.NewStreamer("channel")
	streamer.Stream.Game = &model.GameInfo{ID: "game-1", Slug: "minecraft"}
	now := time.Now()
	start := now.Add(-time.Hour)
	end := now.Add(time.Hour)

	pending := model.NewDrop("pending", "Pending", nil, 60, start, end)
	pending.Update(true, 20, "", false)
	claimable := model.NewDrop("claimable", "Claimable", nil, 60, start, end)
	claimable.Update(true, 60, "user#campaign#claimable", false)

	campaign := &model.Campaign{
		Drops: []*model.Drop{
			{ID: pending.ID, StartAt: pending.StartAt, EndAt: pending.EndAt, IsWithinTimeWindow: true, MinutesRequired: pending.MinutesRequired, HasPreconditionsMet: pending.HasPreconditionsMet, CurrentMinutesWatched: pending.CurrentMinutesWatched},
			{ID: claimable.ID, StartAt: claimable.StartAt, EndAt: claimable.EndAt, IsWithinTimeWindow: true, MinutesRequired: claimable.MinutesRequired, HasPreconditionsMet: claimable.HasPreconditionsMet, CurrentMinutesWatched: claimable.CurrentMinutesWatched, IsClaimable: true},
		},
	}
	campaign.Drops[0].Categories = []model.GameInfo{{ID: "game-1", Slug: "minecraft"}}
	campaign.Drops[1].Categories = []model.GameInfo{{ID: "game-1", Slug: "minecraft"}}

	if !rewardCampaignNeedsWatch(campaign, streamer, now) {
		t.Fatal("expected pending reward group to retain the watch slot")
	}

	campaign.Drops = campaign.Drops[1:]
	if rewardCampaignNeedsWatch(campaign, streamer, now) {
		t.Fatal("claimable reward group must not retain the watch slot")
	}
}

func TestRewardCampaignMatchesStreamer(t *testing.T) {
	streamer := model.NewStreamer("channel")
	streamer.ChannelID = "42"
	streamer.Stream.Game = &model.GameInfo{ID: "game-1", Name: "Minecraft", Slug: "minecraft"}

	campaign := &model.Campaign{
		IsViewerReward: true,
		Drops: []*model.Drop{{Categories: []model.GameInfo{{ID: "game-1", Slug: "minecraft"}}}},
	}
	if !rewardCampaignMatchesStreamer(campaign, streamer) {
		t.Fatal("expected reward group category match")
	}

	campaign.Drops = append(campaign.Drops, &model.Drop{
		Categories: []model.GameInfo{{ID: "game-2", Slug: "other-game"}},
	})
	matched := rewardCampaignDropsForStreamer(campaign, streamer)
	if len(matched) != 1 || matched[0].Categories[0].ID != "game-1" {
		t.Fatalf("expected only the eligible reward group, got %#v", matched)
	}

	campaign.Drops[0].Categories = []model.GameInfo{{ID: "game-2", Slug: "other-game"}}
	if rewardCampaignMatchesStreamer(campaign, streamer) {
		t.Fatal("did not expect a different category to match")
	}

	campaign.Drops[0].Categories = nil
	campaign.Game = &model.GameInfo{ID: "game-1", Slug: "minecraft"}
	if !rewardCampaignMatchesStreamer(campaign, streamer) {
		t.Fatal("expected campaign-level game fallback to match")
	}

	campaign.IsSitewide = true
	if !rewardCampaignMatchesStreamer(campaign, streamer) {
		t.Fatal("expected sitewide reward campaign to match")
	}

	campaign = &model.Campaign{
		Channels: []string{"42"},
		Drops:    []*model.Drop{{ID: "channel-reward"}},
	}
	if !rewardCampaignMatchesStreamer(campaign, streamer) {
		t.Fatal("expected explicit channel match")
	}
	campaign.Channels = []string{"other-channel"}
	if rewardCampaignMatchesStreamer(campaign, streamer) {
		t.Fatal("did not expect an ineligible channel to match")
	}
}
