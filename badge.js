// claude-ctx-badge — the badge Claude runs at start-up. Built into the binary;
// to customize, run `ctx-badge edit` (copies this to ~/.claude-ctx-badge/badge.js), save, then quit and reopen Claude.
//
// Color = the lower of two levels, so a big session only turns red once it has sat idle:
//   size: blue < 50k, green < 100k, orange < 300k, red ≥ 300k
//   idle: blue < 15m, green < 30m, orange < 45m, red ≥ 45m (the 1h cache is about to lapse)
(() => {
  const URL = 'http://127.0.0.1:47821/sessions';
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
    .ctx-badge-row[data-ctx-level="0"] { --ctx-c: #3b82f6; }
    .ctx-badge-row[data-ctx-level="1"] { --ctx-c: #22c55e; }
    .ctx-badge-row[data-ctx-level="2"] { --ctx-c: #f59e0b; }
    .ctx-badge-row[data-ctx-level="3"] { --ctx-c: #ef4444; }
  `;

  const sizeLevel = t => t < 50e3 ? 0 : t < 100e3 ? 1 : t < 300e3 ? 2 : 3;
  const idleLevel = ms => ms < 15 * 6e4 ? 0 : ms < 30 * 6e4 ? 1 : ms < 45 * 6e4 ? 2 : 3;
  const size = t => t >= 1e6 ? `${(t / 1e6).toFixed(1)}M` : `${Math.round(t / 1e3)}k`;
  const ago = ms => {
    const m = Math.max(0, Math.floor(ms / 6e4));
    if (m < 60) return `${m}m`;
    const h = Math.floor(m / 60);
    return h < 48 ? `${h}h` : `${Math.floor(h / 24)}d`;
  };

  let data = {};
  const paint = () => {
    const now = Date.now();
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
  const load = async () => {
    try { data = await (await fetch(URL, { cache: 'no-store' })).json(); paint(); }
    catch (e) { console.warn('[ctx-badge] helper not reachable:', e.message); }
  };

  let queued = false; // batch DOM bursts; our own attribute writes don't retrigger (childList only)
  const obs = new MutationObserver(() => { if (!queued) { queued = true; requestAnimationFrame(() => { queued = false; paint(); }); } });
  obs.observe(document.body, { childList: true, subtree: true });
  const timer = setInterval(load, 30_000);
  load();
  window.__ctxBadge = { stop() { clearInterval(timer); obs.disconnect(); style.remove();
    document.querySelectorAll('.ctx-badge-row').forEach(r => { r.classList.remove('ctx-badge-row');
      delete r.dataset.ctx; delete r.dataset.ctxLevel; }); } };
  console.log('[ctx-badge] running — window.__ctxBadge.stop() to remove');
})();
