// Package miner implements the core mining orchestrator for a single Twitch
// account. It wires together authentication, PubSub, chat, notifications,
// minute-watched events, drop campaign syncing, and the category watcher.
package miner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/Guliveer/twitch-miner-go/internal/auth"
	"github.com/Guliveer/twitch-miner-go/internal/chat"
	"github.com/Guliveer/twitch-miner-go/internal/config"
	"github.com/Guliveer/twitch-miner-go/internal/constants"
	"github.com/Guliveer/twitch-miner-go/internal/logger"
	"github.com/Guliveer/twitch-miner-go/internal/model"
	"github.com/Guliveer/twitch-miner-go/internal/notify"
	"github.com/Guliveer/twitch-miner-go/internal/pubsub"
	"github.com/Guliveer/twitch-miner-go/internal/runtimecfg"
	"github.com/Guliveer/twitch-miner-go/internal/streakstore"
	"github.com/Guliveer/twitch-miner-go/internal/twitch"
	"github.com/Guliveer/twitch-miner-go/internal/version"
	"github.com/Guliveer/twitch-miner-go/internal/watcher"
)

// Miner orchestrates all mining activities for a single Twitch account.
// It implements the [pubsub.MessageHandler] interface so the PubSub pool
// can route messages directly to it.
type Miner struct {
	cfg               *config.AccountConfig
	log               *logger.Logger
	twitch            twitch.API
	pubsub            *pubsub.Pool
	chat              *chat.Manager
	notify            *notify.Dispatcher
	suppressLifecycle bool
	skipUnauth        bool
	oneTimeEvent      model.Event

	running atomic.Bool

	catWatcher   *watcher.CategoryWatcher
	teamWatcher  *watcher.TeamWatcher
	badgeWatcher *watcher.BadgeWatcher

	streamers   []*model.Streamer
	streamersMu sync.RWMutex

	eventsPredictions   map[string]*model.EventPrediction
	eventsPredictionsMu sync.RWMutex

	pendingTimers   map[string]*time.Timer
	pendingTimersMu sync.Mutex

	priorities []model.Priority

	lastWatching   map[string]bool
	lastWatchingMu sync.Mutex
	// lastStreakHarvest is nil until the first selection pass, so the initial
	// mode is announced once rather than silently assumed.
	lastStreakHarvest *bool

	// streaks survives restarts so already-collected watch streaks are not
	// chased a second time. Nil when the store could not be opened; every use
	// is nil-safe, because losing the record only costs one harvest cycle.
	streaks *streakstore.Store

	runtime *runtimecfg.Twitch
}

// NewMiner creates a new Miner from account configuration.
func NewMiner(cfg *config.AccountConfig, log *logger.Logger, runtime *runtimecfg.Twitch) *Miner {
	m := &Miner{
		cfg:               cfg,
		log:               log,
		eventsPredictions: make(map[string]*model.EventPrediction),
		pendingTimers:     make(map[string]*time.Timer),
		priorities:        cfg.ParsedPriorities(),
		lastWatching:      make(map[string]bool),
		runtime:           runtime,
	}

	store, err := streakstore.Open(streakDir(), cfg.Username)
	if err != nil {
		// Open still returns a usable empty store on a read error.
		log.Warn("Watch streak store unavailable, starting empty", "error", err)
	}
	m.streaks = store
	if store != nil {
		log.Debug("Watch streak store loaded", "path", store.Path(), "records", store.Len())
	}

	return m
}

// streakDir mirrors the cookie convention: alongside the binary by default,
// on the persistent volume when DATA_DIR is set.
func streakDir() string {
	if dataDir := os.Getenv("DATA_DIR"); dataDir != "" {
		return filepath.Join(dataDir, "streaks")
	}
	return "streaks"
}

// rememberWatchStreak persists that Twitch paid out the streak for this
// broadcast, so a restart does not spend a slot chasing it again.
func (m *Miner) rememberWatchStreak(username, broadcastID string) {
	if m.streaks == nil || broadcastID == "" {
		return
	}
	if err := m.streaks.Record(username, broadcastID, time.Now()); err != nil {
		m.log.Warn("Failed to persist watch streak", "streamer", username, "error", err)
		return
	}
	m.log.Debug("Watch streak recorded", "streamer", username, "broadcast_id", broadcastID)
}

// WatchStreakEarned reports whether this channel's current broadcast already
// paid out its watch streak in an earlier run.
func (m *Miner) WatchStreakEarned(username, broadcastID string) bool {
	return m.streaks != nil && m.streaks.Earned(username, broadcastID)
}

// Streamers returns a snapshot of the current streamer list.
// Exported for use by the analytics server.
func (m *Miner) Streamers() []*model.Streamer {
	return m.getStreamers()
}

// NotifyDispatcher returns the notification dispatcher for this miner.
// May return nil if the miner hasn't been started yet.
func (m *Miner) NotifyDispatcher() *notify.Dispatcher {
	return m.notify
}

// SetSuppressLifecycleNotify controls whether MINER_STARTED, MINER_STOPPED,
// and MINER_CRASHED notifications are sent. Must be called before Run().
func (m *Miner) SetSuppressLifecycleNotify(suppress bool) {
	m.suppressLifecycle = suppress
}

func (m *Miner) SetSkipUnauth(skip bool) {
	m.skipUnauth = skip
}

// SetOneTimeEvent sets an additional event to dispatch once immediately after
// MINER_STARTED. Intended for DB-driven events like ACCOUNT_CONFIG_RELOADED.
// Must be called before Run().
func (m *Miner) SetOneTimeEvent(event model.Event) {
	m.oneTimeEvent = event
}

// IsRunning reports whether the miner is currently running its main loop.
func (m *Miner) IsRunning() bool {
	return m.running.Load()
}

// Username returns the account username for this miner.
func (m *Miner) Username() string {
	return m.cfg.Username
}

// DeviceCodeStatus returns the current pending device code flow state, or nil.
// Returns nil if the twitch client hasn't been created yet or if no device code
// flow is active.
func (m *Miner) DeviceCodeStatus() *auth.DeviceCodeStatus {
	client, ok := m.twitch.(*twitch.Client)
	if !ok {
		return nil
	}
	return client.Auth.DeviceCodeStatus()
}

// Run is the main entry point for the miner. It performs the full lifecycle
// with optimized parallel startup:
//  1. Login via Twitch client
//  2. Claim drops on startup (if enabled)
//  3. Resolve streamer channel IDs — concurrent (worker pool)
//  4. Create notification dispatcher
//  5. Create PubSub pool and subscribe to topics — immediately after IDs resolved
//  6. Create chat manager and apply configured chat presence — immediately
//  7. Load channel points context — concurrent in background (worker pool)
//  8. Check online status — concurrent in background (worker pool), then
//     re-apply chat presence for modes that depend on the online state
//  9. Start background goroutines (minute watcher, campaign sync, context refresh)
//  10. Monitor loop + graceful shutdown
func (m *Miner) Run(ctx context.Context) error {
	defer m.running.Store(false)

	startTime := time.Now()
	m.log.Info("🚀 Starting miner", "account", m.cfg.Username)

	tc, err := twitch.NewClient(m.cfg, m.log, m.runtime)
	if err != nil {
		return fmt.Errorf("creating twitch client: %w", err)
	}
	m.twitch = tc
	m.twitch.SetSkipUnauth(m.skipUnauth)
	if m.streaks != nil {
		tc.SetStreakLookup(m.streaks)
	}

	if err := m.twitch.Login(ctx); err != nil {
		return fmt.Errorf("login failed for %s: %w", m.cfg.Username, err)
	}
	m.log.Info("🔑 Logged in successfully", "account", m.cfg.Username)

	if m.cfg.Features.ClaimDropsStartup {
		m.log.Info("🎯 Claiming pending drops from inventory on startup")
		if err := m.twitch.ClaimAllDropsFromInventory(ctx); err != nil {
			m.log.Warn("Failed to claim drops on startup", "error", err)
		}
	}

	m.twitch.GQLClient().SetStartupMode()
	if err := m.resolveStreamers(ctx); err != nil {
		m.twitch.GQLClient().SetNormalMode()
		return fmt.Errorf("resolving streamers: %w", err)
	}

	m.notify = notify.NewDispatcher(m.cfg.Notifications, m.log)
	m.notify.SuppressLifecycle(m.suppressLifecycle)
	m.log.SetNotifyFunc(m.notify.NotifyFunc(m.cfg.Username))

	m.pubsub = pubsub.NewPool(m.twitch.AuthProvider(), m.log, m)

	if err := m.subscribeAllTopics(ctx); err != nil {
		m.twitch.GQLClient().SetNormalMode()
		return fmt.Errorf("subscribing to PubSub topics: %w", err)
	}

	m.chat = chat.NewManager(m.cfg.Username, m.twitch.AuthProvider().AuthToken(), m.log, m.cfg.IRCAddress)
	m.syncInitialChatPresence()

	parentCtx := ctx
	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		return m.pubsub.Run(ctx)
	})

	if chatRequired(m.getStreamers()) || m.dynamicStreamersNeedChat() {
		g.Go(func() error {
			if err := m.chat.Run(ctx); err != nil && ctx.Err() == nil {
				// IRC is optional; a network failure must not cancel Drop mining.
				m.log.Warn("IRC chat unavailable; continuing without chat", "error", err)
			}
			return nil
		})
	} else {
		m.log.Info("IRC chat disabled; no streamer requires chat presence")
	}

	startupInitDone := &sync.WaitGroup{}
	startupInitDone.Add(2)

	g.Go(func() error {
		defer startupInitDone.Done()
		m.loadAllChannelPointsContext(ctx)
		m.twitch.GQLClient().SetNormalMode()
		return nil
	})

	g.Go(func() error {
		defer startupInitDone.Done()
		m.checkAllStreamersOnline(ctx)
		return nil
	})

	g.Go(func() error {
		return m.runMinuteWatcher(ctx)
	})

	g.Go(func() error {
		return m.runCampaignSync(ctx)
	})

	g.Go(func() error {
		return m.runContextRefresh(ctx)
	})

	g.Go(func() error {
		return m.runPredictionSweeper(ctx)
	})

	if m.cfg.CategoryWatcher.Enabled && len(m.cfg.CategoryWatcher.Categories) > 0 {
		defaults := m.getStreamerDefaults()
		m.catWatcher = watcher.NewCategoryWatcher(
			m.cfg.CategoryWatcher,
			m.twitch.GQLClient(),
			m.log,
			m.cfg.Blacklist,
			m.cfg.CategoryBlacklist,
			defaults,
		)
		g.Go(func() error {
			return m.catWatcher.Run(ctx, m.addStreamer, m.removeStreamerWithReason, m.getStreamers)
		})
	}

	if m.cfg.TeamWatcher.Enabled && len(m.cfg.TeamWatcher.Teams) > 0 {
		defaults := m.getStreamerDefaults()
		m.teamWatcher = watcher.NewTeamWatcher(
			m.cfg.TeamWatcher,
			m.twitch.GQLClient(),
			m.log,
			m.cfg.Blacklist,
			defaults,
		)
		g.Go(func() error {
			return m.teamWatcher.Run(ctx, m.addStreamer, m.removeStreamerWithReason, m.getStreamers)
		})
	}

	if m.cfg.BadgeWatcher.Enabled {
		defaults := m.getStreamerDefaults()
		m.badgeWatcher = watcher.NewBadgeWatcher(m.cfg.BadgeWatcher, m.twitch.GQLClient(), nil, m.log, m.cfg.Blacklist, defaults)
		g.Go(func() error {
			return m.badgeWatcher.Run(ctx, m.addStreamer, m.removeStreamerWithReason, m.getStreamers)
		})
	}

	g.Go(func() error {
		return m.runMonitorLoop(ctx)
	})

	m.running.Store(true)

	m.log.Info("✅ Miner fully started",
		"account", m.cfg.Username,
		"streamers", len(m.getStreamers()),
		"pubsub_topics", m.pubsub.TotalTopicCount(),
		"startup_duration", time.Since(startTime).Round(time.Millisecond),
	)

	m.notify.DispatchSync(ctx, model.EventMinerStarted, m.cfg.Username,
		fmt.Sprintf("🚀 Miner started — %s", version.String()))

	if m.oneTimeEvent != "" {
		m.notify.DispatchSync(ctx, m.oneTimeEvent, m.cfg.Username,
			oneTimeEventMessage(m.oneTimeEvent, m.cfg.Username))
	}

	err = g.Wait()

	m.pendingTimersMu.Lock()
	for id, t := range m.pendingTimers {
		t.Stop()
		delete(m.pendingTimers, id)
	}
	m.pendingTimersMu.Unlock()

	// Send lifecycle notification and flush pending batched notifications.
	if m.notify != nil {
		bgCtx := context.Background()
		if err != nil && parentCtx.Err() == nil {
			m.notify.DispatchSync(bgCtx, model.EventMinerCrashed, m.cfg.Username,
				fmt.Sprintf("💥 Miner crashed — %s\nError: %v", version.String(), err))
		} else {
			m.notify.DispatchSync(bgCtx, model.EventMinerStopped, m.cfg.Username,
				fmt.Sprintf("🛑 Miner stopped — %s", version.String()))
		}
		m.notify.Stop(bgCtx)
	}

	return err
}

func (m *Miner) dynamicStreamersNeedChat() bool {
	if !m.cfg.CategoryWatcher.Enabled && !m.cfg.TeamWatcher.Enabled && !m.cfg.BadgeWatcher.Enabled {
		return false
	}
	return m.getStreamerDefaults().Chat != model.ChatNever
}

func chatRequired(streamers []*model.Streamer) bool {
	for _, streamer := range streamers {
		streamer.Mu.RLock()
		required := streamer.Settings != nil && streamer.Settings.Chat != model.ChatNever
		streamer.Mu.RUnlock()
		if required {
			return true
		}
	}
	return false
}

func (m *Miner) getStreamerDefaults() *model.StreamerSettings {
	return m.cfg.StreamerDefaults.ToStreamerSettings(model.DefaultStreamerSettings())
}

// loadAllChannelPointsContext loads channel points context for all streamers
func (m *Miner) loadAllChannelPointsContext(ctx context.Context) {
	streamers := m.getStreamers()
	if len(streamers) == 0 {
		return
	}

	m.log.Info("Loading channel points context", "count", len(streamers), "workers", constants.StartupWorkers)

	sem := make(chan struct{}, constants.StartupWorkers)
	var wg sync.WaitGroup

	for _, s := range streamers {
		if ctx.Err() != nil {
			break
		}

		wg.Add(1)
		go func(streamer *model.Streamer) {
			defer wg.Done()
			sem <- struct{}{}        // acquire semaphore
			defer func() { <-sem }() // release semaphore

			if err := m.twitch.LoadChannelPointsContext(ctx, streamer); err != nil {
				m.log.Warn("Failed to load channel points context",
					"streamer", streamer.Username, "error", err)
			} else {
				streamer.Mu.RLock()
				balance := streamer.ChannelPoints
				online := streamer.IsOnline
				streamer.Mu.RUnlock()
				if online {
					m.log.Info("💎 Channel points loaded",
						"streamer", streamer.Username,
						"balance", balance)
				} else {
					m.log.Info("⚫ Offline",
						"streamer", streamer.Username,
						"balance", balance)
				}
			}
		}(s)
	}

	wg.Wait()
	m.log.Info("Channel points context loaded", "count", len(streamers))
}

// checkAllStreamersOnline checks online status for all streamers
func (m *Miner) checkAllStreamersOnline(ctx context.Context) {
	streamers := m.getStreamers()
	if len(streamers) == 0 {
		return
	}

	m.log.Info("Checking initial online status", "count", len(streamers), "workers", constants.StartupWorkers)

	sem := make(chan struct{}, constants.StartupWorkers)
	var wg sync.WaitGroup
	var onlineCount, offlineCount int
	var mu sync.Mutex

	for _, s := range streamers {
		if ctx.Err() != nil {
			break
		}

		wg.Add(1)
		go func(streamer *model.Streamer) {
			defer wg.Done()
			sem <- struct{}{}        // acquire semaphore
			defer func() { <-sem }() // release semaphore

			if err := m.twitch.CheckStreamerOnline(ctx, streamer); err != nil {
				m.log.Debug("Failed to check online status",
					"streamer", streamer.Username, "error", err)
				return
			}

			streamer.Mu.RLock()
			isOnline := streamer.IsOnline
			category := streamer.ResolveCategory()
			viewers := 0
			if streamer.Stream != nil {
				viewers = streamer.Stream.ViewersCount
			}
			streamer.Mu.RUnlock()

			mu.Lock()
			if isOnline {
				onlineCount++
				mu.Unlock()
				m.log.Info("🟢 Online",
					"streamer", streamer.Username,
					"category", category,
					"viewers", viewers)
			} else {
				offlineCount++
				mu.Unlock()
			}
		}(s)
	}

	wg.Wait()
	m.log.Info("Initial online status check complete",
		"online", onlineCount,
		"offline", offlineCount,
		"total", len(streamers))

	// Channels that were already live never trigger a stream-up event, so their
	// chat is only joined once the online state above is known.
	m.syncInitialChatPresence()
}

func (m *Miner) subscribeAllTopics(ctx context.Context) error {
	userID := m.twitch.AuthProvider().UserID()
	streamers := m.getStreamers()

	var topics []*model.PubSubTopic

	topics = append(topics, model.NewUserTopic(model.PubSubTopicCommunityPoints, userID))

	for _, s := range streamers {
		s.Mu.RLock()
		makePred := s.Settings != nil && s.Settings.MakePredictions
		s.Mu.RUnlock()
		if makePred {
			topics = append(topics, model.NewUserTopic(model.PubSubTopicPredictionsUser, userID))
			break
		}
	}

	for _, s := range streamers {
		topics = append(topics, m.streamerTopics(s)...)
	}

	return m.pubsub.Subscribe(ctx, topics)
}

func (m *Miner) streamerTopics(s *model.Streamer) []*model.PubSubTopic {
	s.Mu.RLock()
	defer s.Mu.RUnlock()

	var topics []*model.PubSubTopic

	topics = append(topics, model.NewStreamerTopic(model.PubSubTopicVideoPlayback, s))

	if s.Settings == nil {
		return topics
	}

	if s.Settings.FollowRaid {
		topics = append(topics, model.NewStreamerTopic(model.PubSubTopicRaid, s))
	}
	if s.Settings.MakePredictions {
		topics = append(topics, model.NewStreamerTopic(model.PubSubTopicPredictions, s))
	}
	if s.Settings.ClaimMoments {
		topics = append(topics, model.NewStreamerTopic(model.PubSubTopicCommunityMoments, s))
	}
	if s.Settings.CommunityGoalsEnabled {
		topics = append(topics, model.NewStreamerTopic(model.PubSubTopicCommunityGoals, s))
	}
	return topics
}

// syncInitialChatPresence applies the configured chat presence to every
// streamer based on its current online state. It runs before the initial online
// check, to enter chats that do not depend on it, and again afterwards, when
// the online state is known.
func (m *Miner) syncInitialChatPresence() {
	for _, s := range m.getStreamers() {
		s.Mu.RLock()
		isOnline := s.IsOnline
		s.Mu.RUnlock()

		m.updateChatPresence(s, isOnline)
	}
}

// HandlePubSubMessage implements the [pubsub.MessageHandler] interface.
// It delegates to the handler logic in handler.go.
func (m *Miner) HandlePubSubMessage(ctx context.Context, msg *model.Message) {
	m.handleMessage(ctx, msg)
}

func oneTimeEventMessage(event model.Event, username string) string {
	switch event {
	case model.EventAccountConfigReloaded:
		return fmt.Sprintf("🔄 Account config reloaded from DB — %s", username)
	default:
		return fmt.Sprintf("%s — %s", string(event), username)
	}
}
