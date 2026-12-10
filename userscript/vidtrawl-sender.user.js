// ==UserScript==
// @name         VidTrawl Sender
// @namespace    https://github.com/BowieHe/VidTrawl
// @version      0.2.0
// @description  检测页面里的 m3u8 / mpd，在视频框右上角发送到本机 VidTrawl 下载
// @author       BowieHe
// @match        *://*/*
// @grant        GM_xmlhttpRequest
// @grant        GM.xmlHttpRequest
// @grant        unsafeWindow
// @connect      127.0.0.1
// @connect      localhost
// @run-at       document-start
// ==/UserScript==

(function () {
  'use strict';

  const W = (typeof unsafeWindow !== 'undefined' && unsafeWindow) ? unsafeWindow : window;
  const GMXHR =
    (typeof GM_xmlhttpRequest === 'function') ? GM_xmlhttpRequest :
    (typeof GM !== 'undefined' && GM && typeof GM.xmlHttpRequest === 'function') ? GM.xmlHttpRequest :
    null;
  if (!GMXHR) return;

  const APP_NAME = 'VidTrawl';
  const API = 'http://127.0.0.1:17890';
  const DEEP_LINK = 'vidtrawl://open';
  const IS_TOP = (() => { try { return window.top === window.self; } catch (e) { return false; } })();

  const urls = new Map();
  let appOnline = false;
  let hostEl = null;
  let root = null;
  let fabEl = null;
  let panelEl = null;
  let listEl = null;
  let statusEl = null;
  let countEl = null;
  let open = false;
  let lastVideo = null;
  let lastPos = '';
  let scanTimer = 0;

  const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

  // ------------------------------------------------------------
  // 本地 App 通信
  // ------------------------------------------------------------
  function gmRequest(opts) {
    return new Promise((resolve, reject) => {
      let settled = false;
      const done = (fn, v) => { if (!settled) { settled = true; fn(v); } };
      try {
        GMXHR({
          method: opts.method || 'GET',
          url: opts.url,
          headers: opts.headers || {},
          data: opts.data,
          timeout: opts.timeout || 4000,
          responseType: 'text',
          onload: (r) => {
            let json = null;
            try { json = JSON.parse(r.responseText || '{}'); } catch (e) {}
            done(resolve, { status: r.status, json, text: r.responseText || '' });
          },
          onerror: () => done(reject, new Error('network')),
          ontimeout: () => done(reject, new Error('timeout')),
          onabort: () => done(reject, new Error('abort')),
        });
      } catch (e) {
        done(reject, e);
      }
    });
  }

  async function checkApp() {
    try {
      const r = await gmRequest({ url: API + '/health', timeout: 2000 });
      appOnline = r.status === 200 && !!(r.json && r.json.ok);
    } catch (e) {
      appOnline = false;
    }
    renderStatus();
    return appOnline;
  }

  function launchApp() {
    try {
      const f = document.createElement('iframe');
      f.style.display = 'none';
      f.src = DEEP_LINK;
      (document.documentElement || document.body).appendChild(f);
      setTimeout(() => { try { f.remove(); } catch (e) {} }, 2500);
    } catch (e) {}
  }

  function pageTitle() {
    try {
      if (IS_TOP) return document.title || '';
      return (window.top.document && window.top.document.title) || document.title || '';
    } catch (e) {
      return document.title || '';
    }
  }

  function pageReferer() {
    try {
      return window.top.location.href;
    } catch (e) {
      return document.referrer || location.href;
    }
  }

  function pageOrigin() {
    try { return new URL(pageReferer()).origin; } catch (e) { return location.origin; }
  }

  async function sendToApp(url, button) {
    const payload = {
      url,
      referer: pageReferer(),
      origin: pageOrigin(),
      ua: navigator.userAgent,
      cookie: document.cookie,
      title: pageTitle(),
    };
    if (button) button.disabled = true;

    for (let i = 0; i < 6; i++) {
      if (!(await checkApp())) {
        if (i === 0) launchApp();
        await sleep(700);
        continue;
      }
      try {
        const r = await gmRequest({
          method: 'POST',
          url: API + '/download',
          headers: { 'Content-Type': 'application/json' },
          data: JSON.stringify(payload),
          timeout: 5000,
        });
        if (r.status === 200 && r.json && r.json.ok) {
          toast('已发送到 ' + APP_NAME);
          if (button) button.disabled = false;
          return;
        }
        if (r.status === 409) {
          toast(APP_NAME + ' 已经在处理这个链接');
          if (button) button.disabled = false;
          return;
        }
      } catch (e) {}
      await sleep(600);
    }
    if (button) button.disabled = false;
    toast('无法连接 ' + APP_NAME + '，请确认 App 已安装并运行');
  }

  // ------------------------------------------------------------
  // 检测
  // ------------------------------------------------------------
  function isMedia(raw) {
    const s = String(raw || '').toLowerCase();
    try {
      const u = new URL(raw, location.href);
      const p = u.pathname.toLowerCase();
      if (p.endsWith('.m3u8') || p.endsWith('.mpd')) return true;
      if (/(^|[?&])(format|type)=(m3u8|mpd)(&|$)/.test(u.search.toLowerCase())) return true;
      return false;
    } catch (e) {
      return /\.(m3u8|mpd)(\?|#|$)/i.test(s);
    }
  }

  function record(raw) {
    try {
      if (!raw || typeof raw !== 'string') return;
      if (!isMedia(raw)) return;
      const abs = new URL(raw, location.href).href;
      if (!IS_TOP) {
        try { window.top.postMessage({ __vidtrawl: abs }, '*'); } catch (e) {}
      }
      if (urls.has(abs)) return;
      urls.set(abs, abs);
      updateBadge();
      if (open) renderList();
      updateVisibility();
    } catch (e) {}
  }

  // Mutation-heavy pages fire many times per second; coalesce scans.
  function scheduleScan() {
    if (scanTimer) return;
    scanTimer = setTimeout(() => {
      scanTimer = 0;
      scan();
    }, 350);
  }

  function scan() {
    try {
      for (const e of performance.getEntriesByType('resource')) record(e.name);
    } catch (e) {}
    try {
      document.querySelectorAll('video, source').forEach((el) => {
        const s = el.currentSrc || el.src || el.getAttribute('src');
        if (s) record(s);
      });
    } catch (e) {}
  }

  function hookNetwork() {
    try {
      const of = W.fetch;
      if (typeof of === 'function' && !of.__vidtrawl) {
        const nf = function (input) {
          try {
            const u = typeof input === 'string' ? input : (input && input.url) || '';
            record(u);
          } catch (e) {}
          return of.apply(this, arguments);
        };
        nf.__vidtrawl = true;
        W.fetch = nf;
      }
    } catch (e) {}

    try {
      const X = W.XMLHttpRequest;
      if (X && X.prototype && !X.prototype.open.__vidtrawl) {
        const oo = X.prototype.open;
        const no = function (method, url) {
          try { record(url); } catch (e) {}
          return oo.apply(this, arguments);
        };
        no.__vidtrawl = true;
        X.prototype.open = no;
      }
    } catch (e) {}
  }

  // ------------------------------------------------------------
  // 媒体框定位
  // ------------------------------------------------------------
  function findVideo() {
    let best = null;
    let score = 0;
    try {
      document.querySelectorAll('video').forEach((v) => {
        const r = v.getBoundingClientRect();
        if (r.width < 80 || r.height < 50) return;
        if (r.bottom < 0 || r.top > innerHeight || r.right < 0 || r.left > innerWidth) return;
        const s = r.width * r.height * (v.paused ? 0.8 : 1.2);
        if (s > score) { score = s; best = v; }
      });
    } catch (e) {}
    return best;
  }

  function displayUrl(raw) {
    try {
      const u = new URL(raw);
      const parts = u.pathname.split('/').filter(Boolean);
      const tail = parts.slice(-2).join('/');
      return u.host + (tail ? '/' + tail : '');
    } catch (e) {
      return raw;
    }
  }

  function positionOverlay() {
    if (!root || !fabEl || !panelEl) return;
    const v = findVideo();
    lastVideo = v;
    const visible = !!(v && urls.size && !document.fullscreenElement);
    hostEl.style.display = visible ? 'block' : 'none';
    if (!visible) return;

    const r = v.getBoundingClientRect();
    const fab = 30;
    const fabLeft = Math.max(8, Math.min(r.right - fab - 8, innerWidth - fab - 8));
    const fabTop = Math.max(8, Math.min(r.top + 8, innerHeight - fab - 8));
    const panelW = Math.min(360, innerWidth - 16);
    const panelLeft = Math.max(8, Math.min(r.right - panelW - 8, innerWidth - panelW - 8));
    const panelTop = Math.min(fabTop + fab + 6, innerHeight - 120);

    const pos = [fabLeft, fabTop, panelLeft, panelTop, innerWidth, innerHeight].join(',');
    if (pos === lastPos) return;
    lastPos = pos;

    fabEl.style.left = fabLeft + 'px';
    fabEl.style.top = fabTop + 'px';
    panelEl.style.left = panelLeft + 'px';
    panelEl.style.top = panelTop + 'px';
    panelEl.style.width = panelW + 'px';
    panelEl.style.maxHeight = Math.min(340, Math.max(120, innerHeight - panelTop - 10)) + 'px';
  }

  function updateVisibility() {
    if (!root) return;
    positionOverlay();
    if (!findVideo() || !urls.size || document.fullscreenElement) {
      if (open) {
        open = false;
        panelEl.hidden = true;
      }
    }
  }

  function updateBadge() {
    if (countEl) countEl.textContent = String(urls.size);
  }

  // ------------------------------------------------------------
  // UI
  // ------------------------------------------------------------
  const CSS = `
    :host { all: initial; }
    * { box-sizing: border-box; font-family: -apple-system, "PingFang SC", "Helvetica Neue", sans-serif; }
    .fab {
      position: fixed; z-index: 2147483647; width: 30px; height: 30px; border-radius: 999px;
      display: flex; align-items: center; justify-content: center; gap: 2px;
      background: rgba(17,18,22,.92); color: #fff; cursor: pointer;
      border: 1px solid rgba(255,255,255,.18); box-shadow: 0 6px 20px rgba(0,0,0,.35);
      font-size: 10px; font-weight: 700; user-select: none;
      opacity: .78; transition: opacity .15s, transform .15s;
    }
    .fab:hover { opacity: 1; transform: scale(1.04); }
    .fab .cnt {
      position: absolute; top: -5px; right: -5px; min-width: 15px; height: 15px; padding: 0 4px;
      border-radius: 999px; background: #2563eb; color: #fff; font-size: 9px; line-height: 15px; text-align: center;
    }
    .panel {
      position: fixed; z-index: 2147483646; max-height: min(50vh, 340px);
      display: flex; flex-direction: column; overflow: hidden;
      background: rgba(20,21,26,.97); color: #e7e7ea;
      border-radius: 11px; border: 1px solid rgba(255,255,255,.13);
      box-shadow: 0 14px 48px rgba(0,0,0,.55); font-size: 12px;
      backdrop-filter: blur(14px);
    }
    .panel[hidden] { display: none; }
    .hd { display: flex; align-items: center; gap: 7px; padding: 8px 10px; border-bottom: 1px solid rgba(255,255,255,.09); }
    .hd b { font-size: 12px; }
    .hd .st { margin-left: auto; font-size: 10px; color: #8b8b95; }
    .hd .x { cursor: pointer; opacity: .55; font-size: 15px; line-height: 1; padding: 1px 3px; }
    .hd .x:hover { opacity: 1; }
    .list { overflow-y: auto; padding: 5px 6px; }
    .item { display: flex; align-items: center; gap: 6px; padding: 6px; border-radius: 8px; margin-bottom: 3px; background: rgba(255,255,255,.045); }
    .item:hover { background: rgba(255,255,255,.08); }
    .item .u {
      flex: 1; min-width: 0; color: #a9c7ff; font-size: 11px; line-height: 1.35;
      white-space: nowrap; overflow: hidden; text-overflow: ellipsis; cursor: copy;
    }
    .send {
      flex: 0 0 auto; width: 26px; height: 26px; border-radius: 7px; border: 0;
      background: #2563eb; color: #fff; cursor: pointer;
      display: flex; align-items: center; justify-content: center;
    }
    .send:hover { background: #1d4ed8; }
    .send:disabled { opacity: .45; cursor: default; }
    .send svg { width: 14px; height: 14px; }
    .empty { color: #77777f; text-align: center; padding: 14px 10px; font-size: 11px; }
    .toast {
      position: fixed; z-index: 2147483647; padding: 7px 11px; border-radius: 8px;
      background: rgba(24,25,30,.97); color: #eee; border: 1px solid rgba(255,255,255,.15);
      box-shadow: 0 8px 24px rgba(0,0,0,.4); font-size: 11px;
      opacity: 0; transform: translateY(4px); transition: all .16s; pointer-events: none;
    }
    .toast.show { opacity: 1; transform: translateY(0); }
  `;

  const PLANE = '<svg viewBox="0 0 24 24" fill="currentColor"><path d="M2.7 11.2 21.3 3.1c.5-.2 1 .4.8.9l-7.4 18a.5.5 0 0 1-.9.1l-3.1-6.2-6.6-3.3a.5.5 0 0 1-.1-.9Z"/></svg>';

  function mount() {
    if (root) return;
    hostEl = document.createElement('div');
    hostEl.id = 'vidtrawl-host';
    hostEl.style.cssText = 'position:fixed;inset:0;pointer-events:none;z-index:2147483647;display:none;';
    (document.documentElement || document.body).appendChild(hostEl);
    root = hostEl.attachShadow({ mode: 'open' });

    const style = document.createElement('style');
    style.textContent = CSS;
    root.appendChild(style);

    const wrap = document.createElement('div');
    wrap.innerHTML = `
      <div class="fab" id="vt-fab">VT<span class="cnt" id="vt-cnt">0</span></div>
      <div class="panel" id="vt-panel" hidden>
        <div class="hd"><b>VidTrawl</b><span class="st" id="vt-status">检测中…</span><span class="x" id="vt-close">×</span></div>
        <div class="list" id="vt-list"></div>
      </div>
      <div class="toast" id="vt-toast"></div>
    `;
    root.appendChild(wrap);

    fabEl = root.querySelector('#vt-fab');
    panelEl = root.querySelector('#vt-panel');
    listEl = root.querySelector('#vt-list');
    statusEl = root.querySelector('#vt-status');
    countEl = root.querySelector('#vt-cnt');

    fabEl.style.pointerEvents = 'auto';
    panelEl.style.pointerEvents = 'auto';

    fabEl.addEventListener('click', () => {
      open = !open;
      panelEl.hidden = !open;
      if (open) {
        scan();
        renderList();
        checkApp();
        positionOverlay();
      }
    });
    root.querySelector('#vt-close').addEventListener('click', () => {
      open = false;
      panelEl.hidden = true;
    });

    updateBadge();
    renderStatus();
    renderList();
    updateVisibility();
    requestAnimationFrame(function tick() {
      positionOverlay();
      requestAnimationFrame(tick);
    });
  }

  function renderStatus() {
    if (!statusEl) return;
    statusEl.textContent = appOnline ? '已连接' : '未启动';
    statusEl.style.color = appOnline ? '#4ade80' : '#f87171';
  }

  function renderList() {
    if (!listEl) return;
    listEl.innerHTML = '';
    const items = Array.from(urls.values()).reverse();
    if (!items.length) {
      listEl.innerHTML = '<div class="empty">还没有检测到 m3u8 / mpd</div>';
      return;
    }
    for (const url of items) {
      const item = document.createElement('div');
      item.className = 'item';

      const u = document.createElement('div');
      u.className = 'u';
      u.textContent = displayUrl(url);
      u.title = url + '\n点击复制';
      u.addEventListener('click', () => {
        copyText(url);
        toast('已复制');
      });
      item.appendChild(u);

      const send = document.createElement('button');
      send.className = 'send';
      send.title = '发送到 VidTrawl';
      send.setAttribute('aria-label', '发送到 VidTrawl');
      send.innerHTML = PLANE;
      send.addEventListener('click', () => sendToApp(url, send));
      item.appendChild(send);

      listEl.appendChild(item);
    }
  }

  function copyText(text) {
    try {
      if (navigator.clipboard && navigator.clipboard.writeText) {
        navigator.clipboard.writeText(text).catch(() => {});
        return;
      }
    } catch (e) {}
    try {
      const ta = document.createElement('textarea');
      ta.value = text;
      ta.style.position = 'fixed';
      ta.style.opacity = '0';
      document.body.appendChild(ta);
      ta.select();
      document.execCommand('copy');
      ta.remove();
    } catch (e) {}
  }

  let toastTimer = null;
  function toast(text) {
    if (!root) return;
    const el = root.querySelector('#vt-toast');
    if (!el) return;
    el.textContent = text;
    const r = lastVideo ? lastVideo.getBoundingClientRect() : null;
    el.style.left = Math.max(8, (r ? r.right : innerWidth) - 236) + 'px';
    el.style.top = Math.max(8, (r ? r.top : 0) + 44) + 'px';
    el.classList.add('show');
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => el.classList.remove('show'), 2400);
  }

  // ------------------------------------------------------------
  // 启动
  // ------------------------------------------------------------
  function boot() {
    hookNetwork();
    mount();
    window.addEventListener('message', (e) => {
      const d = e.data;
      if (d && typeof d === 'object' && typeof d.__vidtrawl === 'string') record(d.__vidtrawl);
    });
    document.addEventListener('fullscreenchange', updateVisibility);
    window.addEventListener('resize', updateVisibility);
    window.addEventListener('scroll', updateVisibility, true);
    setTimeout(scan, 600);
    setInterval(scan, 3000);
    setInterval(() => {
      if (open) checkApp();
    }, 5000);
    setInterval(updateVisibility, 1200);
    try {
      new MutationObserver(scheduleScan).observe(document.documentElement, { childList: true, subtree: true });
    } catch (e) {}
    checkApp();
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', boot, { once: true });
  } else {
    boot();
  }
  hookNetwork();
})();
