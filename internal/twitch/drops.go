package twitch

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Guliveer/twitch-miner-go/internal/constants"
	"github.com/Guliveer/twitch-miner-go/internal/gql"
	"github.com/Guliveer/twitch-miner-go/internal/model"
)

// SyncCampaigns synchronizes drop campaigns with the user's inventory
// and updates streamer campaign data. This is called periodically by the miner.
func (c *Client) SyncCampaigns(ctx context.Context, streamers []*model.Streamer) error {
	if err := c.ClaimAllDropsFromInventory(ctx); err != nil {
		c.Log.Warn("Failed to claim drops from inventory", "error", err)
	}

	dashboardCampaigns, err := c.GQL.GetDropsDashboard(ctx, "")
	if err != nil {
		return fmt.Errorf("getting drops dashboard: %w", err)
	}

	campaignIDs := make([]string, 0, len(dashboardCampaigns))
	for _, raw := range dashboardCampaigns {
		var campaign struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(raw, &campaign) == nil && campaign.ID != "" {
			campaignIDs = append(campaignIDs, campaign.ID)
		}
	}

	var campaignDetails []json.RawMessage
	if len(campaignIDs) > 0 {
		campaignDetails, err = c.GQL.GetDropCampaignDetailsBatch(ctx, campaignIDs, c.Auth.UserID())
		if err != nil {
			return fmt.Errorf("getting campaign details: %w", err)
		}
	}

	activeCampaigns := c.activeCampaigns(campaignDetails)
	activeCampaigns, err = c.syncCampaignsWithInventory(ctx, activeCampaigns)
	if err != nil {
		c.Log.Warn("Failed to sync campaigns with inventory", "error", err)
	}

	rewardCampaigns, rewardDataAvailable := c.syncViewerRewardCampaigns(ctx, streamers)
	if rewardDataAvailable {
		activeCampaigns = append(activeCampaigns, rewardCampaigns...)
	}

	hasRegularCampaigns := false
	for _, campaign := range activeCampaigns {
		if !campaign.IsViewerReward {
			hasRegularCampaigns = true
			break
		}
	}
	if hasRegularCampaigns {
		c.prefetchCampaignIDs(ctx, streamers)
	}

	c.updateStreamerCampaigns(activeCampaigns, streamers, rewardDataAvailable)
	c.detectStalledDropCredit(streamers, time.Now())

	if !c.startupDropsLogged {
		c.startupDropsLogged = true
		c.logDropStatuses(ctx)
	}
	c.logUpdatedDropProgress(ctx, streamers)
	return nil
}

// syncViewerRewardCampaigns loads optional viewer reward data. A failed query leaves the
// previously synchronized campaign state intact so a transient Twitch outage cannot release slots.
func (c *Client) syncViewerRewardCampaigns(ctx context.Context, streamers []*model.Streamer) ([]*model.Campaign, bool) {
	available, availableErr := c.GQL.GetRewardCampaignsDashboard(ctx)
	if availableErr != nil {
		c.Log.Warn("Failed to fetch viewer reward campaigns", "error", availableErr)
	}
	inventory, inventoryErr := c.GQL.GetViewerRewardDropInventory(ctx)
	if inventoryErr != nil {
		c.Log.Warn("Failed to fetch viewer reward progress", "error", inventoryErr)
	}
	completedIDs, completedErr := c.GQL.GetCompletedRewardCampaignIDs(ctx)
	if completedErr != nil {
		c.Log.Warn("Failed to fetch completed viewer reward campaigns", "error", completedErr)
	}
	if availableErr != nil || inventoryErr != nil || completedErr != nil {
		return nil, false
	}

	rewardGroups := make([]gql.RewardGroupRef, 0)
	for _, raw := range available {
		var campaign struct {
			ID string `json:"id"`
			RewardGroups []struct {
				ID string `json:"id"`
			} `json:"rewardGroups"`
		}
		if json.Unmarshal(raw, &campaign) != nil || campaign.ID == "" {
			continue
		}
		for _, group := range campaign.RewardGroups {
			if group.ID != "" {
				rewardGroups = append(rewardGroups, gql.RewardGroupRef{CampaignID: campaign.ID, RewardGroupID: group.ID})
			}
		}
	}
	distributionTypes, err := c.GQL.GetRewardCampaignDistributionTypes(ctx, rewardGroups)
	if err != nil {
		c.Log.Warn("Failed to fetch viewer reward distribution types", "error", err)
	}

	completed := make(map[string]struct{}, len(completedIDs))
	for _, id := range completedIDs {
		completed[id] = struct{}{}
	}
	campaigns := parseViewerRewardCampaigns(available, inventory, c.Auth.UserID(), distributionTypes, completed)
	c.applyPreviouslyClaimedViewerRewards(campaigns)
	for _, streamer := range streamers {
		streamer.Mu.RLock()
		claimEnabled := streamer.Settings != nil && streamer.Settings.ClaimDrops
		streamer.Mu.RUnlock()
		if claimEnabled {
			c.claimViewerRewardGroups(ctx, campaigns)
			break
		}
	}
	return campaigns, true
}

// updateStreamerCampaigns assigns eligible regular drops and viewer reward groups to each streamer.
func (c *Client) updateStreamerCampaigns(campaigns []*model.Campaign, streamers []*model.Streamer, rewardDataAvailable bool) {
	now := time.Now()
	for _, streamer := range streamers {
		streamer.Mu.Lock()
		if streamer.Settings == nil || !streamer.Settings.ClaimDrops {
			streamer.Stream.Campaigns = nil
			streamer.Stream.RewardCampaignIDs = nil
			streamer.Mu.Unlock()
			continue
		}

		var matchingCampaigns []model.Campaign
		if !rewardDataAvailable {
			for _, campaign := range streamer.Stream.Campaigns {
				if campaign.IsViewerReward {
					matchingCampaigns = append(matchingCampaigns, campaign)
				}
			}
		} else {
			streamer.Stream.RewardCampaignIDs = nil
		}

		for _, campaign := range campaigns {
			if len(campaign.Drops) == 0 {
				continue
			}
			if campaign.IsViewerReward {
				matchedDrops := rewardCampaignDropsForStreamer(campaign, streamer)
				if len(matchedDrops) == 0 {
					continue
				}
				matchedCampaign := *campaign
				matchedCampaign.Drops = matchedDrops
				matchingCampaigns = append(matchingCampaigns, matchedCampaign)
				if rewardCampaignNeedsWatch(campaign, streamer, now) {
					streamer.Stream.RewardCampaignIDs = append(streamer.Stream.RewardCampaignIDs, campaign.ID)
				}
				continue
			}
			if campaignMatchesStreamer(campaign, streamer) {
				matchingCampaigns = append(matchingCampaigns, *campaign)
			}
		}
		streamer.Stream.Campaigns = matchingCampaigns
		streamer.Mu.Unlock()
	}
}

type viewerRewardProgressGroup struct {
	ID string `json:"id"`
	Self *struct {
		Status string `json:"status"`
		CurrentMinutesWatched int `json:"currentMinutesWatched"`
		GrantCount int `json:"grantCount"`
	} `json:"self"`
}

type viewerRewardProgressCampaign struct {
	ID string `json:"id"`
	RewardGroups []viewerRewardProgressGroup `json:"rewardGroups"`
}

type viewerRewardCampaignData struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Status string `json:"status"`
	StartsAt string `json:"startsAt"`
	EndsAt string `json:"endsAt"`
	IsSitewide bool `json:"isSitewide"`
	Game *struct {
		ID string `json:"id"`
		DisplayName string `json:"displayName"`
		Slug string `json:"slug"`
	} `json:"game"`
	Channels []struct { ID string `json:"id"` } `json:"channels"`
	Allow *struct { Channels []struct { ID string `json:"id"` } `json:"channels"` } `json:"allow"`
	RewardGroups []viewerRewardGroupData `json:"rewardGroups"`
}

type viewerRewardGroupData struct {
	ID string `json:"id"`
	UnlockRequirements struct {
		Minutes int `json:"minuteWatchedGoal"`
		Subs int `json:"subsGoal"`
		TurboSubs int `json:"turboSubsGoal"`
		Events int `json:"eventTriggerGoal"`
	} `json:"unlockRequirements"`
	Categories []struct {
		ID string `json:"id"`
		DisplayName string `json:"displayName"`
		Slug string `json:"slug"`
	} `json:"categories"`
	Rewards []struct {
		Name string `json:"name"`
		DistributionType string `json:"distributionType"`
	} `json:"rewards"`
}

// parseViewerRewardCampaigns joins available campaign metadata with viewer progress.
func parseViewerRewardCampaigns(available, inventory []json.RawMessage, userID string, distributionTypes map[string]map[string]string, completedCampaignIDs map[string]struct{}) []*model.Campaign {
	progress := parseViewerRewardProgress(inventory)
	campaigns := make([]*model.Campaign, 0, len(available))
	for _, raw := range available {
		campaign, err := parseViewerRewardCampaign(raw, progress, userID, distributionTypes, completedCampaignIDs)
		if err == nil && len(campaign.Drops) > 0 {
			campaigns = append(campaigns, campaign)
		}
	}
	return campaigns
}

func parseViewerRewardProgress(inventory []json.RawMessage) map[string]map[string]viewerRewardProgressGroup {
	progressByCampaign := make(map[string]map[string]viewerRewardProgressGroup)
	for _, raw := range inventory {
		var progress viewerRewardProgressCampaign
		if json.Unmarshal(raw, &progress) != nil || progress.ID == "" {
			continue
		}
		groups := make(map[string]viewerRewardProgressGroup, len(progress.RewardGroups))
		for _, group := range progress.RewardGroups {
			if group.ID != "" {
				groups[group.ID] = group
			}
		}
		progressByCampaign[progress.ID] = groups
	}
	return progressByCampaign
}

func parseViewerRewardCampaign(raw json.RawMessage, progress map[string]map[string]viewerRewardProgressGroup, userID string, distributionTypes map[string]map[string]string, completedCampaignIDs map[string]struct{}) (*model.Campaign, error) {
	var data viewerRewardCampaignData
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	if data.ID == "" {
		return nil, fmt.Errorf("viewer reward campaign has no ID")
	}
	startAt, err := time.Parse(time.RFC3339, data.StartsAt)
	if err != nil {
		return nil, fmt.Errorf("parsing viewer reward campaign start time: %w", err)
	}
	endAt, err := time.Parse(time.RFC3339, data.EndsAt)
	if err != nil {
		return nil, fmt.Errorf("parsing viewer reward campaign end time: %w", err)
	}

	status := data.Status
	if status == "" {
		status = "ACTIVE"
	}
	var game *model.GameInfo
	if data.Game != nil {
		game = &model.GameInfo{
			ID: data.Game.ID, Name: data.Game.DisplayName,
			DisplayName: data.Game.DisplayName, Slug: data.Game.Slug,
		}
	}
	campaign := model.NewCampaign(data.ID, data.Name, status, game, startAt, endAt, nil)
	campaign.IsViewerReward = true
	campaign.IsSitewide = data.IsSitewide
	for _, channel := range data.Channels {
		if channel.ID != "" {
			campaign.Channels = append(campaign.Channels, channel.ID)
		}
	}
	if data.Allow != nil {
		for _, channel := range data.Allow.Channels {
			if channel.ID != "" && !slices.Contains(campaign.Channels, channel.ID) {
				campaign.Channels = append(campaign.Channels, channel.ID)
			}
		}
	}
	for _, group := range data.RewardGroups {
		_, campaignCompleted := completedCampaignIDs[data.ID]
		drop, ok := parseViewerRewardGroup(group, progress[data.ID][group.ID], data.ID, userID, startAt, endAt, distributionTypes[data.ID][group.ID], campaignCompleted)
		if ok {
			campaign.Drops = append(campaign.Drops, drop)
		}
	}
	retainViewerRewardDrops(campaign)
	return campaign, nil
}

func retainViewerRewardDrops(campaign *model.Campaign) {
	retained := campaign.Drops[:0]
	for _, drop := range campaign.Drops {
		if drop.IsWithinTimeWindow || drop.IsClaimable || drop.IsClaimed {
			retained = append(retained, drop)
		}
	}
	campaign.Drops = retained
}

func parseViewerRewardGroup(group viewerRewardGroupData, progress viewerRewardProgressGroup, campaignID, userID string, startAt, endAt time.Time, distributionType string, campaignCompleted bool) (*model.Drop, bool) {
	minutes := group.UnlockRequirements.Minutes
	if group.ID == "" || minutes <= 0 || group.UnlockRequirements.Subs > 0 ||
		group.UnlockRequirements.TurboSubs > 0 || group.UnlockRequirements.Events > 0 {
		return nil, false
	}

	status, watched := "", 0
	if progress.Self != nil {
		status = progress.Self.Status
		watched = progress.Self.CurrentMinutesWatched
	}

	var rewardNames []string
	for _, reward := range group.Rewards {
		if reward.Name != "" {
			rewardNames = append(rewardNames, reward.Name)
		}
	}
	rewardName := strings.Join(rewardNames, ", ")
	if rewardName == "" {
		rewardName = group.ID
	}

	drop := model.NewDrop(group.ID, rewardName, rewardNames, minutes, startAt, endAt)
	for _, category := range group.Categories {
		if category.ID == "" && category.Slug == "" {
			continue
		}
		drop.Categories = append(drop.Categories, model.GameInfo{
			ID: category.ID, Name: category.DisplayName,
			DisplayName: category.DisplayName, Slug: category.Slug,
		})
	}

	instanceID := ""
	if status == "CLAIMABLE" {
		instanceID = fmt.Sprintf("%s#%s#%s", userID, campaignID, group.ID)
	}
	isClaimed := campaignCompleted || status == "CLAIMED" || status == "REDEEMED" ||
		status == "FULFILLED" || (progress.Self != nil && progress.Self.GrantCount > 0)
	if isClaimed && status == "" {
		status = "CLAIMED"
	}
	drop.Update(true, watched, instanceID, isClaimed)
	drop.IsClaimable = status == "CLAIMABLE"
	drop.DistributionType = distributionType
	drop.Status = status
	return drop, true
}

// rewardCampaignDropsForStreamer returns reward groups eligible for this streamer.
func rewardCampaignDropsForStreamer(campaign *model.Campaign, streamer *model.Streamer) []*model.Drop {
	if campaign.IsSitewide {
		return campaign.Drops
	}
	if len(campaign.Channels) > 0 {
		if slices.Contains(campaign.Channels, streamer.ChannelID) {
			return campaign.Drops
		}
		return nil
	}

	matched := make([]*model.Drop, 0, len(campaign.Drops))
	for _, drop := range campaign.Drops {
		if rewardGroupMatchesStreamer(campaign, drop, streamer) {
			matched = append(matched, drop)
		}
	}
	return matched
}

// rewardCampaignNeedsWatch reports whether this streamer can still earn watch-time credit.
// Claimable rewards remain visible but no longer keep the watch slot occupied.
func rewardCampaignNeedsWatch(campaign *model.Campaign, streamer *model.Streamer, now time.Time) bool {
	for _, drop := range rewardCampaignDropsForStreamer(campaign, streamer) {
		if drop.AwaitingWatchCredit(now) {
			return true
		}
	}
	return false
}

// rewardCampaignMatchesStreamer reports whether any unfinished reward group is eligible.
func rewardCampaignMatchesStreamer(campaign *model.Campaign, streamer *model.Streamer) bool {
	return len(rewardCampaignDropsForStreamer(campaign, streamer)) > 0
}

func rewardGroupMatchesStreamer(campaign *model.Campaign, drop *model.Drop, streamer *model.Streamer) bool {
	if campaign.IsSitewide {
		return true
	}
	categories := drop.Categories
	if len(categories) == 0 && campaign.Game != nil {
		categories = []model.GameInfo{*campaign.Game}
	}
	if len(categories) == 0 {
		return false
	}
	var gameID, gameName, gameSlug string
	if streamer.Stream.Game != nil {
		gameID = streamer.Stream.Game.ID
		gameName = streamer.Stream.Game.Name
		gameSlug = streamer.Stream.Game.Slug
	}
	categorySlug := streamer.CategorySlug

	for _, category := range categories {
		if category.ID != "" && category.ID == gameID {
			return true
		}
		if category.Name != "" && category.Name == gameName {
			return true
		}
		slug := category.Slug
		if slug != "" && (slug == gameSlug || slug == categorySlug) {
			return true
		}
	}
	return false
}

func (c *Client) applyPreviouslyClaimedViewerRewards(campaigns []*model.Campaign) {
	for _, campaign := range campaigns {
		for _, drop := range campaign.Drops {
			if _, claimed := c.rewardClaims.Load(campaign.ID + "#" + drop.ID); claimed {
				drop.IsClaimed = true
				drop.IsClaimable = false
				drop.DropInstanceID = ""
				drop.Status = "CLAIMED"
			}
		}
	}
}

func (c *Client) claimViewerRewardGroups(ctx context.Context, campaigns []*model.Campaign) {
	for _, campaign := range campaigns {
		for _, drop := range campaign.Drops {
			key := campaign.ID + "#" + drop.ID
			previous, exists := c.rewardProgress.Load(key)
			previousMinutes, valid := previous.(int)
			if !exists || !valid || previousMinutes != drop.CurrentMinutesWatched {
				drop.IsPrintable = true
				c.rewardProgress.Store(key, drop.CurrentMinutesWatched)
			}
			if !drop.IsClaimable { continue }
			if _, claimed := c.rewardClaims.Load(key); claimed { drop.IsClaimed, drop.IsClaimable, drop.DropInstanceID, drop.Status = true, false, "", "CLAIMED"; continue }
			if _, alreadyReported := c.seenClaimable.LoadOrStore(drop.ID, true); !alreadyReported {
				c.Log.Event(ctx, model.EventDropClaimAvailable, "Viewer reward available to claim: "+drop.Name, "campaign", campaign.Name, "reward", drop.Name, "distribution_type", drop.DistributionType)
			}
			instanceID := fmt.Sprintf("%s#%s#%s", c.Auth.UserID(), campaign.ID, drop.ID)
			claimed, err := c.GQL.ClaimDropRewards(ctx, instanceID)
			if err != nil || !claimed {
				if err == nil { err = fmt.Errorf("twitch did not accept the reward claim") }
				c.Log.Warn("Failed to claim viewer reward", "campaign", campaign.Name, "reward", drop.Name, "error", err); continue
			}
			c.rewardClaims.Store(key, true); drop.IsClaimed, drop.IsClaimable, drop.DropInstanceID, drop.Status = true, false, "", "CLAIMED"
			c.Log.Event(ctx, model.EventDropClaim, "Viewer reward claimed: "+drop.Name, "campaign", campaign.Name, "reward", drop.Name, "distribution_type", drop.DistributionType)
		}
	}
}

func (c *Client) prefetchCampaignIDs(ctx context.Context, streamers []*model.Streamer) {
	// Pre-populate CampaignIDs for streamers with ClaimDrops but no CampaignIDs yet.
	// campaignMatchesStreamer requires CampaignIDs, which are normally set by
	// updateStream() during the minute-watched loop. At startup updateStream()
	// hasn't been called yet, so CampaignIDs would be empty and no campaign would
	// match. Fetch them here so DROP_STATUS can be reported immediately.
	var campaignIDWg sync.WaitGroup
	sem := make(chan struct{}, constants.StartupWorkers)
	for _, streamer := range streamers {
		streamer.Mu.RLock()
		needsIDs := streamer.Settings != nil && streamer.Settings.ClaimDrops && len(streamer.Stream.CampaignIDs) == 0
		channelID := streamer.ChannelID
		streamer.Mu.RUnlock()
		if !needsIDs {
			continue
		}
		campaignIDWg.Add(1)
		go func(s *model.Streamer, cid string) {
			defer campaignIDWg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			ids, err := c.GQL.GetAvailableCampaigns(ctx, cid)
			if err != nil {
				c.Log.Debug("Failed to fetch available campaigns",
					"streamer", s.Username, "error", err)
				return
			}
			s.Mu.Lock()
			s.Stream.CampaignIDs = ids
			s.Mu.Unlock()
		}(streamer, channelID)
	}
	campaignIDWg.Wait()
}

func (c *Client) syncCampaignsWithInventory(ctx context.Context, campaigns []*model.Campaign) ([]*model.Campaign, error) {
	inventoryData, err := c.GQL.GetDropsInventory(ctx)
	if err != nil {
		return campaigns, fmt.Errorf("getting inventory: %w", err)
	}

	if inventoryData == nil {
		return campaigns, nil
	}

	var inventory struct {
		DropCampaignsInProgress []struct {
			ID             string `json:"id"`
			TimeBasedDrops []struct {
				ID              string `json:"id"`
				Name            string `json:"name"`
				RequiredMinutes int    `json:"requiredMinutesWatched"`
				Self            *struct {
					HasPreconditionsMet   bool   `json:"hasPreconditionsMet"`
					CurrentMinutesWatched int    `json:"currentMinutesWatched"`
					DropInstanceID        string `json:"dropInstanceID"`
					IsClaimed             bool   `json:"isClaimed"`
				} `json:"self"`
			} `json:"timeBasedDrops"`
		} `json:"dropCampaignsInProgress"`
	}

	if err := json.Unmarshal(inventoryData, &inventory); err != nil {
		return campaigns, fmt.Errorf("parsing inventory: %w", err)
	}

	if inventory.DropCampaignsInProgress == nil {
		return campaigns, nil
	}
	if len(campaigns) == 0 && len(inventory.DropCampaignsInProgress) == 0 {
		return campaigns, nil
	}

	// The dashboard can be empty even when Twitch returns complete campaign
	// details alongside progress in inventory. IDs still have to match the
	// channel's own eligibility before the scheduler can use those details.
	if len(campaigns) == 0 {
		var details struct {
			Campaigns []json.RawMessage `json:"dropCampaignsInProgress"`
		}
		if err := json.Unmarshal(inventoryData, &details); err != nil {
			return campaigns, fmt.Errorf("parsing inventory campaign details: %w", err)
		}
		campaigns = c.activeCampaigns(details.Campaigns)
	}

	currentDropIDs := make(map[string]struct{})
	for _, progress := range inventory.DropCampaignsInProgress {
		for _, timeDrop := range progress.TimeBasedDrops {
			currentDropIDs[timeDrop.ID] = struct{}{}
		}
	}
	c.detectVanishedDrops(currentDropIDs)
	c.detectSyntheticDrops(campaigns, currentDropIDs)

	for i, campaign := range campaigns {
		for _, drop := range campaign.Drops {
			if _, synthetic := c.dropSynthetic.Load(drop.ID); synthetic {
				drop.IsSynthetic = true
			}
		}
		campaign.ClearDrops()
		for _, progress := range inventory.DropCampaignsInProgress {
			if progress.ID == campaign.ID {
				campaigns[i].IsInInventory = true
				for _, timeDrop := range progress.TimeBasedDrops {
					for _, drop := range campaigns[i].Drops {
						if drop.ID == timeDrop.ID && timeDrop.Self != nil {
							drop.Update(
								timeDrop.Self.HasPreconditionsMet,
								timeDrop.Self.CurrentMinutesWatched,
								timeDrop.Self.DropInstanceID,
								timeDrop.Self.IsClaimed,
							)
						}
					}
				}
				campaigns[i].ClearDrops()
				break
			}
		}
	}

	return campaigns, nil
}

func (c *Client) detectVanishedDrops(currentDropIDs map[string]struct{}) {
	var missing []string

	c.dropSeenCount.Range(func(key, value any) bool {
		dropID, ok := key.(string)
		if !ok {
			return true
		}
		if _, present := currentDropIDs[dropID]; present {
			c.dropSeenCount.Store(dropID, 0)
		} else {
			missing = append(missing, dropID)
		}
		return true
	})

	for _, dropID := range missing {
		val, _ := c.dropSeenCount.LoadAndDelete(dropID)
		count, ok := val.(int)
		if !ok {
			continue
		}
		count++
		if count >= 3 {
			if _, already := c.dropVanished.LoadOrStore(dropID, true); !already {
				c.Log.Warn("Drop vanished from inventory after repeated polls", "drop_id", dropID)
			}
		} else {
			c.dropSeenCount.Store(dropID, count)
		}
	}

	for dropID := range currentDropIDs {
		if _, exists := c.dropSeenCount.Load(dropID); !exists {
			c.dropSeenCount.Store(dropID, 0)
		}
	}
}

func (c *Client) detectSyntheticDrops(campaigns []*model.Campaign, currentDropIDs map[string]struct{}) {
	campaignDropIDs := make(map[string]struct{})
	for _, campaign := range campaigns {
		for _, drop := range campaign.Drops {
			campaignDropIDs[drop.ID] = struct{}{}
		}
	}

	var missing []string
	c.dropSynthMissingCount.Range(func(key, value any) bool {
		dropID, ok := key.(string)
		if !ok {
			return true
		}
		if _, present := campaignDropIDs[dropID]; !present {
			c.dropSynthMissingCount.Delete(dropID)
			return true
		}
		if _, inInventory := currentDropIDs[dropID]; inInventory {
			c.dropSynthMissingCount.Store(dropID, 0)
		} else {
			missing = append(missing, dropID)
		}
		return true
	})

	for _, dropID := range missing {
		val, _ := c.dropSynthMissingCount.LoadAndDelete(dropID)
		count, ok := val.(int)
		if !ok {
			continue
		}
		count++
		if count >= constants.SynthSkipPolls {
			if _, already := c.dropSynthetic.LoadOrStore(dropID, true); !already {
				c.Log.Warn("Drop is synthetic — never appeared in inventory", "drop_id", dropID)
			}
		} else {
			c.dropSynthMissingCount.Store(dropID, count)
		}
	}

	for dropID := range campaignDropIDs {
		if _, exists := c.dropSynthMissingCount.Load(dropID); !exists {
			if _, inInventory := currentDropIDs[dropID]; !inInventory {
				c.dropSynthMissingCount.Store(dropID, 1)
			}
		}
	}
}

// ClaimDrop claims a single drop reward.
func (c *Client) ClaimDrop(ctx context.Context, dropInstanceID string) error {
	c.Log.Info("Claiming drop", "drop_instance_id", dropInstanceID)
	claimed, err := c.GQL.ClaimDropRewards(ctx, dropInstanceID)
	if err != nil {
		return fmt.Errorf("claiming drop %s: %w", dropInstanceID, err)
	}
	if !claimed {
		return fmt.Errorf("drop %s was not claimed", dropInstanceID)
	}
	return nil
}

// ClaimAllDropsFromInventory claims all pending drops from the user's inventory.
func (c *Client) ClaimAllDropsFromInventory(ctx context.Context) error {
	inventoryData, err := c.GQL.GetDropsInventory(ctx)
	if err != nil {
		return fmt.Errorf("getting inventory: %w", err)
	}

	if inventoryData == nil {
		return nil
	}

	var inventory struct {
		DropCampaignsInProgress []struct {
			Game *struct {
				Name string `json:"name"`
				Slug string `json:"slug"`
			} `json:"game"`
			TimeBasedDrops []struct {
				ID           string `json:"id"`
				Name         string `json:"name"`
				BenefitEdges []struct {
					Benefit struct {
						Name string `json:"name"`
					} `json:"benefit"`
				} `json:"benefitEdges"`
				Self *struct {
					DropInstanceID string `json:"dropInstanceID"`
					IsClaimed      bool   `json:"isClaimed"`
				} `json:"self"`
			} `json:"timeBasedDrops"`
		} `json:"dropCampaignsInProgress"`
	}

	if err := json.Unmarshal(inventoryData, &inventory); err != nil {
		return fmt.Errorf("parsing inventory: %w", err)
	}

	if inventory.DropCampaignsInProgress == nil {
		return nil
	}

	for _, campaign := range inventory.DropCampaignsInProgress {
		for _, drop := range campaign.TimeBasedDrops {
			if drop.Self == nil {
				continue
			}
			if drop.Self.IsClaimed || drop.Self.DropInstanceID == "" {
				continue
			}

			// Dedup by drop definition ID — the same drop can appear across
			// multiple campaigns with different instance IDs. Claiming one
			// instance is enough; Twitch marks the rest as claimed server-side.
			if _, alreadyAttempted := c.claimedDrops.Load(drop.ID); alreadyAttempted {
				continue
			}

			categoryName := ""
			if campaign.Game != nil {
				categoryName = campaign.Game.Slug
				if categoryName == "" {
					categoryName = campaign.Game.Name
				}
			}

			// Use the benefit/reward name if available, fall back to the time-based drop name.
			dropName := drop.Name
			if len(drop.BenefitEdges) > 0 && drop.BenefitEdges[0].Benefit.Name != "" {
				dropName = drop.BenefitEdges[0].Benefit.Name
			}

			c.Log.Event(ctx, model.EventDropClaim, "Claiming drop from inventory",
				"drop", dropName,
				"category", categoryName)

			// Mark as attempted before calling the API to prevent duplicates.
			c.claimedDrops.Store(drop.ID, true)

			claimed, err := c.GQL.ClaimDropRewards(ctx, drop.Self.DropInstanceID)
			if err != nil {
				if strings.Contains(err.Error(), "PRECONDITIONS_NOT_MET") {
					c.Log.Warn("Drop claim requires external account linking",
						"drop", dropName, "category", categoryName,
						"hint", "Link your game account to Twitch to claim this drop")
				} else {
					c.Log.Warn("Failed to claim drop from inventory",
						"drop", dropName, "error", err)
				}
			} else if !claimed {
				c.Log.Warn("Drop claim was not accepted",
					"drop", dropName)
			}

			sleepDuration := time.Duration(5+rand.IntN(5)) * time.Second
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(sleepDuration):
			}
		}
	}

	return nil
}

func (c *Client) activeCampaigns(details []json.RawMessage) []*model.Campaign {
	campaigns := make([]*model.Campaign, 0, len(details))
	for _, raw := range details {
		if raw == nil {
			continue
		}
		campaign, err := parseCampaign(raw)
		if err != nil {
			c.Log.Debug("Failed to parse campaign", "error", err)
			continue
		}
		if campaign.IsWithinTimeWindow {
			campaign.ClearDrops()
			if len(campaign.Drops) > 0 {
				campaigns = append(campaigns, campaign)
			}
		}
	}
	return campaigns
}

func parseCampaign(raw json.RawMessage) (*model.Campaign, error) {
	var data struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Status  string `json:"status"`
		StartAt string `json:"startAt"`
		EndAt   string `json:"endAt"`
		Game    *struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			DisplayName string `json:"displayName"`
			Slug        string `json:"slug"`
		} `json:"game"`
		Allow *struct {
			Channels []struct {
				ID string `json:"id"`
			} `json:"channels"`
		} `json:"allow"`
		TimeBasedDrops []struct {
			ID              string `json:"id"`
			Name            string `json:"name"`
			RequiredMinutes int    `json:"requiredMinutesWatched"`
			RequiredSubs    int    `json:"requiredSubs"`
			StartAt         string `json:"startAt"`
			EndAt           string `json:"endAt"`
			BenefitEdges    []struct {
				Benefit struct {
					Name string `json:"name"`
				} `json:"benefit"`
			} `json:"benefitEdges"`
		} `json:"timeBasedDrops"`
	}

	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("parsing campaign JSON: %w", err)
	}

	var gameInfo *model.GameInfo
	if data.Game != nil {
		gameInfo = &model.GameInfo{
			ID:          data.Game.ID,
			Name:        data.Game.Name,
			DisplayName: data.Game.DisplayName,
			Slug:        data.Game.Slug,
		}
	}

	startAt, _ := time.Parse(time.RFC3339, data.StartAt)
	endAt, _ := time.Parse(time.RFC3339, data.EndAt)

	var channels []string
	if data.Allow != nil {
		for _, channel := range data.Allow.Channels {
			channels = append(channels, channel.ID)
		}
	}

	campaign := model.NewCampaign(data.ID, data.Name, data.Status, gameInfo, startAt, endAt, channels)

	for _, timeDrop := range data.TimeBasedDrops {
		dropStart, _ := time.Parse(time.RFC3339, timeDrop.StartAt)
		dropEnd, _ := time.Parse(time.RFC3339, timeDrop.EndAt)

		var benefits []string
		for _, benefitEdge := range timeDrop.BenefitEdges {
			benefits = append(benefits, benefitEdge.Benefit.Name)
		}

		drop := model.NewDrop(timeDrop.ID, timeDrop.Name, benefits, timeDrop.RequiredMinutes, dropStart, dropEnd)
		drop.RequiresSubscription = timeDrop.RequiredSubs > 0
		campaign.Drops = append(campaign.Drops, drop)
	}

	return campaign, nil
}

func campaignMatchesStreamer(campaign *model.Campaign, streamer *model.Streamer) bool {
	if campaign.Game != nil && streamer.Stream.Game != nil &&
		campaign.Game.Name != streamer.Stream.Game.Name {
		return false
	}
	return slices.Contains(streamer.Stream.CampaignIDs, campaign.ID)
}

func (c *Client) logDropStatuses(ctx context.Context) {
	inventoryData, err := c.GQL.GetDropsInventory(ctx)
	if err != nil {
		c.Log.Debug("Failed to get drops inventory for status", "error", err)
		return
	}

	if inventoryData == nil {
		c.Log.Info("📦 No active drops")
		return
	}

	var inventory struct {
		DropCampaignsInProgress []struct {
			Game *struct {
				Name string `json:"name"`
				Slug string `json:"slug"`
			} `json:"game"`
			TimeBasedDrops []struct {
				ID              string `json:"id"`
				Name            string `json:"name"`
				RequiredMinutes int    `json:"requiredMinutesWatched"`
				BenefitEdges    []struct {
					Benefit struct {
						Name string `json:"name"`
					} `json:"benefit"`
				} `json:"benefitEdges"`
				Self *struct {
					HasPreconditionsMet   bool   `json:"hasPreconditionsMet"`
					CurrentMinutesWatched int    `json:"currentMinutesWatched"`
					DropInstanceID        string `json:"dropInstanceID"`
					IsClaimed             bool   `json:"isClaimed"`
				} `json:"self"`
			} `json:"timeBasedDrops"`
		} `json:"dropCampaignsInProgress"`
	}

	if err := json.Unmarshal(inventoryData, &inventory); err != nil {
		c.Log.Debug("Failed to parse inventory for status", "error", err)
		return
	}

	if len(inventory.DropCampaignsInProgress) == 0 {
		c.Log.Info("📦 No active drops")
		return
	}

	for _, campaign := range inventory.DropCampaignsInProgress {
		gameName := ""
		if campaign.Game != nil {
			gameName = campaign.Game.Slug
			if gameName == "" {
				gameName = campaign.Game.Name
			}
		}

		for _, drop := range campaign.TimeBasedDrops {
			if drop.Self == nil {
				continue
			}

			rewardName := drop.Name
			if len(drop.BenefitEdges) > 0 && drop.BenefitEdges[0].Benefit.Name != "" {
				rewardName = drop.BenefitEdges[0].Benefit.Name
			}

			status := "IN_PROGRESS"
			if drop.Self.IsClaimed {
				status = "CLAIMED"
			} else if drop.Self.DropInstanceID != "" {
				status = "CLAIMABLE"
			}

			c.Log.Info("📦 Drop in progress",
				"reward", rewardName,
				"category", gameName,
				"progress", fmt.Sprintf("%d/%dm", drop.Self.CurrentMinutesWatched, drop.RequiredMinutes),
				"status", status)

			if !drop.Self.IsClaimed && drop.Self.DropInstanceID != "" {
				if _, alreadySeen := c.seenClaimable.LoadOrStore(drop.ID, true); !alreadySeen {
					c.Log.Event(ctx, model.EventDropClaimAvailable,
						fmt.Sprintf("Drop available to claim: %s", rewardName),
						"reward", rewardName,
						"category", gameName)
				}
			}
		}
	}
}

func (c *Client) logUpdatedDropProgress(ctx context.Context, streamers []*model.Streamer) {
	for _, streamer := range streamers {
		streamer.Mu.Lock()
		if streamer.Settings == nil {
			streamer.Mu.Unlock()
			continue
		}

		for _, campaign := range streamer.Stream.Campaigns {
			gameName := ""
			if campaign.Game != nil {
				gameName = campaign.Game.Slug
				if gameName == "" {
					gameName = campaign.Game.DisplayName
				}
			}

			for _, drop := range campaign.Drops {
				if drop.IsPrintable {
					streamer.UpdateHistory(string(model.EventDropStatus), 0, 1)

					status := "IN_PROGRESS"
					if drop.IsClaimed {
						status = "CLAIMED"
					} else if drop.IsClaimable {
						status = "CLAIMABLE"
					}

					c.Log.Info("📦 Drop in progress",
						"streamer", streamer.Username,
						"reward", drop.Benefit,
						"category", gameName,
						"progress", drop.ProgressBar(),
						"status", status)

					if isQuarterMilestone(drop.PercentageProgress) {
						key := drop.DropInstanceID + ":" + fmt.Sprintf("%d", drop.PercentageProgress)
						if _, loaded := c.dropMilestoneNotified.LoadOrStore(key, true); !loaded {
							streamer.UpdateHistory(string(model.EventDropMilestone), 0, 1)
							c.Log.Event(ctx, model.EventDropMilestone,
								fmt.Sprintf("Drop milestone: %d%%", drop.PercentageProgress),
								"streamer", streamer.Username,
								"reward", drop.Benefit,
								"category", gameName,
								"progress", drop.ProgressBar())
						}
					}
				}

				if drop.IsClaimable {
					rewardName := drop.Benefit
					if rewardName == "" {
						rewardName = drop.Name
					}
					if _, alreadySeen := c.seenClaimable.LoadOrStore(drop.ID, true); !alreadySeen {
						streamer.UpdateHistory(string(model.EventDropClaimAvailable), 0, 1)
						c.Log.Event(ctx, model.EventDropClaimAvailable,
							fmt.Sprintf("Drop available to claim: %s", rewardName),
							"reward", rewardName,
							"category", gameName)
					}
				}
			}
		}
		streamer.Mu.Unlock()
	}
}

func isQuarterMilestone(pct int) bool {
	return pct > 0 && pct%25 == 0
}
