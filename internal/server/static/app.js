(function () {
  "use strict";

  const REFRESH_INTERVAL = 30000; // 30 seconds
  const FILTER_REFRESH_INTERVAL = 60000; // 60 seconds

  function setStatus(message, kind) {
    var banner = document.getElementById("dashboard-status");
    if (!banner) return;
    if (!message) {
      banner.textContent = "";
      banner.className = "status-banner hidden";
      return;
    }
    banner.textContent = message;
    banner.className = "status-banner " + (kind || "info");
  }

  // ── Debounce utility ──────────────────────────────────────────────────
  function debounce(fn, delay) {
    var timer;
    return function () {
      clearTimeout(timer);
      timer = setTimeout(fn, delay);
    };
  }

  // ── Fetch helper ──────────────────────────────────────────────────────
  async function fetchJSON(url) {
    const resp = await fetch(url);
    if (!resp.ok) throw new Error("HTTP " + resp.status + " for " + url);
    return resp.json();
  }

  // ── Formatting ────────────────────────────────────────────────────────
  function formatPoints(n) {
    if (n >= 1000000) return (n / 1000000).toFixed(1) + "M";
    if (n >= 1000) return (n / 1000).toFixed(1) + "K";
    return n.toLocaleString();
  }

  function escapeHTML(str) {
    var div = document.createElement("div");
    div.appendChild(document.createTextNode(str));
    return div.innerHTML;
  }

  // ── Filter helpers ────────────────────────────────────────────────────
  function buildFilterParams() {
    var params = new URLSearchParams();
    var account = document.getElementById("filter-account").value;
    var channel = document.getElementById("filter-channel").value.trim();
    var category = document.getElementById("filter-category").value;
    var online = document.getElementById("filter-online").value;

    if (account) params.set("account", account);
    if (channel) params.set("channel", channel);
    if (category) params.set("category", category);
    if (online) params.set("online", online);

    return params.toString();
  }

  function populateSelect(selectId, items, allLabel) {
    var el = document.getElementById(selectId);
    var current = el.value;
    // Keep the first "All …" option, rebuild the rest.
    el.innerHTML = '<option value="">' + allLabel + "</option>";
    items.forEach(function (item) {
      var opt = document.createElement("option");
      opt.value = item;
      opt.textContent = item;
      el.appendChild(opt);
    });
    // Restore previous selection if still valid.
    if (current && items.indexOf(current) !== -1) {
      el.value = current;
    }
  }

  async function loadFilters() {
    try {
      var data = await fetchJSON("/api/filters");
      populateSelect("filter-account", data.accounts || [], "All Accounts");
      populateSelect("filter-category", data.categories || [], "All Categories");
    } catch (err) {
      console.error("Failed to load filters:", err);
      setStatus("Failed to load dashboard filters. Check API access or server logs.", "error");
    }
  }

  function clearFilters() {
    document.getElementById("filter-account").value = "";
    document.getElementById("filter-channel").value = "";
    document.getElementById("filter-category").value = "";
    document.getElementById("filter-online").value = "";
    refresh();
  }

  function formatTimestamp(iso) {
    if (!iso) return "Unknown";
    var date = new Date(iso);
    if (Number.isNaN(date.getTime()) || date.getUTCFullYear() <= 1) return "Unknown";
    return date.toLocaleString();
  }

  function renderWatchHealth(streamer) {
    var status = streamer.watch_status || "unknown";
    var labels = {
      healthy: "Progress updating",
      monitoring: "Monitoring first progress update",
      stalled: "Progress stalled",
      not_watching: "Not currently watched",
      awaiting_response: "No recent watch-event response",
      offline: "Offline",
      unknown: "Unknown",
    };
    var label = labels[status] || labels.unknown;
    return (
      '<div class="watch-health">' +
      '<div class="watch-health-header"><span>Watch health</span><span class="badge health-' + escapeHTML(status) + '">' + escapeHTML(label) + "</span></div>" +
      '<div class="watch-health-meta">Last event attempt: ' + escapeHTML(formatTimestamp(streamer.last_watch_attempt_at)) + "</div>" +
      '<div class="watch-health-meta">Last Spade response: ' + escapeHTML(formatTimestamp(streamer.last_watch_accepted_at)) + "</div>" +
      (streamer.stalled_cooldown_until ? '<div class="watch-health-meta">Cooldown until: ' + escapeHTML(formatTimestamp(streamer.stalled_cooldown_until)) + "</div>" : "") +
      "</div>"
    );
  }

  // ── Drops rendering ────────────────────────────────────────────────────
  function renderDrops(drops) {
    if (!drops || drops.length === 0) return "";
    return (
      '<div class="drops">' +
      drops
        .map(function (d) {
          var statusClass = "status-in-progress";
          var statusLabel = "In progress";
          if (d.is_claimed) {
            statusClass = "status-claimed";
            statusLabel = "CLAIMED";
          } else if (d.is_claimable) {
            statusClass = "status-claimable";
            statusLabel = "CLAIMABLE";
          }
          return (
            '<div class="drop-item">' +
            '<div class="drop-header">' +
            '<span class="drop-game">' +
            escapeHTML(d.game) +
            "</span>" +
            '<span class="drop-reward">' +
            escapeHTML(d.reward) +
            "</span>" +
            '<span class="drop-status-badge ' +
            statusClass +
            '">' +
            statusLabel +
            "</span>" +
            "</div>" +
            '<div class="drop-bar-bg">' +
            '<div class="drop-bar-fill" style="width:' +
            d.progress_percent +
            '%"></div>' +
            "</div>" +
            '<div class="drop-bar-label">' +
            d.progress_percent +
            "% (" +
            d.watched_minutes +
            "/" +
            d.required_minutes +
            "m)</div>" +
            '<div class="drop-progress-meta">' +
            (d.progress_observed
              ? "Last observed progress: " + d.last_observed_minutes + "m · observed " + formatTimestamp(d.last_progress_observed_at)
              : "Progress observation: unknown") +
            "</div>" +
            "</div>"
          );
        })
        .join("") +
      "</div>"
    );
  }

  // ── Rendering ─────────────────────────────────────────────────────────
  function renderStreamers(streamers) {
    var grid = document.getElementById("streamers-grid");
    if (!streamers || streamers.length === 0) {
      grid.innerHTML = '<div class="loading">No streamers tracked yet.</div>';
      return;
    }

    // Sort: online first, then by points descending.
    streamers.sort(function (a, b) {
      if (a.is_online !== b.is_online) return b.is_online ? 1 : -1;
      return b.channel_points - a.channel_points;
    });

    grid.innerHTML = streamers
      .map(function (s) {
        var statusClass = s.is_online ? "online" : "offline";
        var statusText = s.is_online ? "Online" : "Offline";
        var categoryBadge = s.is_category_watched ? '<span class="badge category">CAT</span>' : "";
        var accountBadge = s.account ? '<span class="badge account">' + escapeHTML(s.account) + "</span>" : "";
        var gameText = s.game ? escapeHTML(s.game) : "";
        var viewersText = s.is_online ? s.viewers_count + " viewers" : "";
        var details = [gameText, viewersText].filter(Boolean).join(" · ");

        return '<div class="streamer-card ' + statusClass + '">' + '  <div class="name"><a href="' + escapeHTML(s.streamer_url) + '" target="_blank">' + escapeHTML(s.display_name || s.username) + "</a>" + accountBadge + "</div>" + '  <div class="status">' + '    <span class="badge ' + statusClass + '">' + statusText + "</span>" + categoryBadge + "  </div>" + '  <div class="details">' + '    <span class="points">' + formatPoints(s.channel_points) + " pts</span>" + (details ? " · " + details : "") + (s.title ? "<br><em>" + escapeHTML(s.title) + "</em>" : "") + "  </div>" + renderWatchHealth(s) + renderDrops(s.active_drops) + "</div>";
      })
      .join("");
  }

  function formatBytes(bytes) {
    if (!Number.isFinite(bytes) || bytes < 0) return "Unknown";
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + " KB";
    if (bytes < 1024 * 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(1) + " MB";
    return (bytes / (1024 * 1024 * 1024)).toFixed(2) + " GB";
  }

  function formatUptime(seconds) {
    var total = Math.max(0, Math.floor(seconds || 0));
    var days = Math.floor(total / 86400);
    var hours = Math.floor((total % 86400) / 3600);
    var minutes = Math.floor((total % 3600) / 60);
    return (days ? days + "d " : "") + hours + "h " + minutes + "m";
  }

  function renderRuntime(metrics) {
    var values = [
      ["Uptime", formatUptime(metrics.uptime_seconds)],
      ["Goroutines", Number(metrics.goroutines || 0).toLocaleString()],
      ["Heap in use", formatBytes(metrics.heap_in_use_bytes)],
      ["Heap allocated", formatBytes(metrics.heap_alloc_bytes)],
      ["Go runtime system memory", formatBytes(metrics.sys_bytes)],
      ["GC cycles", Number(metrics.num_gc || 0).toLocaleString()],
      ["Active accounts", Number(metrics.active_accounts || 0).toLocaleString()],
      ["Streamers", Number(metrics.online_streamers || 0).toLocaleString() + " online / " + Number(metrics.total_streamers || 0).toLocaleString() + " tracked"],
    ];
    document.getElementById("runtime-metrics").innerHTML = values
      .map(function (item) {
        return '<div class="runtime-card"><span class="runtime-label">' + escapeHTML(item[0]) + '</span><strong class="runtime-value">' + escapeHTML(item[1]) + "</strong></div>";
      })
      .join("");
  }

  function renderStats(stats) {
    document.getElementById("total-streamers").textContent = stats.total_streamers;
    document.getElementById("online-streamers").textContent = stats.online_streamers;
    document.getElementById("total-points").textContent = formatPoints(stats.total_points);

    var tbody = document.getElementById("history-body");
    if (!stats.history || Object.keys(stats.history).length === 0) {
      tbody.innerHTML = '<tr><td colspan="3" class="table-message">No history yet</td></tr>';
      return;
    }

    var rows = Object.keys(stats.history).map(function (reason) {
      var entry = stats.history[reason];
      return { reason: reason, counter: entry.counter, amount: entry.amount };
    });

    // Sort by amount descending.
    rows.sort(function (a, b) {
      return b.amount - a.amount;
    });

    tbody.innerHTML = rows
      .map(function (r) {
        return "<tr>" + "<td>" + escapeHTML(r.reason) + "</td>" + "<td>" + r.counter + "</td>" + "<td>" + formatPoints(r.amount) + "</td>" + "</tr>";
      })
      .join("");
  }

  // ── Data refresh ──────────────────────────────────────────────────────
  async function refresh() {
    setStatus("Refreshing dashboard data...", "info");
    try {
      var filterQuery = buildFilterParams();
      var separator = filterQuery ? "?" + filterQuery : "";
      var results = await Promise.all([
        fetchJSON("/api/streamers" + separator),
        fetchJSON("/api/stats" + separator),
        fetchJSON("/api/runtime"),
      ]);
      renderStreamers(results[0]);
      renderStats(results[1]);
      renderRuntime(results[2]);
      setStatus("", "");
    } catch (err) {
      console.error("Dashboard refresh error:", err);
      document.getElementById("streamers-grid").innerHTML = '<div class="loading">Dashboard data could not be loaded.</div>';
      document.getElementById("history-body").innerHTML =
        '<tr><td colspan="3" class="table-message error">Dashboard data could not be loaded.</td></tr>';
      setStatus("Failed to refresh dashboard data. Verify authentication and backend connectivity.", "error");
    }
  }

  // ── Event listeners ───────────────────────────────────────────────────
  function initFilterListeners() {
    var selects = ["filter-account", "filter-category", "filter-online"];
    selects.forEach(function (id) {
      document.getElementById(id).addEventListener("change", function () {
        refresh();
      });
    });

    // Debounced text input for channel search.
    document.getElementById("filter-channel").addEventListener(
      "input",
      debounce(function () {
        refresh();
      }, 300),
    );

    document.getElementById("clear-filters").addEventListener("click", clearFilters);
  }

  // ── Bootstrap ─────────────────────────────────────────────────────────
  initFilterListeners();
  loadFilters();
  refresh();

  // Auto-refresh data.
  setInterval(refresh, REFRESH_INTERVAL);

  // Periodically refresh filter options.
  setInterval(loadFilters, FILTER_REFRESH_INTERVAL);
})();
