// claude-ctx-badge — the badge Claude runs at start-up. Built into the binary;
// to change its code, run `ctx-badge edit` (copies this to ~/.claude-ctx-badge/badge.js), save, then quit and reopen Claude.
//
// Color = the lower of two levels, so a big session only turns red once it has sat idle. Where each level
// starts comes with the data, from Color Rules in the app's menu. By default:
//   size: blue < 50k, green < 100k, orange < 300k, red ≥ 300k
//   idle: blue < 15m, green < 30m, orange < 45m, red ≥ 45m (the 1h cache is about to lapse)
// Once the open session has been idle 30 min, a card also peeks out from behind its prompt box.
(() => {
  const URL = 'http://127.0.0.1:47821/badge';
  const ID = 'ctx-badge';
  window.__ctxBadge?.stop?.();

  const style = document.getElementById(`${ID}-css`) ?? document.head.appendChild(
    Object.assign(document.createElement('style'), { id: `${ID}-css` }));
  style.textContent = `
    /* The tag sits at the right end of the row, left of the status icon / ⋯ menu slot. */
    .ctx-badge-row[data-ctx]::after {
      content: attr(data-ctx);
      flex: none;
      display: inline-flex; align-items: center;
      height: 18px; padding: 0 7px 0 15px; border-radius: 999px;
      margin-inline-start: 6px;
      margin-inline-end: 0;
      transition: margin-inline-end 120ms ease-out;
      font: 500 10.5px/18px ui-monospace, SFMono-Regular, Menlo, monospace;
      letter-spacing: -0.2px; white-space: nowrap;
      color: color-mix(in srgb, var(--ctx-c) 30%, var(--cds-text-primary, #f2f2f2));
      background:
        radial-gradient(circle at 8px 50%, var(--ctx-c) 3px, transparent 3.5px),
        color-mix(in srgb, var(--ctx-c) 20%, transparent);
      box-shadow: inset 0 0 0 0.5px color-mix(in srgb, var(--ctx-c) 55%, transparent);
    }
    /* Make room only when the end slot is in use: a status icon, hover (⋯), or the selected row's ⋯. */
    [data-row]:is(:hover, :has(:focus-visible), [data-menu-at-rest], [data-menu-open="true"],
        :has([data-row-decoration] > *)) > .ctx-badge-row[data-ctx]::after {
      margin-inline-end: calc(var(--df-row-ctl-inset, calc((var(--df-row-h, 32px) - var(--df-row-ctl, 24px)) / 2))
        + var(--df-row-ctl, 24px) + 4px - var(--df-row-px, 8px));
    }
    :is(.ctx-badge-row, .ctx-badge-card)[data-ctx-level="0"] { --ctx-c: #3b82f6; }
    :is(.ctx-badge-row, .ctx-badge-card)[data-ctx-level="1"] { --ctx-c: #22c55e; }
    :is(.ctx-badge-row, .ctx-badge-card)[data-ctx-level="2"] { --ctx-c: #f59e0b; }
    :is(.ctx-badge-row, .ctx-badge-card)[data-ctx-level="3"] { --ctx-c: #ef4444; }

    /* The card behind the prompt box: a separate layer, flush with the box's top edge. */
    .ctx-badge-card {
      position: fixed; z-index: 1; pointer-events: none; box-sizing: border-box;
      display: flex; align-items: center; justify-content: center;
      height: 24px; padding: 0 12px; border-radius: 12px 12px 0 0;
      font: 500 11px/1 ui-sans-serif, -apple-system, system-ui, sans-serif;
      white-space: nowrap; overflow: hidden; text-overflow: ellipsis;
      color: color-mix(in srgb, var(--ctx-c) 35%, var(--cds-text-primary, #f2f2f2));
      background: color-mix(in srgb, var(--ctx-c) 16%, var(--cds-bg-primary, #262624));
      box-shadow: inset 0 0.5px 0 0.5px color-mix(in srgb, var(--ctx-c) 45%, transparent);
    }
    .ctx-badge-card[hidden] { display: none; }
  `;

  // Where green, orange and red start: tokens, and minutes idle.
  let rules = { tokens: [50e3, 100e3, 300e3], minutes: [15, 30, 45] };
  const steps = s => Array.isArray(s) && s.length === 3 && s.every((v, i) => v > 0 && (i === 0 || v > s[i - 1]));
  const level = (v, starts) => starts.filter(s => v >= s).length;
  const sizeLevel = t => level(t, rules.tokens);
  const idleLevel = ms => level(ms / 6e4, rules.minutes);
  const size = t => t >= 1e6 ? `${(t / 1e6).toFixed(1)}M` : `${Math.round(t / 1e3)}k`;
  const ago = ms => {
    const m = Math.max(0, Math.floor(ms / 6e4));
    if (m < 60) return `${m}m`;
    const h = Math.floor(m / 60);
    return h < 48 ? `${h}h` : `${Math.floor(h / 24)}d`;
  };

  // ── The card behind the prompt box of the open session.
  const CARD_AFTER = 30 * 6e4, CACHE = 60 * 6e4;
  const cards = new Map(); // prompt box → card element
  const boxSize = new ResizeObserver(() => paintCards(Date.now())); // e.g. a multi-line prompt, a resized sidebar
  const sessionOf = box => {
    const id = box.closest('[data-session-id]')?.getAttribute('data-session-id')
      ?? decodeURIComponent(location.pathname.match(/^\/epitaxy\/([^/]+)/)?.[1] ?? '');
    return data[id] ? id : data['local_' + id] ? 'local_' + id : null;
  };
  // The visible rounded box: the prompt input itself or the nearest rounded ancestor.
  const frameOf = input => {
    for (let el = input, i = 0; el && i < 6; el = el.parentElement, i++) {
      if (parseFloat(getComputedStyle(el).borderTopLeftRadius) >= 10) return el;
    }
    return input;
  };
  const cardText = (d, idle) => {
    const left = CACHE - idle;
    return left > 0
      ? `${size(d.tokens)} context · idle ${ago(idle)} · prompt cache expires in ~${ago(left)}`
      : `${size(d.tokens)} context · idle ${ago(idle)} · cache expired: the next message re-reads it all`;
  };
  const paintCards = now => {
    const seen = new Set();
    for (const input of document.querySelectorAll('.epitaxy-prompt-input')) {
      const box = frameOf(input);
      seen.add(box);
      let card = cards.get(box);
      const id = sessionOf(input), d = id && data[id];
      const idle = d?.last ? now - d.last : 0;
      const r = box.getBoundingClientRect();
      const show = d && d.tokens != null && idle >= CARD_AFTER && r.width > 120 && r.height > 0;
      if (!show) { if (card) card.hidden = true; continue; }
      if (!card) {
        card = document.body.appendChild(Object.assign(document.createElement('div'), { className: `${ID}-card` }));
        cards.set(box, card);
        boxSize.observe(box);
      }
      const inset = Math.max(16, parseFloat(getComputedStyle(box).borderTopLeftRadius) || 0);
      const text = cardText(d, idle), lvl = String(Math.min(sizeLevel(d.tokens), idleLevel(idle)));
      if (card.textContent !== text) card.textContent = text;
      if (card.dataset.ctxLevel !== lvl) card.dataset.ctxLevel = lvl;
      Object.assign(card.style, { left: `${r.left + inset}px`, width: `${r.width - 2 * inset}px`, top: `${r.top - 24}px` });
      card.hidden = false;
    }
    for (const [box, card] of cards) if (!seen.has(box) || !box.isConnected) {
      card.remove(); cards.delete(box); boxSize.unobserve(box);
    }
  };

  let data = {};
  const paint = () => {
    const now = Date.now();
    paintCards(now);
    for (const row of document.querySelectorAll('[data-row-key^="code:local_"]')) {
      const el = row.querySelector('[data-row-main-button]');
      if (!el) continue;
      const d = data[row.dataset.rowKey.slice(5)];
      if (!d || d.tokens == null) { if (el.dataset.ctx) delete el.dataset.ctx; continue; }
      const idle = d.last ? now - d.last : 0;
      const label = `${size(d.tokens)} · ${ago(idle)}`;
      const lvl = String(Math.min(sizeLevel(d.tokens), idleLevel(idle)));
      if (!el.classList.contains('ctx-badge-row')) el.classList.add('ctx-badge-row');
      if (el.dataset.ctx !== label) el.dataset.ctx = label;
      if (el.dataset.ctxLevel !== lvl) el.dataset.ctxLevel = lvl;
    }
  };
  let loadedAt = 0;
  const load = async () => {
    loadedAt = Date.now();
    try {
      let res = await fetch(URL, { cache: 'no-store' });
      if (res.status === 404) res = await fetch(URL.replace(/badge$/, 'sessions'), { cache: 'no-store' }); // an older helper
      const got = await res.json();
      data = got.sessions ?? got;
      if (steps(got.rules?.tokens) && steps(got.rules?.minutes)) rules = got.rules;
      paint();
    } catch (e) { console.warn('[ctx-badge] helper not reachable:', e.message); }
  };
  // Coming back to Claude (e.g. after saving Color Rules): refresh now rather than at the next tick.
  const onBack = () => { if (document.visibilityState === 'visible' && Date.now() - loadedAt > 2000) load(); };
  addEventListener('focus', onBack);
  document.addEventListener('visibilitychange', onBack);

  let queued = false; // batch DOM bursts; our own attribute writes don't retrigger (childList only)
  const obs = new MutationObserver(() => { if (!queued) { queued = true; requestAnimationFrame(() => { queued = false; paint(); }); } });
  obs.observe(document.body, { childList: true, subtree: true });
  const onResize = () => paintCards(Date.now()); // the prompt box moves with the window, not just the DOM
  addEventListener('resize', onResize);
  const timer = setInterval(load, 30_000);
  load();
  window.__ctxBadge = { stop() { clearInterval(timer); obs.disconnect(); style.remove();
    removeEventListener('resize', onResize); removeEventListener('focus', onBack);
    document.removeEventListener('visibilitychange', onBack);
    cards.forEach(c => c.remove()); cards.clear(); boxSize.disconnect();
    document.querySelectorAll('.ctx-badge-row').forEach(r => { r.classList.remove('ctx-badge-row');
      delete r.dataset.ctx; delete r.dataset.ctxLevel; }); } };
  console.log('[ctx-badge] running — window.__ctxBadge.stop() to remove');
})();
