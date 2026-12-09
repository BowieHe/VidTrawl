// ==UserScript==
// @name         VidTrawl Sender
// @namespace    https://github.com/BowieHe/VidTrawl
// @version      0.1.1
// @description  检测页面里的 m3u8 / mpd，把链接发送到本机 VidTrawl 下载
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
  let root = null;
  let listEl = null;
  let statusEl = null;
  let countEl = null;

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

  async function sendToApp(url) {
    const payload = {
      url,
      referer: location.href,
      origin: location.origin,
      ua: navigator.userAgent,
      cookie: document.cookie,
      title: document.title,
    };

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
          return;
        }
        if (r.status === 409) {
          toast(APP_NAME + ' 已经在处理这个链接');
          return;
        }
      } catch (e) {}
      await sleep(600);
    }
    toast('无法连接 ' + APP_NAME + '，请确认 App 已安装并运行');
  }

  // ------------------------------------------------------------
  // m3u8 检测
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
        return;
      }
      if (urls.has(abs)) return;
      urls.set(abs, abs);
      if (countEl) {
        countEl.textContent = String(urls.size);
        if (root && !root.querySelector('#vt-panel').hidden) renderList();
      }
    } catch (e) {}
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
  // UI
  // ------------------------------------------------------------
  const CSS = `
    :host { all: initial; }
    * { box-sizing: border-box; font-family: -apple-system, "PingFang SC", "Helvetica Neue", sans-serif; }
    .fab {
      position: fixed; right: 18px; bottom: 18px; z-index: 2147483647;
      display: flex; align-items: center; gap: 6px;
      padding: 9px 13px; border-radius: 999px; cursor: pointer;
      background: #17181c; color: #fff; font-size: 12px; font-weight: 600;
      box-shadow: 0 6px 24px rgba(0,0,0,.35); user-select: none;
      border: 1px solid rgba(255,255,255,.15);
    }
    .fab:hover { background: #26272d; }
    .fab .cnt { background: #3b82f6; border-radius: 999px; padding: 1px 6px; font-size: 11px; }
    .panel {
      position: fixed; right: 18px; bottom: 66px; z-index: 2147483646;
      width: 430px; max-width: calc(100vw - 36px); max-height: min(70vh, 620px);
      display: flex; flex-direction: column; overflow: hidden;
      background: #17171b; color: #e7e7ea; border-radius: 14px;
      border: 1px solid rgba(255,255,255,.12);
      box-shadow: 0 18px 60px rgba(0,0,0,.55);
      font-size: 12px;
    }
    .panel[hidden] { display: none; }
    .hd { display: flex; align-items: center; gap: 8px; padding: 10px 14px; border-bottom: 1px solid rgba(255,255,255,.09); }
    .hd b { font-size: 13px; }
    .hd .st { margin-left: auto; font-size: 11px; color: #8b8b95; }
    .hd .x { cursor: pointer; opacity: .6; font-size: 16px; line-height: 1; padding: 2px 4px; }
    .hd .x:hover { opacity: 1; }
    .list { overflow-y: auto; padding: 6px 8px; }
    .item { padding: 8px; border-radius: 9px; margin-bottom: 4px; background: #1e1e24; }
    .item .u { color: #a9c7ff; word-break: break-all; font-size: 11px; line-height: 1.4; }
    .item .btns { display: flex; gap: 6px; margin-top: 6px; flex-wrap: wrap; }
    button {
      background: #2d2d35; color: #e8e8ec; border: 1px solid rgba(255,255,255,.12);
      border-radius: 7px; padding: 5px 10px; font-size: 12px; cursor: pointer;
    }
    button:hover { background: #3a3a44; }
    button.primary { background: #2563eb; border-color: #3b82f6; }
    button.primary:hover { background: #1d4ed8; }
    .empty { color: #77777f; text-align: center; padding: 20px; line-height: 1.6; }
    .ft { display: flex; gap: 6px; padding: 8px 14px; border-top: 1px solid rgba(255,255,255,.08); color: #77777f; }
    .toast {
      position: fixed; right: 18px; bottom: 120px; z-index: 2147483647;
      padding: 8px 12px; border-radius: 8px; background: #1e1e24; color: #eee;
      border: 1px solid rgba(255,255,255,.15); box-shadow: 0 8px 24px rgba(0,0,0,.4);
      font-size: 12px; opacity: 0; transform: translateY(6px); transition: all .18s;
      pointer-events: none;
    }
    .toast.show { opacity: 1; transform: translateY(0); }
  `;

  function mount() {
    if (root || !IS_TOP) return;
    const host = document.createElement('div');
    host.id = 'vidtrawl-host';
    (document.documentElement || document.body).appendChild(host);
    root = host.attachShadow({ mode: 'open' });

    const style = document.createElement('style');
    style.textContent = CSS;
    root.appendChild(style);

    const wrap = document.createElement('div');
    wrap.innerHTML = `
      <div class="fab" id="vt-fab">VidTrawl <span class="cnt" id="vt-cnt">0</span></div>
      <div class="panel" id="vt-panel" hidden>
        <div class="hd"><b>VidTrawl</b><span class="st" id="vt-status">检测中…</span><span class="x" id="vt-close">×</span></div>
        <div class="list" id="vt-list"></div>
        <div class="ft">检测 .m3u8 / .mpd；下载、展开、合并由本机 VidTrawl 完成</div>
      </div>
      <div class="toast" id="vt-toast"></div>
    `;
    root.appendChild(wrap);

    listEl = root.querySelector('#vt-list');
    statusEl = root.querySelector('#vt-status');
    countEl = root.querySelector('#vt-cnt');
    countEl.textContent = String(urls.size);

    root.querySelector('#vt-fab').addEventListener('click', () => {
      const p = root.querySelector('#vt-panel');
      p.hidden = !p.hidden;
      if (!p.hidden) {
        scan();
        renderList();
        checkApp();
      }
    });
    root.querySelector('#vt-close').addEventListener('click', () => {
      root.querySelector('#vt-panel').hidden = true;
    });

    renderStatus();
    renderList();
  }

  function renderStatus() {
    if (!statusEl) return;
    statusEl.textContent = appOnline ? APP_NAME + ' 已连接' : APP_NAME + ' 未启动';
    statusEl.style.color = appOnline ? '#4ade80' : '#f87171';
  }

  function renderList() {
    if (!listEl) return;
    if (!urls.size) {
      listEl.innerHTML = '<div class="empty">还没有检测到 m3u8 / mpd。<br>播放页面视频，或刷新页面后再打开面板。</div>';
      return;
    }
    listEl.innerHTML = '';
    for (const url of urls.values()) {
      const item = document.createElement('div');
      item.className = 'item';

      const u = document.createElement('div');
      u.className = 'u';
      u.textContent = url;
      u.title = url;
      item.appendChild(u);

      const btns = document.createElement('div');
      btns.className = 'btns';

      const send = document.createElement('button');
      send.className = 'primary';
      send.textContent = '发送到 VidTrawl';
      send.onclick = () => sendToApp(url);
      btns.appendChild(send);

      const copy = document.createElement('button');
      copy.textContent = '复制';
      copy.onclick = () => { navigator.clipboard.writeText(url).catch(() => {}); };
      btns.appendChild(copy);

      item.appendChild(btns);
      listEl.appendChild(item);
    }
  }

  let toastTimer = null;
  function toast(text) {
    if (!root) return;
    const el = root.querySelector('#vt-toast');
    if (!el) return;
    el.textContent = text;
    el.classList.add('show');
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => el.classList.remove('show'), 2600);
  }

  // ------------------------------------------------------------
  // 启动
  // ------------------------------------------------------------
  function boot() {
    hookNetwork();
    if (!IS_TOP) {
      setInterval(scan, 3000);
      return;
    }
    mount();
    window.addEventListener('message', (e) => {
      const d = e.data;
      if (d && typeof d === 'object' && typeof d.__vidtrawl === 'string') record(d.__vidtrawl);
    });
    setTimeout(scan, 800);
    setInterval(scan, 3000);
    setInterval(() => {
      if (root && !root.querySelector('#vt-panel').hidden) checkApp();
    }, 5000);
    try {
      new MutationObserver(() => scan()).observe(document.documentElement, { childList: true, subtree: true });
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
