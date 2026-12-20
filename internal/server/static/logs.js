(function () {
  "use strict";

  const REFRESH_INTERVAL = 30000;
  const FILTER_REFRESH_INTERVAL = 60000;
  const PAGE_SIZE = 100;

  // Category display config
  const CATEGORY_CONFIG = {
    drops: { label: "Drops" },
    points: { label: "Points" },
    bets: { label: "Bets" },
    raids: { label: "Raids" },
    streams: { label: "Streams" },
    other: { label: "Other" },
  };

  // Category to events mapping (must match backend)
  const CATEGORY_EVENTS = {
    drops: ["DROP_CLAIM", "DROP_CLAIM_AVAILABLE", "DROP_STATUS", "DROP_MILESTONE"],
    points: ["GAIN_FOR_WATCH", "GAIN_FOR_WATCH_STREAK", "GAIN_FOR_CLAIM", "GAIN_FOR_RAID", "BONUS_CLAIM"],
    bets: ["BET_START", "BET_WIN", "BET_LOSE", "BET_REFUND", "BET_FILTERS", "BET_GENERAL", "BET_FAILED"],
    raids: ["JOIN_RAID"],
    streams: ["STREAMER_ONLINE", "STREAMER_OFFLINE"],
    other: ["MOMENT_CLAIM", "CHAT_MENTION", "GIFTED_SUB"],
  };

  // ── Utility functions ────────────────────────────────────────────────
  function debounce(fn, ms) {
    let timer;
    return function (...args) {
      clearTimeout(timer);
      timer = setTimeout(() => fn.apply(this, args), ms);
    };
  }

  async function fetchJSON(url) {
    const res = await fetch(url);
    if (!res.ok) throw new Error(res.statusText);
    return res.json();
  }

  function formatPoints(n) {
    return Number(n).toLocaleString("en-US");
  }

  function formatLastClaimed(iso) {
    if (!iso) return "\u2014";
    const date = new Date(iso);
    if (Number.isNaN(date.getTime()) || date.getUTCFullYear() <= 1) return "\u2014";
    return date.toLocaleString("en-GB", {
      year: "numeric",
      month: "2-digit",
      day: "2-digit",
      hour: "2-digit",
      minute: "2-digit",
      second: "2-digit",
    });
  }

  function escapeHTML(str) {
    const d = document.createElement("div");
    d.textContent = str;
    return d.innerHTML;
  }

  // ── Filter helpers ───────────────────────────────────────────────────
  function buildFilterParams() {
    const params = new URLSearchParams();
    const account = document.getElementById("filter-account").value;
    const channel = document.getElementById("filter-channel").value.trim();
    const category = document.getElementById("filter-category").value;
    const event = document.getElementById("filter-event").value;
    const from = document.getElementById("filter-from").value;
    const to = document.getElementById("filter-to").value;
    if (account) params.set("account", account);
    if (channel) params.set("channel", channel);
    if (category) params.set("category", category);
    if (event) params.set("event", event);
    if (from) params.set("from", new Date(from).toISOString());
    if (to) params.set("to", new Date(to).toISOString());
    return params.toString();
  }

  function populateSelect(id, items, defaultLabel, displayMap) {
    const sel = document.getElementById(id);
    const current = sel.value;
    sel.innerHTML = '<option value="">' + defaultLabel + "</option>";
    items.forEach(function (item) {
      const label = displayMap ? displayMap[item] || item : item;
      sel.innerHTML += '<option value="' + escapeHTML(item) + '">' + escapeHTML(label) + "</option>";
    });
    sel.value = current;
  }

  async function loadFilters() {
    try {
      const data = await fetchJSON("/api/event-filters");
      populateSelect("filter-account", data.accounts || [], "All Accounts");
      populateSelect("filter-event", data.events || [], "All Events");
    } catch (e) {
      console.error("Failed to load filters:", e);
    }
  }

  function clearFilters() {
    document.getElementById("filter-account").value = "";
    document.getElementById("filter-channel").value = "";
    document.getElementById("filter-category").value = "";
    document.getElementById("filter-event").value = "";
    document.getElementById("filter-from").value = "";
    document.getElementById("filter-to").value = "";
    refresh();
  }

  // ── Sort state ───────────────────────────────────────────────────────
  let currentSort = { key: "amount", dir: "desc" };

  function sortValue(entry, key) {
    // Timestamps must compare as instants: RFC 3339 fractions are optional,
    // so a plain string compare orders "...:22Z" after "...:22.5Z".
    if (key === "last_at") {
      const time = Date.parse(entry.last_at);
      return Number.isNaN(time) ? 0 : time;
    }
    const value = entry[key];
    return typeof value === "string" ? value.toLowerCase() : value;
  }

  function sortEntries(entries, key, dir) {
    return entries.slice().sort(function (a, b) {
      const va = sortValue(a, key),
        vb = sortValue(b, key);
      if (va < vb) return dir === "asc" ? -1 : 1;
      if (va > vb) return dir === "asc" ? 1 : -1;
      return 0;
    });
  }

  function handleSort(key) {
    if (currentSort.key === key) {
      currentSort.dir = currentSort.dir === "asc" ? "desc" : "asc";
    } else {
      currentSort.key = key;
      currentSort.dir = key === "count" || key === "amount" || key === "last_at" ? "desc" : "asc";
    }
    updateSortIndicators();
    renderTable(lastEntries);
  }

  function updateSortIndicators() {
    document.querySelectorAll("#events-table th[data-sort]").forEach(function (th) {
      if (th.dataset.sort === currentSort.key) {
        th.setAttribute("aria-sort", currentSort.dir === "asc" ? "ascending" : "descending");
        return;
      }
      th.setAttribute("aria-sort", "none");
    });
  }

  // ── Render category summary cards ────────────────────────────────────
  function renderCategorySummary(entries) {
    const container = document.getElementById("category-summary");

    // Aggregate by category
    const catTotals = {};
    for (const cat of Object.keys(CATEGORY_CONFIG)) {
      catTotals[cat] = { count: 0, amount: 0 };
    }
    for (const entry of entries) {
      for (const [cat, events] of Object.entries(CATEGORY_EVENTS)) {
        if (events.includes(entry.event)) {
          catTotals[cat].count += entry.count;
          catTotals[cat].amount += entry.amount;
          break;
        }
      }
    }

    container.innerHTML = Object.entries(CATEGORY_CONFIG)
      .map(function ([key, cfg]) {
        const totals = catTotals[key];
        return '<div class="category-card">' + '<div class="category-header">' + '<span class="category-label">' + cfg.label + "</span>" + "</div>" + '<div class="category-stats">' + '<span class="category-points">' + formatPoints(totals.amount) + " pts</span>" + '<span class="category-count">' + formatPoints(totals.count) + " events</span>" + "</div>" + "</div>";
      })
      .join("");
  }

  // ── Render events table ──────────────────────────────────────────────
  let lastEntries = [];
  let totalEntries = 0;

  function updateExportLinks() {
    const params = new URLSearchParams(buildFilterParams());
    params.set("format", "csv");
    document.getElementById("export-csv").href = "/api/events?" + params.toString();
    params.set("format", "json");
    document.getElementById("export-json").href = "/api/events?" + params.toString();
  }

  function updatePagination() {
    document.getElementById("events-count").textContent =
      "Showing " + lastEntries.length.toLocaleString("en-US") + " of " + totalEntries.toLocaleString("en-US") + " events";
    document.getElementById("load-more").classList.toggle("hidden", lastEntries.length >= totalEntries);
  }

  function renderTable(entries) {
    const sorted = sortEntries(entries, currentSort.key, currentSort.dir);
    const tbody = document.getElementById("events-body");

    if (sorted.length === 0) {
      tbody.innerHTML = '<tr><td colspan="6" class="table-message">No events found</td></tr>';
      return;
    }

    tbody.innerHTML = sorted
      .map(function (e) {
        return "<tr>" + "<td>" + escapeHTML(e.event) + "</td>" + "<td>" + escapeHTML(e.streamer) + "</td>" + "<td>" + escapeHTML(e.account) + "</td>" + '<td class="last-claimed">' + escapeHTML(formatLastClaimed(e.last_at)) + "</td>" + "<td>" + formatPoints(e.count) + "</td>" + '<td class="points">' + formatPoints(e.amount) + "</td>" + "</tr>";
      })
      .join("");
  }

  // ── Main refresh function ────────────────────────────────────────────
  async function refresh() {
    try {
      const params = new URLSearchParams(buildFilterParams());
      params.set("limit", String(PAGE_SIZE));
      params.set("offset", "0");
      updateExportLinks();
      const page = await fetchJSON("/api/events?" + params.toString());
      lastEntries = page.data || [];
      totalEntries = page.total || 0;
      renderCategorySummary(lastEntries);
      renderTable(lastEntries);
      updatePagination();
    } catch (e) {
      console.error("Failed to refresh:", e);
    }
  }

  async function loadMore() {
    const button = document.getElementById("load-more");
    button.disabled = true;
    try {
      const params = new URLSearchParams(buildFilterParams());
      params.set("limit", String(PAGE_SIZE));
      params.set("offset", String(lastEntries.length));
      const page = await fetchJSON("/api/events?" + params.toString());
      lastEntries = lastEntries.concat(page.data || []);
      totalEntries = page.total || 0;
      renderCategorySummary(lastEntries);
      renderTable(lastEntries);
      updatePagination();
    } catch (e) {
      console.error("Failed to load more events:", e);
    } finally {
      button.disabled = false;
    }
  }

  // ── Bootstrap ────────────────────────────────────────────────────────
  document.addEventListener("DOMContentLoaded", function () {
    // Filter event listeners
    document.getElementById("filter-account").addEventListener("change", refresh);
    document.getElementById("filter-category").addEventListener("change", refresh);
    document.getElementById("filter-event").addEventListener("change", refresh);
    document.getElementById("filter-from").addEventListener("change", refresh);
    document.getElementById("filter-to").addEventListener("change", refresh);
    document.getElementById("filter-channel").addEventListener("input", debounce(refresh, 300));
    document.getElementById("clear-filters").addEventListener("click", clearFilters);
    document.getElementById("load-more").addEventListener("click", loadMore);

    // Sort event listeners
    document.querySelectorAll("#events-table .th-sort").forEach(function (button) {
      button.addEventListener("click", function () {
        handleSort(button.closest("th").dataset.sort);
      });
    });

    // Initial load
    loadFilters();
    refresh();
    updateSortIndicators();

    // Auto-refresh
    setInterval(refresh, REFRESH_INTERVAL);
    setInterval(loadFilters, FILTER_REFRESH_INTERVAL);
  });
})();
