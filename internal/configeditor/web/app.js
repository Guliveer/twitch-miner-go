(function () {
  'use strict';

  let currentAccount = null;
  let accounts = [];
  let schema = null;
  let isDirty = false;

  const NOTIFICATION_PROVIDERS = ['telegram', 'discord', 'webhook', 'matrix', 'pushover', 'gotify'];

  // ─── API ───

  async function api(method, path, body) {
    const opts = { method, headers: { 'Content-Type': 'application/json' } };
    if (body) opts.body = JSON.stringify(body);
    const res = await fetch('/api' + path, opts);
    const data = await res.json();
    if (!res.ok) throw new Error(data.error || data.errors?.join(', ') || 'Request failed');
    return data;
  }

  async function fetchAccounts() { return api('GET', '/accounts'); }
  async function fetchSchema() { return api('GET', '/schema'); }
  async function fetchConfig(name) { return api('GET', '/accounts/' + encodeURIComponent(name)); }
  async function saveConfig(name, config) { return api('PUT', '/accounts/' + encodeURIComponent(name), { config }); }
  async function createConfig(name, config) { return api('POST', '/accounts', { name, config }); }
  async function deleteConfig(name) { return api('DELETE', '/accounts/' + encodeURIComponent(name)); }

  async function fetchBackups(name) {
    return api('GET', '/accounts/' + encodeURIComponent(name) + '/backups');
  }

  async function fetchBackupDiff(name, id) {
    return api('GET', '/accounts/' + encodeURIComponent(name) + '/backups/' + encodeURIComponent(id));
  }

  async function restoreBackup(name, id) {
    return api('POST', '/accounts/' + encodeURIComponent(name) + '/backups/' + encodeURIComponent(id) + '/restore');
  }

  function showBackupDiff(name, id) {
    fetchBackupDiff(name, id).then((result) => {
      const pre = el('pre', { className: 'backup-diff' }, (result.diff || []).join('\n'));
      showModal('Backup Diff · ' + id, pre, [
        { label: 'Close', class: 'btn-primary' },
      ]);
    }).catch((err) => showToast('Could not load backup diff: ' + err.message, 'error'));
  }

  function confirmBackupRestore(name, id) {
    const body = el('div', {}, [
      el('p', {}, 'Restore the configuration saved in backup ' + id + '?'),
      el('p', {}, 'The current configuration will be backed up before it is replaced.'),
    ]);
    showModal('Restore Configuration', body, [
      { label: 'Cancel', class: 'btn-ghost' },
      {
        label: 'Restore', class: 'btn-primary', action: async () => {
          try {
            await restoreBackup(name, id);
            showToast('Configuration restored!', 'success');
            await selectAccount(name);
          } catch (err) {
            showToast('Restore failed: ' + err.message, 'error');
          }
        },
      },
    ]);
  }

  async function handleBackupHistory() {
    if (!currentAccount) return;
    try {
      const backups = await fetchBackups(currentAccount);
      if (!backups.length) {
        showModal('Backup History', 'No backups are available for this account yet.', [
          { label: 'Close', class: 'btn-primary' },
        ]);
        return;
      }
      const list = el('div', { className: 'backup-list' });
      backups.forEach((backup) => {
        const created = new Date(backup.created_at).toLocaleString();
        const item = el('div', { className: 'backup-item' }, [
          el('div', { className: 'backup-meta' }, [
            el('strong', {}, created),
            el('small', {}, (backup.size_bytes / 1024).toFixed(1) + ' KB · ' + backup.id),
          ]),
          el('div', { className: 'backup-actions' }, [
            el('button', { type: 'button', className: 'btn btn-ghost', onclick: () => showBackupDiff(currentAccount, backup.id) }, 'View diff'),
            el('button', { type: 'button', className: 'btn btn-primary', onclick: () => confirmBackupRestore(currentAccount, backup.id) }, 'Restore'),
          ]),
        ]);
        list.appendChild(item);
      });
      showModal('Backup History', list, [
        { label: 'Close', class: 'btn-primary' },
      ]);
    } catch (err) {
      showToast('Could not load backup history: ' + err.message, 'error');
    }
  }

  // ─── DOM Helpers ───

  function el(tag, attrs, children) {
    const node = document.createElement(tag);
    if (attrs) {
      for (const [k, v] of Object.entries(attrs)) {
        if (k === 'className') node.className = v;
        else if (k === 'dataset') Object.assign(node.dataset, v);
        else if (k.startsWith('on')) node[k] = v;
        else node.setAttribute(k, v);
      }
    }
    if (children) {
      if (typeof children === 'string') node.textContent = children;
      else if (Array.isArray(children)) children.forEach((c) => { if (c) node.appendChild(c); });
      else node.appendChild(children);
    }
    return node;
  }

  // Labels in the dynamic rows are siblings of their control, so they need an
  // explicit association through matching ids.
  let dynamicFieldId = 0;

  function labeledField(text, control) {
    if (!control.id) control.id = 'dyn-field-' + (++dynamicFieldId);
    return el('div', { className: 'form-field' }, [
      el('label', { for: control.id, style: 'font-size:0.75rem' }, text),
      control,
    ]);
  }

  // ─── Drag & Drop Reordering ───

  const REORDERABLE_FLAG = '__reorderableBound';

  // makeReorderable turns `container` into a drop-target whose direct children
  // matching `itemSelector` can be reordered via .drag-handle drags OR via
  // Alt+ArrowUp/Down on a focused handle (keyboard a11y).
  //
  // Uses a single listener per container (event delegation) so dynamically
  // added items are automatically reorderable. Safe to call multiple times on
  // the same container — subsequent calls are no-ops.
  function makeReorderable(container, itemSelector, onReorder) {
    if (!container || container[REORDERABLE_FLAG]) return;
    container[REORDERABLE_FLAG] = true;

    const notify = onReorder || markDirty;
    let draggedItem = null;
    let autoScrollRaf = 0;
    let autoScrollDelta = 0;

    function clearDropHints() {
      container.querySelectorAll('.drop-before, .drop-after').forEach((n) => {
        n.classList.remove('drop-before', 'drop-after');
      });
    }

    function findItem(target) {
      if (!target || target === container) return null;
      return target.closest(itemSelector);
    }

    function isHorizontal(item) {
      const parent = item.parentElement;
      if (!parent) return false;
      const style = window.getComputedStyle(parent);
      if (style.display === 'flex') return style.flexDirection.startsWith('row');
      return parent.classList.contains('chip-select') || parent.classList.contains('tag-list') || parent.classList.contains('ordered-available-wrap');
    }

    function computeDropSide(item, clientX, clientY) {
      const rect = item.getBoundingClientRect();
      if (isHorizontal(item)) {
        return clientX < rect.left + rect.width / 2 ? 'before' : 'after';
      }
      return clientY < rect.top + rect.height / 2 ? 'before' : 'after';
    }

    function autoScroll() {
      if (!autoScrollDelta) { autoScrollRaf = 0; return; }
      const scroller = container.closest('.editor') || document.scrollingElement;
      if (scroller) scroller.scrollTop += autoScrollDelta;
      autoScrollRaf = requestAnimationFrame(autoScroll);
    }

    function updateAutoScroll(clientY) {
      const scroller = container.closest('.editor');
      if (!scroller) { autoScrollDelta = 0; return; }
      const rect = scroller.getBoundingClientRect();
      const zone = 40;
      if (clientY < rect.top + zone) autoScrollDelta = -8;
      else if (clientY > rect.bottom - zone) autoScrollDelta = 8;
      else autoScrollDelta = 0;
      if (autoScrollDelta && !autoScrollRaf) autoScrollRaf = requestAnimationFrame(autoScroll);
    }

    container.addEventListener('dragstart', (e) => {
      const handle = e.target.closest && e.target.closest('.drag-handle');
      if (!handle || !container.contains(handle)) return;
      const item = findItem(handle);
      if (!item || item.parentElement !== container && !container.contains(item)) return;
      draggedItem = item;
      item.classList.add('dragging');
      try {
        e.dataTransfer.effectAllowed = 'move';
        // Required for Firefox to actually start the drag.
        e.dataTransfer.setData('text/plain', '');
      } catch (_) { /* some browsers throw in restrictive contexts */ }
    });

    container.addEventListener('dragover', (e) => {
      if (!draggedItem) return;
      const overItem = findItem(e.target);
      if (!overItem || overItem === draggedItem) {
        clearDropHints();
        e.preventDefault();
        return;
      }
      e.preventDefault();
      e.dataTransfer.dropEffect = 'move';
      clearDropHints();
      const side = computeDropSide(overItem, e.clientX, e.clientY);
      overItem.classList.add(side === 'before' ? 'drop-before' : 'drop-after');
      updateAutoScroll(e.clientY);
    });

    container.addEventListener('dragleave', (e) => {
      if (!draggedItem) return;
      if (e.target === container || !container.contains(e.relatedTarget)) {
        clearDropHints();
      }
    });

    container.addEventListener('drop', (e) => {
      if (!draggedItem) return;
      e.preventDefault();
      const overItem = findItem(e.target);
      if (overItem && overItem !== draggedItem) {
        const side = computeDropSide(overItem, e.clientX, e.clientY);
        if (side === 'before') overItem.parentNode.insertBefore(draggedItem, overItem);
        else overItem.parentNode.insertBefore(draggedItem, overItem.nextSibling);
        notify();
      }
      clearDropHints();
    });

    container.addEventListener('dragend', () => {
      if (draggedItem) draggedItem.classList.remove('dragging');
      draggedItem = null;
      autoScrollDelta = 0;
      if (autoScrollRaf) { cancelAnimationFrame(autoScrollRaf); autoScrollRaf = 0; }
      clearDropHints();
    });

    // Keyboard reordering (a11y): Alt+Up/Down while focused on a handle.
    container.addEventListener('keydown', (e) => {
      if (!e.altKey || (e.key !== 'ArrowUp' && e.key !== 'ArrowDown')) return;
      const handle = e.target.closest && e.target.closest('.drag-handle');
      if (!handle || !container.contains(handle)) return;
      const item = findItem(handle);
      if (!item) return;
      e.preventDefault();
      const sibling = e.key === 'ArrowUp' ? item.previousElementSibling : item.nextElementSibling;
      if (!sibling || !sibling.matches(itemSelector)) return;
      if (e.key === 'ArrowUp') item.parentNode.insertBefore(item, sibling);
      else item.parentNode.insertBefore(item, sibling.nextSibling);
      notify();
      handle.focus();
    });
  }

  function dragHandle(extraClass) {
    return el('span', {
      className: 'drag-handle' + (extraClass ? ' ' + extraClass : ''),
      draggable: 'true',
      tabindex: '0',
      role: 'button',
      'aria-label': 'Reorder item (drag, or press Alt+Up/Down)',
      title: 'Drag to reorder (Alt+Up/Down)',
    }, '⋮⋮');
  }

  // ─── Toast ───

  function showToast(message, type) {
    const container = document.getElementById('toast-container');
    const toast = el('div', { className: 'toast ' + type }, message);
    container.appendChild(toast);
    setTimeout(() => {
      toast.classList.add('fade-out');
      setTimeout(() => toast.remove(), 300);
    }, 3000);
  }

  // ─── Modal ───

  function showModal(title, bodyContent, buttons) {
    document.getElementById('modal-title').textContent = title;
    const bodyEl = document.getElementById('modal-body');
    bodyEl.textContent = '';
    if (typeof bodyContent === 'string') bodyEl.textContent = bodyContent;
    else bodyEl.appendChild(bodyContent);

    const footer = document.getElementById('modal-footer');
    footer.textContent = '';
    buttons.forEach((b) => {
      const btn = el('button', { className: 'btn ' + (b.class || 'btn-ghost'), onclick: () => { hideModal(); if (b.action) b.action(); } }, b.label);
      footer.appendChild(btn);
    });
    const modal = document.getElementById('modal');
    modalReturnFocus = document.activeElement;
    document.getElementById('modal-overlay').classList.remove('hidden');
    const firstControl = modal.querySelector('input, select, textarea, button');
    (firstControl || modal).focus();
  }

  function hideModal() {
    document.getElementById('modal-overlay').classList.add('hidden');
    if (modalReturnFocus && typeof modalReturnFocus.focus === 'function') {
      modalReturnFocus.focus();
    }
    modalReturnFocus = null;
  }

  // Focus returns to the control that opened the dialog once it closes.
  let modalReturnFocus = null;

  // ─── Sidebar ───

  function renderSidebar() {
    const list = document.getElementById('account-list');
    list.textContent = '';
    if (accounts.length === 0) {
      list.appendChild(el('li', { className: 'loading-placeholder' }, 'No accounts found'));
      return;
    }
    accounts.forEach((a) => {
      const meta = [];
      if (a.streamer_count > 0) meta.push(a.streamer_count + (a.streamer_count === 1 ? ' streamer' : ' streamers'));
      if (a.has_category_watcher) meta.push('CW');
      if (a.has_team_watcher) meta.push('TW');
      if (a.has_followers) meta.push('FL');

      const active = currentAccount === a.name;
      const button = el('button', {
        type: 'button',
        className: 'account-item' + (active ? ' active' : ''),
        onclick: () => selectAccount(a.name),
      }, [
        el('span', { className: 'dot ' + (a.enabled ? 'enabled' : 'disabled') }),
        el('span', { className: 'account-name' }, a.name),
        el('span', { className: 'account-meta' }, meta.join(' ')),
      ]);
      if (active) button.setAttribute('aria-current', 'true');
      list.appendChild(el('li', {}, button));
    });
  }

  async function selectAccount(name) {
    if (isDirty && currentAccount !== name) {
      const ok = confirm('You have unsaved changes. Discard?');
      if (!ok) return;
    }
    currentAccount = name;
    isDirty = false;
    renderSidebar();
    try {
      const config = await fetchConfig(name);
      renderEditor(name, config);
    } catch (err) {
      showToast('Failed to load config: ' + err.message, 'error');
    }
  }

  // ─── Editor ───

  function renderEditor(name, config) {
    document.getElementById('editor-placeholder').classList.add('hidden');
    document.getElementById('editor-content').classList.remove('hidden');
    document.getElementById('editor-title').textContent = name;

    const badges = document.getElementById('editor-badges');
    badges.textContent = '';
    if (config.enabled !== false) {
      badges.appendChild(el('span', { className: 'badge badge-enabled' }, 'Enabled'));
    }

    setChecked('cfg-enabled', config.enabled !== false);
    setVal('cfg-max-watch', config.max_watch_streams || schema.defaults.max_watch_streams);
    setVal('cfg-proxy', config.proxy || '');

    renderOrderedMultiSelect(document.getElementById('cfg-priority'), schema.priorities, config.priority || schema.defaults.priority);

    setChecked('cfg-claim-drops-startup', config.features?.claim_drops_startup || false);
    setChecked('cfg-enable-analytics', config.features?.enable_analytics || false);

    const cw = config.category_watcher || {};
    setChecked('cfg-cw-enabled', cw.enabled || false);
    setVal('cfg-cw-interval', cw.poll_interval || schema.defaults.category_watcher_poll_interval);
    setChecked('cfg-cw-drops-only', cw.drops_only || false);
    renderCategories(cw.categories || []);

    const bw = config.badge_watcher || {};
    setChecked('cfg-bw-enabled', bw.enabled || false);
    setVal('cfg-bw-interval', bw.poll_interval || schema.defaults.badge_watcher_poll_interval || '5m');
    setVal('cfg-bw-limit', bw.streamer_limit || 1);

    const tw = config.team_watcher || {};
    setChecked('cfg-tw-enabled', tw.enabled || false);
    setVal('cfg-tw-interval', tw.poll_interval || schema.defaults.team_watcher_poll_interval);
    renderTeams(tw.teams || []);

    const sd = config.streamer_defaults || {};
    renderTriToggle('cfg-sd-predictions', sd.make_predictions);
    renderTriToggle('cfg-sd-follow-raid', sd.follow_raid);
    renderTriToggle('cfg-sd-claim-drops', sd.claim_drops);
    renderTriToggle('cfg-sd-claim-moments', sd.claim_moments);
    renderTriToggle('cfg-sd-watch-streak', sd.watch_streak);
    renderTriToggle('cfg-sd-community-goals', sd.community_goals);
    setVal('cfg-sd-chat', sd.chat || '');

    const bet = sd.bet || {};
    setVal('cfg-bet-strategy', bet.strategy || '');
    setVal('cfg-bet-percentage', bet.percentage ?? '');
    setVal('cfg-bet-gap', bet.percentage_gap ?? '');
    setVal('cfg-bet-max', bet.max_points ?? '');
    setVal('cfg-bet-min', bet.minimum_points ?? '');
    renderTriToggle('cfg-bet-stealth', bet.stealth_mode);
    setVal('cfg-bet-delay', bet.delay ?? '');
    setVal('cfg-bet-delay-mode', bet.delay_mode || '');

    const fc = bet.filter_condition || {};
    setVal('cfg-bet-filter-by', fc.by || '');
    setVal('cfg-bet-filter-where', fc.where || '');
    setVal('cfg-bet-filter-value', fc.value ?? '');

    renderStreamers(config.streamers || []);
    document.getElementById('streamers-count').textContent = (config.streamers || []).length;

    renderTagList('cfg-blacklist', config.blacklist || []);
    renderTagList('cfg-cat-blacklist', config.category_blacklist || []);

    const fol = config.followers || {};
    setChecked('cfg-fol-enabled', fol.enabled || false);
    setVal('cfg-fol-order', fol.order || schema.defaults.followers_order);

    const notif = config.notifications || {};
    const batch = notif.batch || {};
    renderTriToggle('cfg-batch-enabled', batch.enabled);
    setVal('cfg-batch-interval', batch.interval || '');
    setVal('cfg-batch-max', batch.max_entries ?? '');
    renderOrderedMultiSelect(document.getElementById('cfg-batch-immediate'), schema.notification_events, batch.immediate_events || []);

    renderNotificationProviders(notif);

    isDirty = false;
  }

  // ─── Collect Form Data ───

  function collectConfig() {
    const config = {};

    const enabled = getChecked('cfg-enabled');
    if (!enabled) config.enabled = false;

    const maxWatch = getNum('cfg-max-watch');
    if (maxWatch) config.max_watch_streams = maxWatch;

    const priority = getOrderedMultiSelectValues(document.getElementById('cfg-priority'));
    if (priority.length > 0) config.priority = priority;

    const proxy = getVal('cfg-proxy');
    if (proxy) config.proxy = proxy;

    config.features = {};
    if (getChecked('cfg-claim-drops-startup')) config.features.claim_drops_startup = true;
    if (getChecked('cfg-enable-analytics')) config.features.enable_analytics = true;
    if (Object.keys(config.features).length === 0) delete config.features;

    if (getChecked('cfg-cw-enabled') || collectCategories().length > 0) {
      config.category_watcher = {};
      if (getChecked('cfg-cw-enabled')) config.category_watcher.enabled = true;
      const cwInt = getVal('cfg-cw-interval');
      if (cwInt && cwInt !== schema.defaults.category_watcher_poll_interval) config.category_watcher.poll_interval = cwInt;
      if (getChecked('cfg-cw-drops-only')) config.category_watcher.drops_only = true;
      const cats = collectCategories();
      if (cats.length > 0) config.category_watcher.categories = cats;
    }

    if (getChecked('cfg-tw-enabled') || collectTeams().length > 0) {
      config.team_watcher = {};
      if (getChecked('cfg-tw-enabled')) config.team_watcher.enabled = true;
      const twInt = getVal('cfg-tw-interval');
      if (twInt && twInt !== schema.defaults.team_watcher_poll_interval) config.team_watcher.poll_interval = twInt;
      const teams = collectTeams();
      if (teams.length > 0) config.team_watcher.teams = teams;
    }

    if (getChecked('cfg-bw-enabled')) {
      config.badge_watcher = { enabled: true, streamer_limit: getNum('cfg-bw-limit') || 1 };
      const bwInt = getVal('cfg-bw-interval');
      if (bwInt && bwInt !== (schema.defaults.badge_watcher_poll_interval || '5m')) config.badge_watcher.poll_interval = bwInt;
    }

    const sd = collectStreamerDefaults();
    if (Object.keys(sd).length > 0) config.streamer_defaults = sd;

    const streamers = collectStreamers();
    if (streamers.length > 0) config.streamers = streamers;

    const blacklist = getTagValues('cfg-blacklist');
    if (blacklist.length > 0) config.blacklist = blacklist;

    const catBlacklist = getTagValues('cfg-cat-blacklist');
    if (catBlacklist.length > 0) config.category_blacklist = catBlacklist;

    if (getChecked('cfg-fol-enabled')) {
      config.followers = { enabled: true };
      const order = getVal('cfg-fol-order');
      if (order && order !== 'ASC') config.followers.order = order;
    }

    const notif = collectNotifications();
    if (Object.keys(notif).length > 0) config.notifications = notif;

    return config;
  }

  function collectStreamerDefaults() {
    const sd = {};
    assignTriToggle(sd, 'make_predictions', 'cfg-sd-predictions');
    assignTriToggle(sd, 'follow_raid', 'cfg-sd-follow-raid');
    assignTriToggle(sd, 'claim_drops', 'cfg-sd-claim-drops');
    assignTriToggle(sd, 'claim_moments', 'cfg-sd-claim-moments');
    assignTriToggle(sd, 'watch_streak', 'cfg-sd-watch-streak');
    assignTriToggle(sd, 'community_goals', 'cfg-sd-community-goals');
    const chat = getVal('cfg-sd-chat');
    if (chat) sd.chat = chat;

    const bet = {};
    const strategy = getVal('cfg-bet-strategy');
    if (strategy) bet.strategy = strategy;
    assignNum(bet, 'percentage', 'cfg-bet-percentage');
    assignNum(bet, 'percentage_gap', 'cfg-bet-gap');
    assignNum(bet, 'max_points', 'cfg-bet-max');
    assignNum(bet, 'minimum_points', 'cfg-bet-min');
    assignTriToggle(bet, 'stealth_mode', 'cfg-bet-stealth');
    const delay = getNumFloat('cfg-bet-delay');
    if (delay !== null) bet.delay = delay;
    const delayMode = getVal('cfg-bet-delay-mode');
    if (delayMode) bet.delay_mode = delayMode;

    const filterBy = getVal('cfg-bet-filter-by');
    const filterWhere = getVal('cfg-bet-filter-where');
    const filterValue = getNumFloat('cfg-bet-filter-value');
    if (filterBy && filterWhere) {
      bet.filter_condition = { by: filterBy, where: filterWhere, value: filterValue || 0 };
    }

    if (Object.keys(bet).length > 0) sd.bet = bet;
    return sd;
  }

  function collectCategories() {
    const items = document.querySelectorAll('#cfg-cw-categories .dynamic-item');
    return Array.from(items).map((item) => {
      const cat = {};
      cat.slug = item.querySelector('.cat-slug')?.value?.trim() || '';
      const dropsOnly = item.querySelector('.cat-drops-only');
      if (dropsOnly && dropsOnly.value === 'true') cat.drops_only = true;
      else if (dropsOnly && dropsOnly.value === 'false') cat.drops_only = false;
      return cat;
    }).filter((c) => c.slug);
  }

  function collectTeams() {
    const items = document.querySelectorAll('#cfg-tw-teams .dynamic-item');
    return Array.from(items).map((item) => {
      return { name: item.querySelector('.team-name')?.value?.trim() || '' };
    }).filter((t) => t.name);
  }

  function collectStreamers() {
    const items = document.querySelectorAll('#cfg-streamers .dynamic-item');
    return Array.from(items).map((item) => {
      const username = item.querySelector('.streamer-username')?.value?.trim() || '';
      const s = { username };
      const details = item.querySelector('.item-details');
      if (!details) return s;

      const settings = {};

      STREAMER_BEHAVIOR_FIELDS.forEach(([key, , cls]) => {
        const sel = details.querySelector('.' + cls);
        if (sel) assignTriToggleEl(settings, key, sel);
      });

      const chatEl = details.querySelector('.s-chat');
      if (chatEl && chatEl.value) settings.chat = chatEl.value;

      const bet = {};
      const strategyEl = details.querySelector('.s-bet-strategy');
      if (strategyEl && strategyEl.value) bet.strategy = strategyEl.value;
      assignNumFromEl(bet, 'percentage', details.querySelector('.s-bet-percentage'));
      assignNumFromEl(bet, 'percentage_gap', details.querySelector('.s-bet-gap'));
      assignNumFromEl(bet, 'max_points', details.querySelector('.s-bet-max'));
      assignNumFromEl(bet, 'minimum_points', details.querySelector('.s-bet-min'));
      const stealthEl = details.querySelector('.s-bet-stealth');
      if (stealthEl) assignTriToggleEl(bet, 'stealth_mode', stealthEl);
      assignFloatFromEl(bet, 'delay', details.querySelector('.s-bet-delay'));
      const delayModeEl = details.querySelector('.s-bet-delay-mode');
      if (delayModeEl && delayModeEl.value) bet.delay_mode = delayModeEl.value;

      const filterBy = details.querySelector('.s-bet-filter-by')?.value || '';
      const filterWhere = details.querySelector('.s-bet-filter-where')?.value || '';
      const filterValueRaw = details.querySelector('.s-bet-filter-value')?.value;
      if (filterBy && filterWhere) {
        bet.filter_condition = {
          by: filterBy,
          where: filterWhere,
          value: filterValueRaw !== '' && filterValueRaw !== undefined ? parseFloat(filterValueRaw) : 0,
        };
      }

      if (Object.keys(bet).length > 0) settings.bet = bet;
      if (Object.keys(settings).length > 0) s.settings = settings;
      return s;
    }).filter((s) => s.username);
  }

  function assignNumFromEl(obj, key, elem) {
    if (!elem || elem.value === '' || elem.value === undefined) return;
    const n = parseInt(elem.value, 10);
    if (!Number.isNaN(n)) obj[key] = n;
  }

  function assignFloatFromEl(obj, key, elem) {
    if (!elem || elem.value === '' || elem.value === undefined) return;
    const n = parseFloat(elem.value);
    if (!Number.isNaN(n)) obj[key] = n;
  }

  function collectNotifications() {
    const notif = {};
    const batch = {};
    const batchEnabled = getTriToggleValue('cfg-batch-enabled');
    if (batchEnabled !== null) batch.enabled = batchEnabled;
    const batchInt = getVal('cfg-batch-interval');
    if (batchInt) batch.interval = batchInt;
    const batchMax = getNum('cfg-batch-max');
    if (batchMax) batch.max_entries = batchMax;
    const immediate = getOrderedMultiSelectValues(document.getElementById('cfg-batch-immediate'));
    if (immediate.length > 0) batch.immediate_events = immediate;
    if (Object.keys(batch).length > 0) notif.batch = batch;

    NOTIFICATION_PROVIDERS.forEach((p) => {
      const section = document.querySelector('[data-provider="' + p + '"]');
      if (!section) return;
      const enabledEl = section.querySelector('.prov-enabled');
      if (!enabledEl) return;
      const pConfig = {};
      if (enabledEl.checked) pConfig.enabled = true;
      const eventsContainer = section.querySelector('.prov-events');
      const events = eventsContainer ? getOrderedMultiSelectValues(eventsContainer) : [];
      if (events.length > 0) pConfig.events = events;

      if (p === 'telegram') {
        const disNotif = section.querySelector('.prov-disable-notification');
        if (disNotif && disNotif.checked) pConfig.disable_notification = true;
      }
      if (p === 'webhook') {
        const method = section.querySelector('.prov-method');
        if (method && method.value) pConfig.method = method.value;
      }

      if (Object.keys(pConfig).length > 0) notif[p] = pConfig;
    });

    return notif;
  }

  // ─── Render Helpers ───

  // renderOrderedMultiSelect builds a two-column selector: left = selected items
  // in user-defined order (drag-to-reorder, × to remove), right = available items
  // (click to add, preserves schema order). Useful for config fields where both
  // membership AND ordering matter — e.g. `priority` and immediate_events.
  function renderOrderedMultiSelect(container, allValues, selectedValues) {
    container.textContent = '';
    container.classList.add('ordered-select');

    const selectedCol = el('div', { className: 'ordered-select-column selected' }, [
      el('div', { className: 'ordered-select-column-title' }, 'Selected (drag to reorder)'),
    ]);
    const availableWrap = el('div', { className: 'ordered-available-wrap' });
    const availableCol = el('div', { className: 'ordered-select-column available' }, [
      el('div', { className: 'ordered-select-column-title' }, 'Available'),
      availableWrap,
    ]);

    container.appendChild(selectedCol);
    container.appendChild(availableCol);

    function refreshEmptyStates() {
      selectedCol.querySelectorAll('.ordered-empty').forEach((n) => n.remove());
      availableWrap.querySelectorAll('.ordered-empty').forEach((n) => n.remove());
      if (!selectedCol.querySelector('.ordered-item')) {
        selectedCol.appendChild(el('div', { className: 'ordered-empty' }, 'Click a value on the right to add'));
      }
      if (!availableWrap.querySelector('.ordered-available-chip')) {
        availableWrap.appendChild(el('div', { className: 'ordered-empty' }, 'All values selected'));
      }
    }

    function addToAvailable(value) {
      const chip = el('span', {
        className: 'ordered-available-chip',
        dataset: { value: value },
        tabindex: '0',
        role: 'button',
        'aria-label': 'Add ' + value,
      }, value);
      chip.addEventListener('click', () => {
        chip.remove();
        addToSelected(value);
        refreshEmptyStates();
        markDirty();
      });
      chip.addEventListener('keydown', (e) => {
        if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); chip.click(); }
      });
      const targetIdx = allValues.indexOf(value);
      const existing = Array.from(availableWrap.querySelectorAll('.ordered-available-chip'));
      const nextChip = existing.find((c) => allValues.indexOf(c.dataset.value) > targetIdx);
      if (nextChip) availableWrap.insertBefore(chip, nextChip);
      else availableWrap.appendChild(chip);
    }

    function addToSelected(value) {
      const handle = dragHandle();
      const label = el('span', { className: 'ordered-item-label' }, value);
      const remove = el('button', {
        type: 'button',
        className: 'ordered-item-remove',
        'aria-label': 'Remove ' + value,
      }, '×');
      const item = el('div', {
        className: 'ordered-item',
        dataset: { value: value },
      }, [handle, label, remove]);
      remove.addEventListener('click', () => {
        item.remove();
        addToAvailable(value);
        refreshEmptyStates();
        markDirty();
      });
      selectedCol.appendChild(item);
    }

    selectedValues.forEach((v) => { if (allValues.includes(v)) addToSelected(v); });
    allValues.forEach((v) => { if (!selectedValues.includes(v)) addToAvailable(v); });
    refreshEmptyStates();

    makeReorderable(selectedCol, '.ordered-item', markDirty);
  }

  function getOrderedMultiSelectValues(container) {
    if (!container) return [];
    return Array.from(container.querySelectorAll('.ordered-select-column.selected .ordered-item'))
      .map((item) => item.dataset.value);
  }

  function renderTagList(containerId, values, options) {
    const container = document.getElementById(containerId);
    container.textContent = '';
    if (options && options.reorderable) container.dataset.reorderable = '1';
    values.forEach((v) => addTag(container, v));
    if (options && options.reorderable) {
      makeReorderable(container, '.tag', markDirty);
    }
  }

  function addTag(container, value) {
    const removeBtn = el('span', {
      className: 'tag-remove',
      onclick: function () { this.closest('.tag').remove(); markDirty(); },
    }, '\u00d7');
    const children = [];
    if (container && container.dataset && container.dataset.reorderable === '1') {
      children.push(dragHandle('drag-handle-tag'));
    }
    children.push(document.createTextNode(value + ' '));
    children.push(removeBtn);
    const tag = el('span', { className: 'tag', dataset: { value: value } }, children);
    container.appendChild(tag);
    markDirty();
  }

  function getTagValues(containerId) {
    return Array.from(document.querySelectorAll('#' + containerId + ' .tag'))
      .map((t) => t.dataset.value);
  }

  function renderTriToggle(containerId, value) {
    const select = document.getElementById(containerId);
    select.textContent = '';
    const strVal = value === undefined || value === null ? '' : String(value);

    [['', 'Default'], ['true', 'Yes'], ['false', 'No']].forEach(([val, label]) => {
      const opt = el('option', { value: val }, label);
      if (val === strVal) opt.selected = true;
      select.appendChild(opt);
    });

    updateTriSelectStyle(select);
    select.onchange = () => { updateTriSelectStyle(select); markDirty(); };
  }

  function updateTriSelectStyle(select) {
    select.classList.remove('val-true', 'val-false', 'val-null');
    if (select.value === 'true') select.classList.add('val-true');
    else if (select.value === 'false') select.classList.add('val-false');
    else select.classList.add('val-null');
  }

  function getTriToggleValue(containerId) {
    const elem = document.getElementById(containerId);
    if (!elem) return null;
    const v = elem.value;
    if (v === 'true') return true;
    if (v === 'false') return false;
    return null;
  }

  function assignTriToggle(obj, key, containerId) {
    const v = getTriToggleValue(containerId);
    if (v !== null) obj[key] = v;
  }

  function assignTriToggleEl(obj, key, elem) {
    const v = elem.value !== undefined ? elem.value : elem.dataset.value;
    if (v === 'true') obj[key] = true;
    else if (v === 'false') obj[key] = false;
  }

  function assignNum(obj, key, inputId) {
    const v = getNum(inputId);
    if (v !== null) obj[key] = v;
  }

  // ─── Dynamic Lists ───

  function renderCategories(categories) {
    const container = document.getElementById('cfg-cw-categories');
    container.textContent = '';
    categories.forEach((cat) => addCategoryItem(container, cat));
    makeReorderable(container, '.dynamic-item', markDirty);
  }

  function addCategoryItem(container, cat) {
    cat = cat || {};
    const handle = dragHandle();

    const slugInput = el('input', {
      type: 'text', className: 'form-input input-sm cat-slug',
      placeholder: 'category-slug', value: cat.slug || '',
      'aria-label': 'Category slug',
      oninput: markDirty,
    });
    const triEl = el('select', { className: 'tri-select cat-drops-only', 'aria-label': 'Drops only' });
    const triLabel = el('span', { className: 'tri-label' }, 'drops only');
    const removeBtn = el('button', {
      type: 'button', className: 'item-remove', title: 'Remove', 'aria-label': 'Remove category',
      onclick: function () { this.closest('.dynamic-item').remove(); markDirty(); },
    }, '\u00d7');

    const fields = el('div', { className: 'item-fields' }, [handle, slugInput, triEl, triLabel]);
    const item = el('div', { className: 'dynamic-item' }, [fields, removeBtn]);
    container.appendChild(item);

    renderTriToggleInline(triEl, cat.drops_only);
  }

  function renderTriToggleInline(container, value) {
    const strVal = value === undefined || value === null ? '' : String(value);
    container.textContent = '';

    [['', 'Default'], ['true', 'Yes'], ['false', 'No']].forEach(([val, label]) => {
      const opt = el('option', { value: val }, label);
      if (val === strVal) opt.selected = true;
      container.appendChild(opt);
    });

    updateTriSelectStyle(container);
    container.onchange = () => { updateTriSelectStyle(container); markDirty(); };
  }

  function renderTeams(teams) {
    const container = document.getElementById('cfg-tw-teams');
    container.textContent = '';
    teams.forEach((t) => addTeamItem(container, t));
    makeReorderable(container, '.dynamic-item', markDirty);
  }

  function addTeamItem(container, team) {
    team = team || {};
    const handle = dragHandle();
    const input = el('input', {
      type: 'text', className: 'form-input input-sm team-name',
      placeholder: 'team-name', value: team.name || '', 'aria-label': 'Team name', oninput: markDirty,
    });
    const removeBtn = el('button', {
      type: 'button', className: 'item-remove', title: 'Remove', 'aria-label': 'Remove team',
      onclick: function () { this.closest('.dynamic-item').remove(); markDirty(); },
    }, '\u00d7');
    const fields = el('div', { className: 'item-fields' }, [handle, input]);
    const item = el('div', { className: 'dynamic-item' }, [fields, removeBtn]);
    container.appendChild(item);
  }

  function renderStreamers(streamers) {
    const container = document.getElementById('cfg-streamers');
    container.textContent = '';
    streamers.forEach((s) => addStreamerItem(container, s));
    makeReorderable(container, '.dynamic-item', () => { updateStreamerCount(); markDirty(); });
  }

  const STREAMER_BEHAVIOR_FIELDS = [
    ['make_predictions', 'Make Predictions', 's-predictions'],
    ['follow_raid', 'Follow Raid', 's-follow-raid'],
    ['claim_drops', 'Claim Drops', 's-claim-drops'],
    ['claim_moments', 'Claim Moments', 's-claim-moments'],
    ['watch_streak', 'Watch Streak', 's-watch-streak'],
    ['community_goals', 'Community Goals', 's-community-goals'],
  ];

  function addStreamerItem(container, streamer) {
    streamer = streamer || {};
    const settings = streamer.settings || {};
    const bet = settings.bet || {};
    const filter = bet.filter_condition || {};

    const handle = dragHandle();
    const expandBtn = el('button', {
      type: 'button', className: 'item-expand', title: 'Toggle per-streamer overrides',
      'aria-label': 'Toggle per-streamer overrides',
    }, '\u25b6');
    const usernameInput = el('input', {
      type: 'text', className: 'form-input input-sm streamer-username',
      placeholder: 'username', value: streamer.username || '', 'aria-label': 'Streamer username', oninput: markDirty,
    });
    const removeBtn = el('button', {
      type: 'button', className: 'item-remove', title: 'Remove', 'aria-label': 'Remove streamer',
      onclick: function () { this.closest('.dynamic-item').remove(); updateStreamerCount(); markDirty(); },
    }, '\u00d7');

    const topRow = el('div', { style: 'display:flex;align-items:center;gap:0.5rem;width:100%' }, [handle, expandBtn, usernameInput, removeBtn]);

    const behaviorFields = STREAMER_BEHAVIOR_FIELDS.map(([key, label, cls]) => {
      const select = el('select', { className: 'tri-select ' + cls });
      return { key, label, select };
    });

    const chatSelect = el('select', { className: 'form-input input-sm s-chat' });
    [['', 'Default'], ['ALWAYS', 'ALWAYS'], ['NEVER', 'NEVER'], ['ONLINE', 'ONLINE'], ['OFFLINE', 'OFFLINE']].forEach(([val, text]) => {
      const opt = el('option', { value: val }, text);
      if (settings.chat === val) opt.selected = true;
      chatSelect.appendChild(opt);
    });

    const behaviorGrid = el('div', { className: 'form-grid', style: 'margin-top:0.5rem' }, [
      ...behaviorFields.map(({ label, select }) => labeledField(label, select)),
      labeledField('Chat', chatSelect),
    ]);

    const betStrategySelect = el('select', { className: 'form-input input-sm s-bet-strategy' });
    betStrategySelect.appendChild(el('option', { value: '' }, 'Default'));
    schema.strategies.forEach((s) => {
      const opt = el('option', { value: s }, s);
      if (bet.strategy === s) opt.selected = true;
      betStrategySelect.appendChild(opt);
    });

    const betPercentageInput = el('input', { type: 'number', className: 'form-input input-sm s-bet-percentage', min: '1', max: '100', placeholder: 'default', value: bet.percentage ?? '' });
    const betGapInput = el('input', { type: 'number', className: 'form-input input-sm s-bet-gap', min: '0', max: '100', placeholder: 'default', value: bet.percentage_gap ?? '' });
    const betMaxInput = el('input', { type: 'number', className: 'form-input input-sm s-bet-max', min: '0', placeholder: 'default', value: bet.max_points ?? '' });
    const betMinInput = el('input', { type: 'number', className: 'form-input input-sm s-bet-min', min: '0', placeholder: 'default', value: bet.minimum_points ?? '' });
    const betStealthSelect = el('select', { className: 'tri-select s-bet-stealth' });
    const betDelayInput = el('input', { type: 'number', className: 'form-input input-sm s-bet-delay', min: '0', step: '0.5', placeholder: 'default', value: bet.delay ?? '' });

    const betDelayModeSelect = el('select', { className: 'form-input input-sm s-bet-delay-mode' });
    [['', 'Default'], ['FROM_START', 'FROM_START'], ['FROM_END', 'FROM_END'], ['PERCENTAGE', 'PERCENTAGE']].forEach(([val, text]) => {
      const opt = el('option', { value: val }, text);
      if (bet.delay_mode === val) opt.selected = true;
      betDelayModeSelect.appendChild(opt);
    });

    const betFilterBySelect = el('select', { className: 'form-input input-sm s-bet-filter-by' });
    betFilterBySelect.appendChild(el('option', { value: '' }, 'None'));
    schema.filter_by.forEach((v) => {
      const opt = el('option', { value: v }, v);
      if (filter.by === v) opt.selected = true;
      betFilterBySelect.appendChild(opt);
    });

    const betFilterWhereSelect = el('select', { className: 'form-input input-sm s-bet-filter-where' });
    betFilterWhereSelect.appendChild(el('option', { value: '' }, 'None'));
    schema.filter_where.forEach((v) => {
      const opt = el('option', { value: v }, v);
      if (filter.where === v) opt.selected = true;
      betFilterWhereSelect.appendChild(opt);
    });

    const betFilterValueInput = el('input', { type: 'number', className: 'form-input input-sm s-bet-filter-value', placeholder: 'none', value: filter.value ?? '' });

    const betGrid = el('div', { className: 'form-grid' }, [
      labeledField('Strategy', betStrategySelect),
      labeledField('Percentage', betPercentageInput),
      labeledField('Percentage Gap', betGapInput),
      labeledField('Max Points', betMaxInput),
      labeledField('Minimum Points', betMinInput),
      labeledField('Stealth Mode', betStealthSelect),
      labeledField('Delay (s)', betDelayInput),
      labeledField('Delay Mode', betDelayModeSelect),
    ]);

    const betFilterGrid = el('div', { className: 'form-grid' }, [
      labeledField('Filter By', betFilterBySelect),
      labeledField('Filter Where', betFilterWhereSelect),
      labeledField('Filter Value', betFilterValueInput),
    ]);

    const betSubsection = el('div', { className: 'subsection', style: 'margin-top:0.75rem' }, [
      el('h3', { className: 'subsection-title-sm' }, 'Bet Override'),
      betGrid,
      el('h3', { className: 'subsection-title-sm' }, 'Filter Condition'),
      betFilterGrid,
    ]);

    const details = el('div', { className: 'item-details' }, [behaviorGrid, betSubsection]);

    expandBtn.addEventListener('click', () => {
      expandBtn.classList.toggle('open');
      details.classList.toggle('open');
    });

    const item = el('div', { className: 'dynamic-item', style: 'flex-direction:column' }, [topRow, details]);
    container.appendChild(item);

    behaviorFields.forEach(({ key, select }) => renderTriToggleInline(select, settings[key]));
    renderTriToggleInline(betStealthSelect, bet.stealth_mode);

    if (Object.keys(settings).length > 0) {
      expandBtn.classList.add('open');
      details.classList.add('open');
    }
  }

  function updateStreamerCount() {
    const count = document.querySelectorAll('#cfg-streamers .dynamic-item').length;
    document.getElementById('streamers-count').textContent = count;
  }

  // ─── Notification Providers ───

  function renderNotificationProviders(notif) {
    const container = document.getElementById('notification-providers');
    container.textContent = '';

    NOTIFICATION_PROVIDERS.forEach((p) => {
      const pConfig = notif[p] || {};

      const enabledId = 'prov-' + p + '-enabled';
      const enabledInput = el('input', {
        type: 'checkbox', className: 'toggle-input prov-enabled', id: enabledId,
        'aria-label': 'Enable ' + p.charAt(0).toUpperCase() + p.slice(1) + ' notifications',
      });
      if (pConfig.enabled) enabledInput.checked = true;
      const enabledLabel = el('label', { for: enabledId, className: 'toggle-slider' });

      const title = el('h3', { className: 'provider-title' }, p.charAt(0).toUpperCase() + p.slice(1));
      const header = el('div', { className: 'provider-header' }, [
        title,
        el('div', { className: 'toggle-wrap' }, [enabledInput, enabledLabel]),
      ]);

      const eventsContainer = el('div', { className: 'prov-events' });
      renderOrderedMultiSelect(eventsContainer, schema.notification_events, pConfig.events || []);

      const eventsField = el('div', { className: 'form-field' }, [
        el('label', {}, 'Events'),
        el('span', { className: 'field-hint' }, 'Drag to reorder; click a value on the right to add.'),
        eventsContainer,
      ]);

      const section = el('div', { className: 'provider-section', dataset: { provider: p } }, [header, eventsField]);

      if (p === 'telegram') {
        const disNotifId = 'prov-' + p + '-disable-notif';
        const disInput = el('input', {
          type: 'checkbox', className: 'toggle-input prov-disable-notification', id: disNotifId,
          'aria-label': 'Disable notification sound',
        });
        if (pConfig.disable_notification) disInput.checked = true;
        const disLabel = el('label', { for: disNotifId, className: 'toggle-slider' });
        section.appendChild(el('div', { className: 'form-field field-spaced' }, [
          el('label', { for: disNotifId }, 'Disable Notification Sound'),
          el('div', { className: 'toggle-wrap' }, [disInput, disLabel]),
        ]));
      }

      if (p === 'webhook') {
        const methodSelect = el('select', { className: 'form-input input-sm prov-method', id: 'prov-' + p + '-method' });
        ['POST', 'GET'].forEach((m) => {
          const opt = el('option', { value: m }, m);
          if (pConfig.method === m || (!pConfig.method && m === 'POST')) opt.selected = true;
          methodSelect.appendChild(opt);
        });
        section.appendChild(el('div', { className: 'form-field field-spaced' }, [
          el('label', { for: methodSelect.id }, 'Method'),
          methodSelect,
        ]));
      }

      container.appendChild(section);
    });
  }

  // ─── Validation ───

  // Matches Go's time.ParseDuration: sequences of <number><unit>, where unit is
  // one of ns/us/µs/ms/s/m/h. Numbers can be integer or decimal.
  const DURATION_UNIT = '(?:ns|us|µs|ms|s|m|h)';
  const DURATION_RE = new RegExp('^(?:\\d+(?:\\.\\d+)?' + DURATION_UNIT + ')+$');

  function isValidDuration(s) {
    if (typeof s !== 'string') return false;
    return DURATION_RE.test(s.trim());
  }

  function validateDurationInput(inputEl) {
    const v = (inputEl.value || '').trim();
    if (!v) { inputEl.classList.remove('invalid'); return true; }
    const ok = isValidDuration(v);
    inputEl.classList.toggle('invalid', !ok);
    return ok;
  }

  function setupDurationValidation() {
    const ids = ['cfg-cw-interval', 'cfg-tw-interval', 'cfg-batch-interval'];
    ids.forEach((id) => {
      const input = document.getElementById(id);
      if (!input) return;
      input.addEventListener('input', () => validateDurationInput(input));
      input.addEventListener('blur', () => validateDurationInput(input));
    });
  }

  function validateForm(config) {
    const errors = [];
    const maxWatch = config.max_watch_streams;
    if (maxWatch !== undefined && maxWatch < 0) errors.push('Max watch streams must be non-negative (0 = unlimited)');

    const hasStreamers = config.streamers && config.streamers.length > 0;
    const hasFollowers = config.followers && config.followers.enabled;
    const hasCW = config.category_watcher && config.category_watcher.enabled;
    const hasTW = config.team_watcher && config.team_watcher.enabled;
    if (!hasStreamers && !hasFollowers && !hasCW && !hasTW) {
      errors.push('At least one watch source required (streamers, followers, category watcher, or team watcher)');
    }

    if (config.streamers) {
      config.streamers.forEach((s, i) => {
        if (!s.username) errors.push('Streamer #' + (i + 1) + ' has empty username');
      });
    }

    if (config.category_watcher?.enabled && (!config.category_watcher.categories || config.category_watcher.categories.length === 0)) {
      errors.push('Category watcher is enabled but no categories added');
    }

    if (config.team_watcher?.enabled && (!config.team_watcher.teams || config.team_watcher.teams.length === 0)) {
      errors.push('Team watcher is enabled but no teams added');
    }

    validateDurationField(config.category_watcher?.poll_interval, 'Category watcher poll_interval', errors);
    validateDurationField(config.team_watcher?.poll_interval, 'Team watcher poll_interval', errors);
    validateDurationField(config.badge_watcher?.poll_interval, 'Badge watcher poll_interval', errors);
    validateDurationField(config.notifications?.batch?.interval, 'Global batch interval', errors);

    return errors;
  }

  function validateDurationField(value, label, errors) {
    if (value === undefined || value === null || value === '') return;
    if (!isValidDuration(value)) errors.push(label + ' "' + value + '" is not a valid duration (e.g. 120s, 15m, 1h30m)');
  }

  // ─── Utilities ───

  function setVal(id, val) { const elem = document.getElementById(id); if (elem) elem.value = val; }
  function getVal(id) { const elem = document.getElementById(id); return elem ? elem.value.trim() : ''; }
  function setChecked(id, val) { const elem = document.getElementById(id); if (elem) elem.checked = val; }
  function getChecked(id) { const elem = document.getElementById(id); return elem ? elem.checked : false; }
  function getNum(id) { const v = getVal(id); return v ? parseInt(v, 10) : null; }
  function getNumFloat(id) { const v = getVal(id); return v ? parseFloat(v) : null; }
  function markDirty() { isDirty = true; }

  function showConfigWarnings(warnings) {
    if (!Array.isArray(warnings) || warnings.length === 0) return;
    const list = el('ul');
    warnings.forEach((warning) => {
      const message = typeof warning === 'string'
        ? warning
        : (warning.field ? warning.field + ': ' : '') + warning.message +
          (warning.suggestion ? ' ' + warning.suggestion : '');
      list.appendChild(el('li', {}, message));
    });
    showModal('Configuration Warnings', list, [
      { label: 'OK', class: 'btn-primary' },
    ]);
  }

  // ─── Actions ───

  async function handleSave() {
    if (!currentAccount) return;
    const config = collectConfig();
    const errors = validateForm(config);
    if (errors.length > 0) {
      const list = el('ul');
      errors.forEach((e) => list.appendChild(el('li', {}, e)));
      showModal('Validation Errors', list, [
        { label: 'OK', class: 'btn-primary' },
      ]);
      return;
    }
    try {
      const result = await saveConfig(currentAccount, config);
      isDirty = false;
      showToast('Config saved!', 'success');
      showConfigWarnings(result.warnings);
      accounts = await fetchAccounts();
      renderSidebar();
    } catch (err) {
      showToast('Save failed: ' + err.message, 'error');
    }
  }

  function handleDelete() {
    if (!currentAccount) return;
    const body = el('div', {}, [
      el('p', {}, 'Are you sure you want to delete "' + currentAccount + '"?'),
      el('p', {}, 'This will permanently remove the config file. This cannot be undone.'),
    ]);
    showModal('Delete Account', body, [
      { label: 'Cancel', class: 'btn-ghost' },
      {
        label: 'Delete', class: 'btn-danger', action: async () => {
          try {
            await deleteConfig(currentAccount);
            showToast('Account deleted', 'info');
            currentAccount = null;
            isDirty = false;
            accounts = await fetchAccounts();
            renderSidebar();
            document.getElementById('editor-placeholder').classList.remove('hidden');
            document.getElementById('editor-content').classList.add('hidden');
          } catch (err) {
            showToast('Delete failed: ' + err.message, 'error');
          }
        },
      },
    ]);
  }

  function handleNewAccount() {
    const input = el('input', {
      type: 'text', id: 'new-account-name', className: 'form-input',
      placeholder: 'my_twitch_username',
    });
    const body = el('div', {}, [
      el('p', {}, 'Enter the Twitch username for the new account:'),
      input,
    ]);
    showModal('Create New Account', body, [
      { label: 'Cancel', class: 'btn-ghost' },
      {
        label: 'Create', class: 'btn-primary', action: async () => {
          const name = document.getElementById('new-account-name')?.value?.trim();
          if (!name) { showToast('Name is required', 'error'); return; }
          if (!/^[a-zA-Z0-9_-]+$/.test(name)) { showToast('Invalid name. Use only letters, numbers, _ and -', 'error'); return; }
          try {
            const defaultConfig = {
              streamers: [{ username: 'placeholder' }],
              features: { enable_analytics: true },
            };
            const result = await createConfig(name, defaultConfig);
            showToast('Account created!', 'success');
            showConfigWarnings(result.warnings);
            accounts = await fetchAccounts();
            renderSidebar();
            await selectAccount(name);
          } catch (err) {
            showToast('Create failed: ' + err.message, 'error');
          }
        },
      },
    ]);
    setTimeout(() => document.getElementById('new-account-name')?.focus(), 100);
  }

  // ─── Populate Select Dropdowns ───

  function populateSelects() {
    const strategySelect = document.getElementById('cfg-bet-strategy');
    strategySelect.textContent = '';
    strategySelect.appendChild(el('option', { value: '' }, 'None'));
    schema.strategies.forEach((s) => strategySelect.appendChild(el('option', { value: s }, s)));

    const filterBySelect = document.getElementById('cfg-bet-filter-by');
    filterBySelect.textContent = '';
    filterBySelect.appendChild(el('option', { value: '' }, 'None'));
    schema.filter_by.forEach((s) => filterBySelect.appendChild(el('option', { value: s }, s)));

    const filterWhereSelect = document.getElementById('cfg-bet-filter-where');
    filterWhereSelect.textContent = '';
    filterWhereSelect.appendChild(el('option', { value: '' }, 'None'));
    schema.filter_where.forEach((s) => filterWhereSelect.appendChild(el('option', { value: s }, s)));
  }

  // ─── Event Listeners ───

  function setupEventListeners() {
    document.getElementById('save-btn').onclick = handleSave;
    document.getElementById('backup-history-btn').onclick = handleBackupHistory;
    document.getElementById('delete-btn').onclick = handleDelete;
    document.getElementById('new-account-btn').onclick = handleNewAccount;

    document.getElementById('modal-overlay').onclick = (e) => {
      if (e.target === e.currentTarget) hideModal();
    };
    document.getElementById('modal-overlay').onkeydown = (e) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        hideModal();
      }
    };

    document.querySelectorAll('.accordion-header').forEach((header) => {
      const accordion = header.parentElement;
      header.setAttribute('aria-expanded', String(accordion.classList.contains('open')));
      header.onclick = () => {
        header.setAttribute('aria-expanded', String(accordion.classList.toggle('open')));
      };
    });

    document.getElementById('add-category-btn').onclick = () => {
      addCategoryItem(document.getElementById('cfg-cw-categories'), {});
      markDirty();
    };

    document.getElementById('add-team-btn').onclick = () => {
      addTeamItem(document.getElementById('cfg-tw-teams'), {});
      markDirty();
    };

    document.getElementById('add-streamer-btn').onclick = () => {
      addStreamerItem(document.getElementById('cfg-streamers'), {});
      updateStreamerCount();
      markDirty();
    };

    document.querySelectorAll('[data-add-tag]').forEach((btn) => {
      const targetId = btn.dataset.addTag;
      const inputId = targetId + '-input';
      const input = document.getElementById(inputId);
      const target = document.getElementById(targetId);
      if (!input || !target) {
        console.warn('tag-add wiring: missing input#' + inputId + ' or target#' + targetId);
        return;
      }
      btn.onclick = () => {
        const val = input.value.trim();
        if (!val) return;
        addTag(target, val);
        input.value = '';
      };
      input.onkeydown = (e) => {
        if (e.key === 'Enter') { e.preventDefault(); btn.click(); }
      };
    });

    document.getElementById('config-form').oninput = markDirty;
    document.getElementById('config-form').onchange = markDirty;

    window.onbeforeunload = (e) => {
      if (isDirty) { e.preventDefault(); return ''; }
    };

    setupDurationValidation();
  }

  // ─── Init ───

  async function init() {
    try {
      schema = await fetchSchema();
      accounts = await fetchAccounts();
      populateSelects();
      renderSidebar();
      setupEventListeners();
    } catch (err) {
      showToast('Failed to initialize: ' + err.message, 'error');
    }
  }

  init();
})();
