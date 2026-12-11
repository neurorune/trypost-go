/* ==========================================================================
   trypost web client

   No framework, no build step, no external requests. The file is organised in
   sections:

     1.  Constants, icons and tiny utilities
     2.  Formatting helpers
     3.  API client and session
     4.  App state and routing
     5.  Login, splash and app shell
     6.  Shared render fragments
     7.  Dashboard
     8.  Calendar
     9.  Posts
     10. Composer
     11. Channels
     12. Media
     13. Settings
     14. Modals, toasts and confirmations
     15. Event delegation and boot
   ========================================================================== */

(() => {
  'use strict';

  /* ========================================================================
     1. Constants, icons and tiny utilities
     ======================================================================== */

  const TOKEN_KEY = 'trypost_token';
  const API_BASE = '/api/v1';
  const PAGE_SIZE = 30;
  const CALENDAR_FETCH_MAX = 600;
  const ALLOWED_VIEWS = ['dashboard', 'calendar', 'posts', 'channels', 'media', 'settings'];

  const ICONS = {
    dashboard:
      '<rect x="3" y="3" width="7" height="7" rx="1.6"/><rect x="14" y="3" width="7" height="7" rx="1.6"/><rect x="3" y="14" width="7" height="7" rx="1.6"/><rect x="14" y="14" width="7" height="7" rx="1.6"/>',
    calendar:
      '<rect x="3" y="4.5" width="18" height="16.5" rx="2.4"/><path d="M8 2.5v4M16 2.5v4M3 9.5h18"/>',
    posts:
      '<path d="M14 2.5H6.5a2 2 0 0 0-2 2v15a2 2 0 0 0 2 2h11a2 2 0 0 0 2-2V8z"/><path d="M14 2.5V8h5M8 12h8M8 16h6"/>',
    channels:
      '<path d="M10.6 13.4a4.6 4.6 0 0 0 6.5.2l2.5-2.5a4.6 4.6 0 0 0-6.5-6.5l-1.4 1.4"/><path d="M13.4 10.6a4.6 4.6 0 0 0-6.5-.2l-2.5 2.5a4.6 4.6 0 0 0 6.5 6.5l1.4-1.4"/>',
    media:
      '<rect x="3" y="3.5" width="18" height="17" rx="2.4"/><circle cx="8.4" cy="9" r="1.5"/><path d="m21 15.2-5-5L5 20.5"/>',
    settings:
      '<path d="M4 7h9M19 7h1M4 17h2M12 17h8"/><circle cx="16" cy="7" r="2.1"/><circle cx="9" cy="17" r="2.1"/>',
    plus: '<path d="M12 5v14M5 12h14"/>',
    x: '<path d="M6 6l12 12M18 6 6 18"/>',
    check: '<path d="m5 12.5 4.5 4.5L19 7"/>',
    'chevron-left': '<path d="m15 18-6-6 6-6"/>',
    'chevron-right': '<path d="m9 18 6-6-6-6"/>',
    'chevron-down': '<path d="m6 9 6 6 6-6"/>',
    trash:
      '<path d="M4 7h16M10 11v6M14 11v6M6 7l1 13h10l1-13M9 7V4h6v3"/>',
    edit:
      '<path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4z"/>',
    copy:
      '<rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>',
    logout:
      '<path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4M16 17l5-5-5-5M21 12H9"/>',
    search: '<circle cx="11" cy="11" r="7"/><path d="m20 20-3.5-3.5"/>',
    upload:
      '<path d="M12 16V4M7 9l5-5 5 5"/><path d="M20 16v3a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-3"/>',
    refresh:
      '<path d="M21 12a9 9 0 1 1-2.64-6.36"/><path d="M21 3v6h-6"/>',
    menu: '<path d="M4 7h16M4 12h16M4 17h16"/>',
    clock: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>',
    alert:
      '<path d="M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z"/><path d="M12 9v4M12 17h.01"/>',
    external:
      '<path d="M15 3h6v6M10 14 21 3M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>',
    zap: '<path d="M13 2 3 14h8l-1 8 11-13h-8z"/>',
    eye:
      '<path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7-10-7-10-7z"/><circle cx="12" cy="12" r="3"/>',
    'eye-off':
      '<path d="M3 3l18 18M10.6 10.7a3 3 0 0 0 4.2 4.2"/><path d="M9.9 5.2A10.8 10.8 0 0 1 12 5c6.5 0 10 7 10 7a18.4 18.4 0 0 1-3 4.2M6.2 6.7A18 18 0 0 0 2 12s3.5 7 10 7a10.7 10.7 0 0 0 4-.8"/>',
    file:
      '<path d="M14 2.5H6.5a2 2 0 0 0-2 2v15a2 2 0 0 0 2 2h11a2 2 0 0 0 2-2V8z"/><path d="M14 2.5V8h5"/>',
    play: '<path d="m9 6 9 6-9 6z"/>',
    key:
      '<circle cx="7.5" cy="15.5" r="4.5"/><path d="m11 12 8-8M17 6l2 2M15 8l2 2"/>',
    server:
      '<rect x="3" y="4" width="18" height="6" rx="2"/><rect x="3" y="14" width="18" height="6" rx="2"/><path d="M7 7h.01M7 17h.01"/>',
    terminal:
      '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="m7 9 3 3-3 3M13 15h4"/>',
    send: '<path d="M22 2 11 13M22 2l-7 20-4-9-9-4z"/>',
    filter: '<path d="M4 5h16l-6 7v6l-4 2v-8z"/>',
    'arrow-right': '<path d="M5 12h14M13 6l6 6-6 6"/>',
    more:
      '<circle cx="5" cy="12" r="1" fill="currentColor" stroke="none"/><circle cx="12" cy="12" r="1" fill="currentColor" stroke="none"/><circle cx="19" cy="12" r="1" fill="currentColor" stroke="none"/>',
    inbox:
      '<path d="M4 12h4l2 3h4l2-3h4"/><path d="M5.5 5h13L21 12v5a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-5z"/>',
    shield:
      '<path d="M12 3 4 6v6c0 5 3.5 8 8 10 4.5-2 8-5 8-10V6z"/><path d="m9 12 2 2 4-4"/>',
    'check-circle': '<circle cx="12" cy="12" r="9"/><path d="m8.5 12.5 2.5 2.5 4.5-5"/>',
    'x-circle': '<circle cx="12" cy="12" r="9"/><path d="m9 9 6 6M15 9l-6 6"/>',
    info: '<circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/>',
    dot: '<circle cx="12" cy="12" r="4" fill="currentColor" stroke="none"/>',
  };

  function icon(name, size = 18, cls = '') {
    const meta = ICONS[name] || ICONS.dot;
    return (
      `<svg class="icon ${cls}" width="${size}" height="${size}" viewBox="0 0 24 24" ` +
      `fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" ` +
      `stroke-linejoin="round" aria-hidden="true">${meta}</svg>`
    );
  }

  const PLATFORM_INFO = {
    x: { label: 'X', short: 'X', color: '#0f1419', max: 280, images: 4 },
    linkedin: { label: 'LinkedIn', short: 'in', color: '#0a66c2', max: 3000, images: 10 },
    'linkedin-page': { label: 'LinkedIn Page', short: 'in', color: '#0a66c2', max: 3000, images: 10 },
    instagram: { label: 'Instagram', short: 'IG', color: '#d62976', max: 2200, images: 10 },
    'instagram-facebook': { label: 'Instagram (Facebook)', short: 'IG', color: '#d62976', max: 2200, images: 10 },
    facebook: { label: 'Facebook Page', short: 'f', color: '#1877f2', max: 10000, images: 10 },
    threads: { label: 'Threads', short: '@', color: '#101010', max: 500, images: 10 },
    tiktok: { label: 'TikTok', short: 'TT', color: '#111111', max: 2200, images: 0 },
    youtube: { label: 'YouTube Shorts', short: 'YT', color: '#e00b25', max: 5000, images: 0, requiresText: true },
    pinterest: { label: 'Pinterest', short: 'P', color: '#d81b32', max: 800, images: 5 },
    bluesky: { label: 'Bluesky', short: 'B', color: '#0a7aff', max: 300, images: 4 },
    mastodon: { label: 'Mastodon', short: 'M', color: '#6364ff', max: 500, images: 4 },
    telegram: { label: 'Telegram', short: 'T', color: '#2aabee', max: 4096, images: 10 },
    discord: { label: 'Discord', short: 'D', color: '#5865f2', max: 2000, images: 10 },
    google_business: { label: 'Google Business Profile', short: 'G', color: '#4285f4', max: 1500, images: 1 },
  };

  const POST_STATUS = {
    draft: { label: 'Draft', cls: 'draft', icon: 'file' },
    pending_approval: { label: 'In review', cls: 'pending_approval', icon: 'clock' },
    scheduled: { label: 'Scheduled', cls: 'scheduled', icon: 'clock' },
    publishing: { label: 'Publishing', cls: 'publishing', icon: 'zap' },
    published: { label: 'Published', cls: 'published', icon: 'check-circle' },
    failed: { label: 'Failed', cls: 'failed', icon: 'alert' },
  };

  const TOKEN_SCOPES = [
    { name: 'posts:read', desc: 'Read posts, calendar and media' },
    { name: 'posts:write', desc: 'Create, edit, publish and delete posts' },
    { name: 'channels:read', desc: 'List connected accounts' },
    { name: 'channels:write', desc: 'Connect, edit and remove channels' },
    { name: 'workspace:read', desc: 'Read workspace and platform info' },
    { name: 'tokens:write', desc: 'Mint additional API tokens' },
    { name: '*', desc: 'Wildcard — grants every scope' },
  ];

  const META_FIELDS = {
    mastodon: [
      { key: 'instance', label: 'Mastodon instance', placeholder: 'https://mastodon.social', required: true, hint: 'Base URL of the instance that hosts the account.' },
    ],
    discord: [
      { key: 'guild_id', label: 'Guild (server) ID', placeholder: '123456789012345678', required: true },
      { key: 'channel_id', label: 'Channel ID', placeholder: '123456789012345678', required: true },
    ],
    telegram: [
      { key: 'chat_id', label: 'Chat ID', placeholder: '-1001234567890', required: true, hint: 'Use a negative ID for channels and groups.' },
    ],
    facebook: [
      { key: 'page_id', label: 'Facebook page ID', placeholder: '1234567890', required: true },
    ],
    instagram: [
      { key: 'user_id', label: 'Instagram user ID', placeholder: '17841400000000000', required: true },
    ],
    threads: [
      { key: 'user_id', label: 'Threads user ID', placeholder: '1234567890', required: true },
    ],
    pinterest: [
      { key: 'board_id', label: 'Pinterest board ID', placeholder: '1234567890', required: true },
    ],
    google_business: [
      { key: 'account_id', label: 'Google Business account ID', placeholder: '1234567890', required: true },
      { key: 'location_id', label: 'Location ID', placeholder: '9876543210', required: true },
    ],
    youtube: [
      { key: 'channel_id', label: 'YouTube channel ID', placeholder: 'UCxxxxxxxxxxxxxxxx', required: true },
    ],
    'linkedin-page': [
      { key: 'organization_id', label: 'LinkedIn organization ID', placeholder: '12345678', required: false },
    ],
  };

  const PLATFORM_HINTS = {
    x: 'Create an app in the X developer portal and paste a user access token with read and write permission. platform_user_id is the numeric user ID.',
    linkedin: 'Paste a LinkedIn member access token with w_member_social. platform_user_id is the member sub from the profile endpoint.',
    'linkedin-page': 'Use a page access token. Add the organization ID in the platform fields below so posts target the company page.',
    instagram: 'Instagram publishing needs a professional account and a long-lived token. Add the Instagram user ID under platform fields. Media URLs must be publicly reachable.',
    'instagram-facebook': 'Connect through a Facebook page that owns an Instagram business account. Media URLs must be publicly reachable.',
    facebook: 'Use a page access token with pages_manage_posts. The page ID is required below.',
    threads: 'Threads uses a long-lived Threads token. Images and videos must be publicly reachable URLs.',
    tiktok: 'TikTok publishing is limited to approved developer apps. Use the open_id returned by the TikTok token exchange.',
    youtube: 'Connect a Google account with YouTube upload scope. Shorts need a channel ID; a title is required as post text.',
    pinterest: 'Pinterest needs a board ID and an access token with pins:write. Media URLs must be public.',
    bluesky: 'Bluesky uses an app password rather than OAuth. Put the handle in username and the app password in the access token.',
    mastodon: 'Instance is required. The token needs write:statuses and write:media. The instance is also prefilled for OAuth.',
    telegram: 'Create a bot with BotFather and use the bot token. chat_id is the numeric target chat or channel.',
    discord: 'Use a bot token with Send Messages permission. Guild ID and channel ID are required.',
    google_business: 'Use a Google Business Profile token. Account ID and location ID are required.',
  };

  const WEEKDAY_NAMES = (() => {
    const fmt = new Intl.DateTimeFormat(undefined, { weekday: 'short' });
    return Array.from({ length: 7 }, (_, i) => fmt.format(new Date(2020, 0, 5 + i)));
  })();

  const MONTH_FMT = new Intl.DateTimeFormat(undefined, { month: 'long', year: 'numeric' });
  const DATE_FMT = new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric', year: 'numeric' });
  const DATE_SHORT_FMT = new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric' });
  const DATETIME_FMT = new Intl.DateTimeFormat(undefined, {
    month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit',
  });
  const TIME_FMT = new Intl.DateTimeFormat(undefined, { hour: 'numeric', minute: '2-digit' });
  const FULL_DATE_FMT = new Intl.DateTimeFormat(undefined, {
    weekday: 'long', month: 'long', day: 'numeric', year: 'numeric',
  });
  const REL_FMT = new Intl.RelativeTimeFormat(undefined, { numeric: 'auto' });

  function esc(value) {
    return String(value == null ? '' : value).replace(/[&<>"']/g, (ch) => {
      switch (ch) {
        case '&': return '&amp;';
        case '<': return '&lt;';
        case '>': return '&gt;';
        case '"': return '&quot;';
        default: return '&#39;';
      }
    });
  }

  function safeUrl(value) {
    const url = String(value == null ? '' : value).trim();
    if (!url) return '';
    if (url.startsWith('/') && !url.startsWith('//')) return url;
    if (/^https?:\/\//i.test(url)) return url;
    return '';
  }

  function absoluteUrl(value) {
    const url = safeUrl(value);
    if (!url) return '';
    if (/^https?:\/\//i.test(url)) return url;
    return location.origin + url;
  }

  function $(selector, root) {
    return (root || document).querySelector(selector);
  }

  function $$(selector, root) {
    return Array.from((root || document).querySelectorAll(selector));
  }

  function clearNode(selector) {
    const node = $(selector);
    if (node) node.innerHTML = '';
    return node;
  }

  function runeCount(value) {
    return Array.from(String(value || '')).length;
  }

  function pad2(n) {
    return String(n).padStart(2, '0');
  }

  function plural(count, singular, pluralForm) {
    return `${count} ${count === 1 ? singular : (pluralForm || singular + 's')}`;
  }

  function debounce(fn, wait) {
    let timer = null;
    return function debounced(...args) {
      clearTimeout(timer);
      timer = setTimeout(() => fn.apply(this, args), wait);
    };
  }

  function titleCase(value) {
    return String(value || '')
      .replace(/[_-]+/g, ' ')
      .replace(/\b\w/g, (c) => c.toUpperCase());
  }

  function escapeRegExp(value) {
    return String(value).replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  }

  function sleep(ms) {
    return new Promise((resolve) => setTimeout(resolve, ms));
  }

  /* ========================================================================
     2. Formatting helpers
     ======================================================================== */

  function toDate(value) {
    if (!value) return null;
    if (value instanceof Date) return Number.isNaN(value.getTime()) ? null : value;
    const date = new Date(value);
    return Number.isNaN(date.getTime()) ? null : date;
  }

  function dateKey(value) {
    const date = value instanceof Date ? value : toDate(value);
    if (!date) return '';
    return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())}`;
  }

  function timeValue(value) {
    const date = toDate(value);
    if (!date) return '09:00';
    return `${pad2(date.getHours())}:${pad2(date.getMinutes())}`;
  }

  function toDateTimeLocal(value) {
    const date = toDate(value);
    if (!date) return '';
    return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())}T${pad2(date.getHours())}:${pad2(date.getMinutes())}`;
  }

  function combineLocal(dateValue, timeVal) {
    if (!dateValue || !timeVal) return null;
    const date = new Date(`${dateValue}T${timeVal}:00`);
    return Number.isNaN(date.getTime()) ? null : date;
  }

  function formatDate(value) {
    const date = toDate(value);
    return date ? DATE_FMT.format(date) : '—';
  }

  function formatDateShort(value) {
    const date = toDate(value);
    return date ? DATE_SHORT_FMT.format(date) : '—';
  }

  function formatDateTime(value) {
    const date = toDate(value);
    return date ? DATETIME_FMT.format(date) : '—';
  }

  function formatTime(value) {
    const date = toDate(value);
    return date ? TIME_FMT.format(date) : '—';
  }

  function formatFullDate(value) {
    const date = toDate(value);
    return date ? FULL_DATE_FMT.format(date) : '—';
  }

  function formatDayKey(key) {
    const date = new Date(`${key}T12:00:00`);
    return Number.isNaN(date.getTime()) ? key : FULL_DATE_FMT.format(date);
  }

  function relativeTime(value) {
    const date = toDate(value);
    if (!date) return '';
    const diff = date.getTime() - Date.now();
    const abs = Math.abs(diff);
    const minute = 60 * 1000;
    const hour = 60 * minute;
    const day = 24 * hour;
    if (abs < 45 * 1000) return diff < 0 ? 'just now' : 'in a moment';
    if (abs < hour) return REL_FMT.format(Math.round(diff / minute), 'minute');
    if (abs < day) return REL_FMT.format(Math.round(diff / hour), 'hour');
    if (abs < 7 * day) return REL_FMT.format(Math.round(diff / day), 'day');
    if (abs < 30 * day) return REL_FMT.format(Math.round(diff / (7 * day)), 'week');
    if (abs < 365 * day) return REL_FMT.format(Math.round(diff / (30 * day)), 'month');
    return REL_FMT.format(Math.round(diff / (365 * day)), 'year');
  }

  function formatBytes(bytes) {
    const n = Number(bytes);
    if (!Number.isFinite(n) || n <= 0) return '—';
    const units = ['B', 'KB', 'MB', 'GB'];
    let value = n;
    let unit = 0;
    while (value >= 1024 && unit < units.length - 1) {
      value /= 1024;
      unit += 1;
    }
    return `${value >= 10 || unit === 0 ? Math.round(value) : value.toFixed(1)} ${units[unit]}`;
  }

  function nextHourTime() {
    const date = new Date(Date.now() + 60 * 60 * 1000);
    date.setMinutes(Math.ceil(date.getMinutes() / 15) * 15, 0, 0);
    return timeValue(date);
  }

  /* ========================================================================
     3. API client and session
     ======================================================================== */

  class ApiError extends Error {
    constructor(message, options) {
      super(message);
      this.name = 'ApiError';
      const opts = options || {};
      this.code = opts.code || '';
      this.field = opts.field || '';
      this.status = opts.status || 0;
    }
  }

  let authFailureHandled = false;

  async function api(path, options) {
    const opts = options || {};
    const headers = new Headers(opts.headers || {});
    const token = Object.prototype.hasOwnProperty.call(opts, 'tokenOverride')
      ? opts.tokenOverride
      : state.token;
    if (token) headers.set('Authorization', `Bearer ${token}`);
    headers.set('Accept', 'application/json');

    let body = opts.body;
    if (body !== undefined && body !== null && !(body instanceof FormData)) {
      headers.set('Content-Type', 'application/json');
      body = JSON.stringify(body);
    }

    let response;
    try {
      response = await fetch(API_BASE + path, {
        method: opts.method || 'GET',
        headers,
        body,
        credentials: 'same-origin',
        cache: 'no-store',
      });
    } catch (error) {
      if (error && error.name === 'AbortError') throw error;
      throw new ApiError('Cannot reach the server. Check your connection and try again.', {
        code: 'network_error',
      });
    }

    let payload = null;
    const text = await response.text();
    if (text) {
      try {
        payload = JSON.parse(text);
      } catch (error) {
        payload = null;
      }
    }

    if (response.status === 401) {
      if (!opts.noAuthRedirect) handleUnauthorized();
      throw new ApiError('Your API token is missing or no longer valid.', {
        code: 'unauthorized',
        status: 401,
      });
    }

    if (!response.ok) {
      const err = payload && payload.error ? payload.error : {};
      throw new ApiError(err.message || `Request failed (HTTP ${response.status}).`, {
        code: err.code || 'request_failed',
        field: err.field || '',
        status: response.status,
      });
    }

    return payload;
  }

  function uploadMedia(file, alt, onProgress) {
    return new Promise((resolve, reject) => {
      const xhr = new XMLHttpRequest();
      xhr.open('POST', `${API_BASE}/media`);
      xhr.setRequestHeader('Authorization', `Bearer ${state.token}`);
      xhr.setRequestHeader('Accept', 'application/json');

      if (xhr.upload && typeof onProgress === 'function') {
        xhr.upload.onprogress = (event) => {
          if (event.lengthComputable && event.total > 0) {
            onProgress(Math.min(100, Math.round((event.loaded / event.total) * 100)));
          }
        };
      }

      xhr.onerror = () => {
        reject(new ApiError('Upload failed. Check your connection and try again.', { code: 'network_error' }));
      };

      xhr.onload = () => {
        let payload = null;
        try {
          payload = xhr.responseText ? JSON.parse(xhr.responseText) : null;
        } catch (error) {
          payload = null;
        }
        if (xhr.status === 401) {
          handleUnauthorized();
          reject(new ApiError('Your API token is missing or no longer valid.', { status: 401 }));
          return;
        }
        if (xhr.status >= 200 && xhr.status < 300) {
          resolve(payload && payload.data ? payload.data : payload);
          return;
        }
        const err = payload && payload.error ? payload.error : {};
        reject(new ApiError(err.message || `Upload failed (HTTP ${xhr.status}).`, {
          code: err.code || 'upload_failed',
          field: err.field || 'file',
          status: xhr.status,
        }));
      };

      const form = new FormData();
      form.append('file', file);
      if (alt) form.append('alt', alt);
      xhr.send(form);
    });
  }

  async function fetchHealth() {
    try {
      const response = await fetch('/healthz', {
        headers: { Accept: 'application/json' },
        credentials: 'same-origin',
        cache: 'no-store',
      });
      if (!response.ok) throw new Error(`HTTP ${response.status}`);
      const payload = await response.json();
      const data = payload && payload.data ? payload.data : payload;
      return {
        ok: true,
        status: (data && data.status) || 'ok',
        version: (data && data.version) || '',
        checkedAt: Date.now(),
      };
    } catch (error) {
      return { ok: false, status: 'unreachable', version: '', checkedAt: Date.now() };
    }
  }

  function handleUnauthorized() {
    if (authFailureHandled) return;
    authFailureHandled = true;
    try { localStorage.removeItem(TOKEN_KEY); } catch (error) { /* storage may be blocked */ }
    state.token = '';
    resetSessionState();
    state.loginToken = '';
    state.loginError = 'Your session expired. Enter your API token to reconnect.';
    renderLogin();
    setTimeout(() => { authFailureHandled = false; }, 60);
  }

  function logout() {
    try { localStorage.removeItem(TOKEN_KEY); } catch (error) { /* ignore */ }
    state.token = '';
    resetSessionState();
    state.loginError = '';
    state.loginToken = '';
    renderLogin();
  }

  /* ========================================================================
     4. App state and routing
     ======================================================================== */

  const state = {
    token: '',
    authenticated: false,
    loginToken: '',
    loginError: '',
    loginBusy: false,
    workspace: null,
    stats: { channels: 0, posts: 0 },
    platforms: [],
    channels: [],
    oauthProviders: [],
    oauthProvidersOk: false,
    health: null,
    route: { name: 'dashboard', params: {} },
    sidebarOpen: false,
    returnFocus: null,
    dashboard: { loading: false, error: '', posts: [], reqId: 0 },
    posts: {
      items: [],
      total: 0,
      offset: 0,
      loading: false,
      error: '',
      hasMore: false,
      filters: { status: '', channel_id: '', search: '' },
      pinned: null,
      reqId: 0,
    },
    calendar: {
      cursor: startOfMonth(new Date()),
      loading: false,
      error: '',
      items: [],
      truncated: false,
      reqId: 0,
    },
    channelsView: { loading: false, error: '', reqId: 0 },
    media: {
      items: [],
      loaded: false,
      loading: false,
      error: '',
      unsupported: false,
      reqId: 0,
    },
    upload: null,
    settings: {
      creating: false,
      error: '',
      newToken: null,
      name: '',
      scopes: TOKEN_SCOPES.filter((s) => s.name !== '*').map((s) => s.name),
    },
    composer: null,
    channelForm: null,
    dayModal: null,
    confirm: null,
    confirmResolve: null,
  };

  function resetSessionState() {
    if (state.confirmResolve) {
      const resolve = state.confirmResolve;
      state.confirmResolve = null;
      state.confirm = null;
      resolve(false);
    }
    if (state.upload && state.upload.previewUrl) URL.revokeObjectURL(state.upload.previewUrl);
    state.authenticated = false;
    state.workspace = null;
    state.stats = { channels: 0, posts: 0 };
    state.platforms = [];
    state.channels = [];
    state.oauthProviders = [];
    state.oauthProvidersOk = false;
    state.health = null;
    state.sidebarOpen = false;
    state.dashboard = { loading: false, error: '', posts: [], reqId: 0 };
    state.posts = {
      items: [], total: 0, offset: 0, loading: false, error: '', hasMore: false,
      filters: { status: '', channel_id: '', search: '' }, pinned: null, reqId: 0,
    };
    state.calendar = {
      cursor: startOfMonth(new Date()), loading: false, error: '', items: [],
      truncated: false, reqId: 0,
    };
    state.channelsView = { loading: false, error: '', reqId: 0 };
    state.media = { items: [], loaded: false, loading: false, error: '', unsupported: false, reqId: 0 };
    state.upload = null;
    state.settings = {
      creating: false, error: '', newToken: null, name: '',
      scopes: TOKEN_SCOPES.filter((s) => s.name !== '*').map((s) => s.name),
    };
    state.composer = null;
    state.channelForm = null;
    state.dayModal = null;
    state.confirm = null;
    state.returnFocus = null;
    renderModal();
    document.body.classList.remove('app-mode', 'auth-mode', 'modal-open');
    const shell = $('#app-shell');
    if (shell) shell.classList.remove('sidebar-open');
  }

  function startOfMonth(date) {
    return new Date(date.getFullYear(), date.getMonth(), 1);
  }

  function addMonths(date, delta) {
    return new Date(date.getFullYear(), date.getMonth() + delta, 1);
  }

  function parseRoute() {
    let raw = (location.hash || '').replace(/^#/, '');
    if (!raw) raw = '/dashboard';
    raw = raw.replace(/^\//, '');
    const qIndex = raw.indexOf('?');
    const path = (qIndex === -1 ? raw : raw.slice(0, qIndex)).replace(/\/+$/, '') || 'dashboard';
    const params = {};
    if (qIndex !== -1) {
      const search = new URLSearchParams(raw.slice(qIndex + 1));
      search.forEach((value, key) => { params[key] = value; });
    }
    return { name: ALLOWED_VIEWS.includes(path) ? path : 'dashboard', params };
  }

  // consumeOAuthResult shows the outcome of a connect flow and removes the
  // one-time query parameters so a refresh does not repeat the toast.
  function consumeOAuthResult() {
    let status = '';
    let message = '';
    let started = false;
    try {
      started = sessionStorage.getItem('trypost_oauth_started') === '1';
      sessionStorage.removeItem('trypost_oauth_started');
    } catch (error) { /* ignore */ }

    let nextSearch = '';
    const search = new URLSearchParams(location.search);
    if (search.has('oauth')) {
      status = search.get('oauth') || '';
      message = search.get('message') || '';
      search.delete('oauth');
      search.delete('message');
      nextSearch = search.toString();
    }

    let nextHash = location.hash || '';
    const rawHash = nextHash.replace(/^#/, '');
    const qIndex = rawHash.indexOf('?');
    if (qIndex !== -1) {
      const path = rawHash.slice(0, qIndex);
      const hashParams = new URLSearchParams(rawHash.slice(qIndex + 1));
      if (hashParams.has('oauth')) {
        status = status || hashParams.get('oauth') || '';
        message = message || hashParams.get('message') || '';
        hashParams.delete('oauth');
        hashParams.delete('message');
        hashParams.delete('platform');
        nextHash = `#${path}${hashParams.toString() ? `?${hashParams}` : ''}`;
      }
    }

    if (!status) return;
    if (nextSearch !== location.search.replace(/^\?/, '') || nextHash !== location.hash) {
      history.replaceState(null, '', `${location.pathname}${nextSearch ? `?${nextSearch}` : ''}${nextHash}`);
    }
    if (status === 'connected') {
      const platform = new URLSearchParams(rawHash.slice(qIndex + 1)).get('platform') || '';
      toast(platform ? `${platformLabel(platform)} connected.` : 'Account connected.', 'success');
    } else if (status === 'error') {
      toast(message || 'The connection could not be completed.', 'error');
    } else if (started) {
      toast('The connection was cancelled.', 'warn');
    }
  }

  function routeTitle(name) {    switch (name) {
      case 'calendar': return 'Calendar';
      case 'posts': return 'Posts';
      case 'channels': return 'Channels';
      case 'media': return 'Media';
      case 'settings': return 'Settings';
      default: return 'Dashboard';
    }
  }

  function normalizeInitialLocation() {
    const path = location.pathname.replace(/\/+$/, '');
    const simple = path.replace(/^\//, '');
    if (ALLOWED_VIEWS.includes(simple) && !location.hash) {
      history.replaceState(null, '', `/#/${simple}${location.search || ''}`);
    }
  }

  function renderView() {
    if (!state.authenticated) return;
    state.route = parseRoute();
    updateShell();
    const view = $('#view');
    if (!view) return;
    closeSidebar();
    document.title = `${routeTitle(state.route.name)} · trypost`;
    window.scrollTo({ top: 0, behavior: 'auto' });
    switch (state.route.name) {
      case 'calendar': showCalendar(); break;
      case 'posts': showPosts(state.route.params); break;
      case 'channels': showChannels(); break;
      case 'media': showMedia(); break;
      case 'settings': showSettings(); break;
      default: showDashboard();
    }
  }

  function refreshCurrentView() {
    switch (state.route.name) {
      case 'dashboard': loadDashboard(); break;
      case 'calendar': loadCalendar(); break;
      case 'posts': loadPosts({ reset: true }); break;
      case 'channels': loadChannelsView(); break;
      case 'media': loadMedia(); break;
      case 'settings': renderSettingsView(); break;
      default: break;
    }
  }

  /* ========================================================================
     5. Login, splash and app shell
     ======================================================================== */

  function brandMark(size) {
    const px = size || 30;
    return (
      `<span class="brand-mark" style="width:${px}px;height:${px}px">` +
      `<svg viewBox="0 0 32 32" width="${Math.round(px * 0.62)}" height="${Math.round(px * 0.62)}" aria-hidden="true">` +
      '<path d="M9.5 22.5 22.5 9.5M12 9.5h10.5V20" fill="none" stroke="#fff" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"/>' +
      '</svg></span>'
    );
  }

  function renderSplash() {
    const app = $('#app');
    if (!app) return;
    document.body.classList.remove('auth-mode');
    app.innerHTML =
      '<div class="boot-splash">' +
      `<div class="boot-mark">${brandMark(46)}</div>` +
      '<div class="boot-spinner"><span class="spinner dark"></span><span>Loading your workspace…</span></div>' +
      '</div>';
    clearModalRoot();
  }

  function renderBootError(message) {
    const app = $('#app');
    if (!app) return;
    document.body.classList.remove('auth-mode');
    app.innerHTML =
      '<div class="boot-error">' +
      '<div class="boot-error-card">' +
      `<div style="display:flex;justify-content:center;margin-bottom:14px">${brandMark(38)}</div>` +
      '<h1>Can’t load trypost</h1>' +
      `<p>${esc(message || 'The server did not return the workspace.')}</p>` +
      '<div class="boot-error-actions">' +
      `<button type="button" class="btn primary" data-action="retry-boot">${icon('refresh', 15)} Try again</button>` +
      '<button type="button" class="btn" data-action="logout">Sign out</button>' +
      '</div></div></div>';
  }

  function renderLogin() {
    const app = $('#app');
    if (!app) return;
    document.body.classList.remove('app-mode');
    document.body.classList.add('auth-mode');
    clearModalRoot();
    app.innerHTML =
      '<div class="auth-screen">' +
      '<div class="auth-glow one"></div><div class="auth-glow two"></div>' +
      '<div class="auth-card">' +
      `<div class="auth-brand">${brandMark(34)}<span class="auth-brand-name">try<span>post</span></span></div>` +
      '<h1 class="auth-title">Sign in to your workspace</h1>' +
      '<p class="auth-sub">Paste a workspace API token to manage channels, schedules and posts.</p>' +
      '<form class="auth-form" id="login-form" novalidate>' +
      (state.loginError
        ? `<div class="auth-error" role="alert">${icon('alert', 15)}<span>${esc(state.loginError)}</span></div>`
        : '') +
      '<div class="field">' +
      '<label for="login-token">API token</label>' +
      '<div class="auth-input-wrap">' +
      `<input class="input" id="login-token" name="token" type="password" value="${esc(state.loginToken)}" ` +
      'autocomplete="off" autocapitalize="off" spellcheck="false" placeholder="tp_…" ' +
      `${state.loginBusy ? 'disabled ' : ''}aria-describedby="login-help">` +
      `<button type="button" class="icon-btn auth-reveal" data-action="toggle-token-visibility" aria-label="Show token">${icon('eye', 17)}</button>` +
      '</div></div>' +
      `<button type="submit" class="btn primary lg" ${state.loginBusy ? 'disabled' : ''}>` +
      (state.loginBusy ? '<span class="spinner"></span> Connecting…' : `${icon('arrow-right', 16)} Connect to workspace`) +
      '</button>' +
      '</form>' +
      '<div class="auth-help" id="login-help">' +
      `<div class="auth-help-title">${icon('terminal', 15)} Create a token on the server</div>` +
      '<p>Run this where trypost is installed, then paste the token above. Tokens are shown once.</p>' +
      '<div class="auth-command"><code>trypost token create --name web --scopes \'*\'</code>' +
      `<button type="button" class="icon-btn" data-action="copy" data-copy="trypost token create --name web --scopes '*'" aria-label="Copy command">${icon('copy', 15)}</button>` +
      '</div></div>' +
      `<div class="auth-foot">${icon('shield', 13)} Self-hosted · the token is stored only in this browser</div>` +
      '</div></div>';

    if (!state.loginBusy) {
      const input = $('#login-token');
      if (input) {
        setTimeout(() => {
          input.focus();
          const len = input.value.length;
          try { input.setSelectionRange(len, len); } catch (error) { /* ignore */ }
        }, 20);
      }
    }
  }

  function toggleTokenVisibility() {
    const input = $('#login-token');
    if (!input) return;
    const button = $('.auth-reveal');
    const visible = input.type === 'text';
    input.type = visible ? 'password' : 'text';
    if (button) {
      button.innerHTML = icon(visible ? 'eye' : 'eye-off', 17);
      button.setAttribute('aria-label', visible ? 'Show token' : 'Hide token');
    }
    input.focus();
  }

  async function submitLogin() {
    const input = $('#login-token');
    const token = (input ? input.value : state.loginToken).trim();
    state.loginToken = token;
    if (!token) {
      state.loginError = 'Enter an API token to continue.';
      renderLogin();
      return;
    }
    if (state.loginBusy) return;
    state.loginError = '';
    state.loginBusy = true;
    renderLogin();
    try {
      const workspacePayload = await api('/workspace', {
        tokenOverride: token,
        noAuthRedirect: true,
      });
      try { localStorage.setItem(TOKEN_KEY, token); } catch (error) { /* ignore */ }
      state.token = token;
      state.loginBusy = false;
      state.loginToken = '';
      await startSession(workspacePayload);
    } catch (error) {
      state.loginBusy = false;
      if (error.status === 401) {
        state.loginError = 'That token was rejected. Check it and try again.';
      } else {
        state.loginError = error.message || 'Could not connect to the workspace.';
      }
      renderLogin();
    }
  }

  async function startSession(preloadedWorkspace) {
    renderSplash();
    try {
      let workspacePayload = preloadedWorkspace;
      if (!workspacePayload) {
        workspacePayload = await api('/workspace');
        if (!state.token) return;
      }
      applyWorkspacePayload(workspacePayload);

      const results = await Promise.allSettled([
        api('/platforms'),
        api('/channels'),
        api('/oauth/providers'),
        fetchHealth(),
      ]);
      if (!state.token) return;

      const [platforms, channels, providers, health] = results;
      if (platforms.status === 'fulfilled') {
        state.platforms = Array.isArray(platforms.value.data) ? platforms.value.data : [];
      }
      if (channels.status === 'fulfilled') {
        state.channels = Array.isArray(channels.value.data) ? channels.value.data : [];
      }
      if (providers.status === 'fulfilled') {
        state.oauthProviders = Array.isArray(providers.value.data) ? providers.value.data : [];
        state.oauthProvidersOk = true;
      } else {
        state.oauthProviders = [];
        state.oauthProvidersOk = false;
      }
      if (health.status === 'fulfilled') state.health = health.value;

      consumeOAuthResult();
      mountShell();
      if (!location.hash) history.replaceState(null, '', '#/dashboard');
      renderView();
    } catch (error) {
      if (!state.token) return;
      renderBootError(error.message || 'The workspace request failed.');
    }
  }

  function applyWorkspacePayload(payload) {
    const data = payload && payload.data ? payload.data : (payload || {});
    state.workspace = data.workspace || null;
    const stats = data.stats || {};
    state.stats = {
      channels: Number(stats.channels) || 0,
      posts: Number(stats.posts) || 0,
    };
  }

  function mountShell() {
    document.body.classList.remove('auth-mode');
    document.body.classList.add('app-mode');
    state.authenticated = true;
    const workspace = state.workspace || { name: 'Workspace', timezone: 'UTC' };
    const name = workspace.name || 'Workspace';
    const initial = (name.trim().charAt(0) || 'W').toUpperCase();
    const timezone = workspace.timezone || 'UTC';
    const app = $('#app');
    if (!app) return;

    app.innerHTML =
      '<div class="app-shell" id="app-shell">' +
      '<aside class="sidebar" id="sidebar" aria-label="Main navigation">' +
      '<div class="brand">' +
      `${brandMark(30)}<span class="brand-word">trypost</span><span class="brand-pill">web</span>` +
      '</div>' +
      `<div class="workspace-card" title="${esc(name)}">` +
      `<div class="workspace-avatar">${esc(initial)}</div>` +
      '<div class="workspace-meta">' +
      `<div class="workspace-name">${esc(name)}</div>` +
      `<div class="workspace-sub">${esc(timezone)} · ${plural(state.channels.filter((c) => !c.disabled).length, 'channel')}</div>` +
      '</div></div>' +
      '<nav class="nav">' +
      '<div class="nav-section">Workspace</div>' +
      navLink('dashboard', 'dashboard', 'Dashboard') +
      navLink('calendar', 'calendar', 'Calendar') +
      navLink('posts', 'posts', 'Posts') +
      navLink('channels', 'channels', 'Channels') +
      navLink('media', 'media', 'Media') +
      '<div class="nav-section" style="margin-top:10px">Configure</div>' +
      navLink('settings', 'settings', 'Settings') +
      '</nav>' +
      '<div class="sidebar-foot">' +
      `<div class="health-pill" id="sidebar-health" title="trypost server health">${healthPillHTML()}</div>` +
      `<button type="button" class="sidebar-logout" data-action="logout">${icon('logout', 16)}<span>Sign out</span></button>` +
      '</div></aside>' +
      '<div class="sidebar-scrim" data-action="close-sidebar" aria-hidden="true"></div>' +
      '<div class="main-wrap">' +
      '<header class="topbar">' +
      `<button type="button" class="icon-btn" data-action="open-sidebar" aria-label="Open navigation">${icon('menu', 20)}</button>` +
      '<div class="topbar-title" id="topbar-title">Dashboard</div>' +
      `<button type="button" class="btn primary sm" data-action="new-post">${icon('plus', 15)} New</button>` +
      '</header>' +
      '<main class="view" id="view" tabindex="-1"></main>' +
      '</div></div>';
    updateShell();
  }

  function navLink(view, iconName, label) {
    return (
      `<a class="nav-link" href="#/${view}" data-nav="${view}">` +
      `<span class="nav-icon">${icon(iconName, 18)}</span>` +
      `<span class="nav-label">${esc(label)}</span>` +
      '</a>'
    );
  }

  function healthPillHTML() {
    const health = state.health;
    if (!health) {
      return '<span class="health-dot"></span><span>API status unknown</span>';
    }
    if (!health.ok) {
      return '<span class="health-dot bad"></span><span>API unreachable</span>';
    }
    const version = health.version ? `v${esc(String(health.version).replace(/^v/, ''))}` : 'healthy';
    return `<span class="health-dot ok"></span><span><strong>${version}</strong> · online</span>`;
  }

  function updateShell() {
    const route = state.route;
    $$('.nav-link').forEach((link) => {
      link.classList.toggle('active', link.dataset.nav === route.name);
    });
    const topbarTitle = $('#topbar-title');
    if (topbarTitle) topbarTitle.textContent = routeTitle(route.name);
    const health = $('#sidebar-health');
    if (health) health.innerHTML = healthPillHTML();
  }

  function toggleSidebar(open) {
    const shell = $('#app-shell');
    if (!shell) return;
    const next = typeof open === 'boolean' ? open : !shell.classList.contains('sidebar-open');
    state.sidebarOpen = next;
    shell.classList.toggle('sidebar-open', next);
    document.body.classList.toggle('modal-open', next || Boolean(activeModalKind()));
  }

  function closeSidebar() {
    state.sidebarOpen = false;
    const shell = $('#app-shell');
    if (shell) shell.classList.remove('sidebar-open');
    document.body.classList.toggle('modal-open', Boolean(activeModalKind()));
  }

  /* ========================================================================
     6. Shared render fragments
     ======================================================================== */

  function pageHeader(title, subtitle, actions) {
    return (
      '<div class="page-head"><div class="page-head-main">' +
      `<h1 class="page-title">${esc(title)}</h1>` +
      (subtitle ? `<p class="page-sub">${esc(subtitle)}</p>` : '') +
      '</div>' +
      (actions ? `<div class="page-actions">${actions}</div>` : '') +
      '</div>'
    );
  }

  function platformInfo(platform) {
    const key = String(platform || '');
    if (PLATFORM_INFO[key]) return PLATFORM_INFO[key];
    const spec = state.platforms.find((p) => p.platform === key);
    const label = spec ? spec.label : titleCase(key || 'Unknown');
    return {
      label,
      short: (label.replace(/[^A-Za-z0-9]/g, '').slice(0, 2) || '?').toUpperCase(),
      color: '#64748b',
      max: spec ? spec.max_content_length : 280,
      images: spec ? spec.max_images : 4,
    };
  }

  function platformLabel(platform) {
    const spec = state.platforms.find((p) => p.platform === platform);
    return (spec && spec.label) || platformInfo(platform).label;
  }

  function platformBadge(platform, size) {
    const info = platformInfo(platform);
    const cls = size ? ` ${size}` : '';
    return (
      `<span class="platform-badge${cls}" style="--pc:${info.color}" ` +
      `title="${esc(platformLabel(platform))}">${esc(info.short)}</span>`
    );
  }

  function platformSpec(platform) {
    const spec = state.platforms.find((p) => p.platform === platform);
    if (spec) return spec;
    const info = platformInfo(platform);
    return {
      platform,
      label: info.label,
      max_content_length: info.max || 280,
      max_images: Number.isFinite(info.images) ? info.images : 4,
      requires_content: Boolean(info.requiresText),
      supports_text_only: info.textOnly !== false,
      publishable: true,
      implemented: true,
    };
  }

  function statusInfo(post) {
    if (post.publish_status === 'retrying') return { label: 'Retrying', cls: 'retrying', icon: 'refresh' };
    if (post.publish_status === 'rejected') return { label: 'Rejected', cls: 'failed', icon: 'x-circle' };
    if (post.publish_status === 'failed' && post.status !== 'failed') {
      return { label: 'Publish failed', cls: 'failed', icon: 'alert' };
    }
    return POST_STATUS[post.status] || {
      label: titleCase(post.status || 'unknown'),
      cls: 'draft',
      icon: 'file',
    };
  }

  function statusBadge(post) {
    const info = statusInfo(post);
    return `<span class="badge status-${info.cls}"><span class="dot"></span>${esc(info.label)}</span>`;
  }

  function channelById(id) {
    return state.channels.find((channel) => channel.id === id) || null;
  }

  function channelName(channel) {
    if (!channel) return 'Unknown channel';
    return channel.display_name || channel.username || channel.platform_user_id || platformLabel(channel.platform);
  }

  function channelHandle(channel) {
    if (!channel) return '';
    if (channel.username) return `@${channel.username}`;
    return channel.platform_user_id || '';
  }

  function postChannel(post) {
    return channelById(post.channel_id) || null;
  }

  function postChannelLabel(post) {
    const channel = postChannel(post);
    if (channel) return channelHandle(channel) || channelName(channel);
    if (post.platform_username) return `@${post.platform_username}`;
    if (post.platform_name) return post.platform_name;
    return platformLabel(post.platform);
  }

  function emptyState(opts) {
    const o = opts || {};
    return (
      `<div class="empty${o.compact ? ' compact' : ''}">` +
      `<div class="empty-icon">${icon(o.icon || 'inbox', o.size || 22)}</div>` +
      `<div class="empty-title">${esc(o.title || 'Nothing here yet')}</div>` +
      (o.text ? `<p class="empty-text">${esc(o.text)}</p>` : '') +
      (o.actions ? `<div class="empty-actions">${o.actions}</div>` : '') +
      '</div>'
    );
  }

  function errorState(message, retryAction) {
    return (
      '<div class="card"><div class="empty">' +
      `<div class="empty-icon" style="background:var(--red-soft);color:var(--red)">${icon('alert', 22)}</div>` +
      '<div class="empty-title">Something went wrong</div>' +
      `<p class="empty-text">${esc(message || 'The request failed.')}</p>` +
      (retryAction ? `<div class="empty-actions"><button type="button" class="btn" data-action="${retryAction}">${icon('refresh', 15)} Try again</button></div>` : '') +
      '</div></div>'
    );
  }

  function statCard(opts) {
    const o = opts || {};
    const inner =
      '<div class="stat-top">' +
      `<span class="stat-label">${esc(o.label)}</span>` +
      `<span class="stat-icon ${o.tone || ''}">${icon(o.icon || 'file', 15)}</span>` +
      '</div>' +
      `<div class="stat-value">${o.value == null ? '—' : esc(o.value)}</div>` +
      `<div class="stat-foot">${esc(o.foot || '')}</div>`;
    if (o.href) return `<a class="stat-card" href="${esc(o.href)}">${inner}</a>`;
    return `<div class="stat-card">${inner}</div>`;
  }

  function skeletonRows(count) {
    let out = '';
    for (let i = 0; i < (count || 3); i += 1) {
      out +=
        '<div class="row-skeleton">' +
        '<div class="skeleton sk-circle" style="width:30px;height:30px;flex:none"></div>' +
        '<div style="flex:1">' +
        '<div class="skeleton sk-line" style="width:76%"></div>' +
        '<div class="skeleton sk-line" style="width:44%;margin-top:8px;height:9px"></div>' +
        '</div></div>';
    }
    return out;
  }

  function mediaFilename(media) {
    if (!media) return 'media';
    if (media.original_filename) return media.original_filename;
    if (media.filename) return media.filename;
    const url = safeUrl(media.url);
    if (url) {
      const clean = url.split('?')[0].split('/').pop();
      if (clean) return decodeURIComponent(clean);
    }
    return 'media';
  }

  function isImageMedia(media) {
    if (!media) return false;
    if (media.type === 'image') return true;
    if (media.type && media.type !== 'image') return false;
    if (/^image\//i.test(media.mime_type || '')) return true;
    return /\.(png|jpe?g|gif|webp|avif|svg|bmp)(\?|$)/i.test(media.url || '');
  }

  function isVideoMedia(media) {
    if (!media) return false;
    if (media.type === 'video') return true;
    if (/^video\//i.test(media.mime_type || '')) return true;
    return /\.(mp4|mov|webm|m4v)(\?|$)/i.test(media.url || '');
  }

  function mediaThumb(media, contain) {
    const url = safeUrl(media && media.url);
    if (isImageMedia(media) && url) {
      return `<img src="${esc(url)}" alt="${esc((media && media.alt) || '')}" loading="lazy"${contain ? ' style="object-fit:contain"' : ''}>`;
    }
    return icon(isVideoMedia(media) ? 'play' : 'file', 19);
  }

  function mediaTypeLabel(media) {
    if (isImageMedia(media)) return 'Image';
    if (isVideoMedia(media)) return 'Video';
    const mime = (media && media.mime_type) || '';
    if (mime) return mime.split('/')[0];
    return 'File';
  }

  /* ========================================================================
     7. Dashboard
     ======================================================================== */

  function showDashboard() {
    state.dashboard.loading = true;
    state.dashboard.error = '';
    renderDashboardView();
    loadDashboard();
  }

  async function loadDashboard() {
    const reqId = ++state.dashboard.reqId;
    state.dashboard.loading = true;
    state.dashboard.error = '';
    renderDashboardView();
    const [workspaceResult, postsResult] = await Promise.allSettled([
      api('/workspace'),
      api('/posts?limit=100'),
    ]);
    if (reqId !== state.dashboard.reqId) return;
    if (workspaceResult.status === 'fulfilled') {
      applyWorkspacePayload(workspaceResult.value);
    }
    if (postsResult.status === 'fulfilled') {
      state.dashboard.posts = Array.isArray(postsResult.value.data) ? postsResult.value.data : [];
    } else {
      const error = postsResult.reason;
      if (error && error.status === 401) return;
      state.dashboard.error = error && error.message ? error.message : 'Could not load posts.';
    }
    state.dashboard.loading = false;
    if (state.route.name === 'dashboard') renderDashboardView();
  }

  function renderDashboardView() {
    const view = $('#view');
    if (!view) return;
    const actions =
      `<button type="button" class="btn" data-action="refresh-view">${icon('refresh', 15)} Refresh</button>` +
      `<button type="button" class="btn primary" data-action="new-post">${icon('plus', 15)} New post</button>`;
    const header = pageHeader('Dashboard', `Workspace overview · ${state.workspace ? (state.workspace.timezone || 'UTC') : 'UTC'}`, actions);

    if (state.dashboard.loading) {
      view.innerHTML = header + dashboardSkeleton();
      return;
    }

    const posts = state.dashboard.posts;
    const now = Date.now();
    const scheduled = posts.filter((post) => post.status === 'scheduled');
    const upcoming = posts
      .filter((post) => {
        if (post.status !== 'scheduled' || !post.scheduled_at) return false;
        const date = toDate(post.scheduled_at);
        return date && date.getTime() >= now - 60 * 1000;
      })
      .sort((a, b) => new Date(a.scheduled_at).getTime() - new Date(b.scheduled_at).getTime())
      .slice(0, 5);
    const published = posts.filter((post) => post.status === 'published' || post.publish_status === 'published');
    const failed = posts.filter((post) => post.status === 'failed' || post.publish_status === 'failed');
    const activity = posts
      .filter((post) => ['published', 'failed', 'publishing'].includes(post.status) ||
        ['published', 'failed', 'retrying'].includes(post.publish_status))
      .sort((a, b) => {
        const ta = toDate(a.updated_at);
        const tb = toDate(b.updated_at);
        return (tb ? tb.getTime() : 0) - (ta ? ta.getTime() : 0);
      })
      .slice(0, 6);

    const stats =
      '<div class="stat-grid">' +
      statCard({
        label: 'Channels', value: state.stats.channels,
        foot: state.channels.length ? `${new Set(state.channels.map((c) => c.platform)).size} platform${new Set(state.channels.map((c) => c.platform)).size === 1 ? '' : 's'}` : 'none connected',
        icon: 'channels', tone: '', href: '#/channels',
      }) +
      statCard({
        label: 'Posts', value: state.stats.posts, foot: 'all time',
        icon: 'posts', tone: 'gray', href: '#/posts',
      }) +
      statCard({
        label: 'Scheduled', value: scheduled.length, foot: 'waiting in the queue',
        icon: 'clock', tone: 'blue', href: '#/posts?status=scheduled',
      }) +
      statCard({
        label: 'Published', value: published.length, foot: 'in recent posts',
        icon: 'check-circle', tone: 'green', href: '#/posts?status=published',
      }) +
      statCard({
        label: 'Failed', value: failed.length, foot: failed.length ? 'need attention' : 'all clear',
        icon: 'alert', tone: failed.length ? 'red' : 'gray', href: '#/posts?status=failed',
      }) +
      '</div>';

    const onboarding = !state.channels.length
      ? '<div class="onboarding">' +
        `<div class="onboarding-icon">${icon('channels', 22)}</div>` +
        '<div class="onboarding-body">' +
        '<div class="onboarding-title">Connect your first social account</div>' +
        '<div class="onboarding-text">Add credentials for a network, then compose and schedule your first post.</div>' +
        '</div>' +
        '<div class="onboarding-actions">' +
        `<button type="button" class="btn primary" data-action="add-channel">${icon('plus', 15)} Add channel</button>` +
        '</div></div>'
      : '';

    const errorBanner = state.dashboard.error
      ? `<div class="alert error" style="margin-bottom:16px">${icon('alert', 16)}<div>${esc(state.dashboard.error)}</div></div>`
      : '';

    const upcomingPanel =
      '<div class="card">' +
      '<div class="card-head"><div><div class="card-title">' + icon('clock', 16) + ' Upcoming</div>' +
      '<div class="card-sub">Scheduled posts, soonest first</div></div>' +
      `<a class="btn ghost sm" href="#/calendar">Calendar ${icon('arrow-right', 14)}</a></div>` +
      (upcoming.length
        ? upcoming.map(upcomingRow).join('')
        : emptyState({
          compact: true, icon: 'calendar', title: 'No upcoming posts',
          text: 'Schedule something and it will show up here.',
          actions: `<button type="button" class="btn sm" data-action="new-post">${icon('plus', 14)} Compose a post</button>`,
        })) +
      '</div>';

    const activityPanel =
      '<div class="card">' +
      '<div class="card-head"><div><div class="card-title">' + icon('zap', 16) + ' Recent activity</div>' +
      '<div class="card-sub">Latest publishes and failures</div></div>' +
      `<a class="btn ghost sm" href="#/posts">All posts ${icon('arrow-right', 14)}</a></div>` +
      (activity.length
        ? `<div class="activity-list">${activity.map(activityRow).join('')}</div>`
        : emptyState({ compact: true, icon: 'send', title: 'No activity yet', text: 'Published and failed posts appear here.' })) +
      '</div>';

    const channelPanel = state.channels.length
      ? '<div class="card">' +
        '<div class="card-head"><div><div class="card-title">' + icon('channels', 16) + ' Connected channels</div></div>' +
        '<a class="btn ghost sm" href="#/channels">Manage</a></div>' +
        '<div class="channel-strip">' +
        state.channels.slice(0, 6).map((channel) =>
          `<a class="mini-channel" href="#/channels" title="${esc(channelName(channel))}">` +
          `${platformBadge(channel.platform, 'sm')}<span>${esc(channel.username || channelName(channel))}</span>` +
          (channel.disabled ? '<span class="chip red">disabled</span>' : '') +
          '</a>').join('') +
        (state.channels.length > 6 ? `<span class="mini-channel">+${state.channels.length - 6} more</span>` : '') +
        '</div></div>'
      : '';

    view.innerHTML =
      header +
      errorBanner +
      onboarding +
      stats +
      '<div class="dashboard-grid">' +
      '<div class="dashboard-stack">' + upcomingPanel + channelPanel + '</div>' +
      '<div class="dashboard-stack">' + activityPanel + '</div>' +
      '</div>';
  }

  function dashboardSkeleton() {
    return (
      '<div class="stat-grid">' +
      Array.from({ length: 5 }, () =>
        '<div class="stat-card"><div class="skeleton sk-line" style="width:52%"></div>' +
        '<div class="skeleton" style="width:36%;height:28px;margin-top:4px"></div></div>').join('') +
      '</div>' +
      '<div class="dashboard-grid"><div class="card"><div class="card-head">' +
      '<div class="skeleton sk-title" style="width:130px"></div></div>' + skeletonRows(4) +
      '</div><div class="card"><div class="card-head">' +
      '<div class="skeleton sk-title" style="width:150px"></div></div>' + skeletonRows(4) + '</div></div>'
    );
  }

  function upcomingRow(post) {
    const when = toDate(post.scheduled_at);
    return (
      `<button type="button" class="upcoming-row" data-action="edit-post" data-id="${esc(post.id)}">` +
      platformBadge(post.platform) +
      '<div class="upcoming-main">' +
      `<div class="upcoming-content">${post.content ? esc(post.content) : '<em style="color:var(--muted-2)">Media post</em>'}</div>` +
      '<div class="upcoming-meta">' +
      `<span>${esc(postChannelLabel(post))}</span>` +
      '<span class="post-meta-sep">·</span>' +
      `<span>${esc(statusInfo(post).label)}</span>` +
      '</div></div>' +
      '<div class="upcoming-when">' +
      `<strong>${when ? esc(formatDateShort(when)) : '—'}</strong>` +
      `${when ? esc(formatTime(when)) : ''} · ${esc(when ? relativeTime(when) : '')}` +
      '</div></button>'
    );
  }

  function activityRow(post) {
    const info = statusInfo(post);
    const tone = info.cls === 'published' ? 'ok' : (info.cls === 'failed' ? 'bad' : 'blue');
    const iconName = info.cls === 'published' ? 'check' : (info.cls === 'failed' ? 'alert' : 'refresh');
    const title = post.content
      ? post.content.slice(0, 110)
      : `Media post on ${platformLabel(post.platform)}`;
    return (
      '<div class="activity-row">' +
      `<div class="activity-icon ${tone}">${icon(iconName, 14)}</div>` +
      '<div class="activity-main">' +
      `<div class="activity-text">${esc(title)}</div>` +
      '<div class="activity-meta">' +
      platformBadge(post.platform, 'sm') +
      `<span>${esc(postChannelLabel(post))}</span>` +
      '<span class="post-meta-sep">·</span>' +
      `<span>${esc(relativeTime(post.updated_at || post.published_at || post.created_at))}</span>` +
      '</div></div></div>'
    );
  }

  /* ========================================================================
     8. Calendar
     ======================================================================== */

  function showCalendar() {
    state.calendar.loading = true;
    state.calendar.error = '';
    renderCalendarView();
    loadCalendar();
  }

  async function loadCalendar() {
    const reqId = ++state.calendar.reqId;
    state.calendar.loading = true;
    state.calendar.error = '';
    renderCalendarView();
    try {
      let items = [];
      let offset = 0;
      let total = 0;
      let guard = 0;
      do {
        const page = await api(`/posts?limit=200&offset=${offset}`);
        const data = Array.isArray(page.data) ? page.data : [];
        items = items.concat(data);
        const meta = page.meta || {};
        total = Number(meta.total) || items.length;
        offset += data.length;
        guard += 1;
        if (!data.length) break;
      } while (offset < total && items.length < CALENDAR_FETCH_MAX && guard < 10);
      if (reqId !== state.calendar.reqId) return;
      state.calendar.items = items;
      state.calendar.truncated = items.length < total;
      state.calendar.loading = false;
      state.calendar.error = '';
    } catch (error) {
      if (reqId !== state.calendar.reqId) return;
      if (error.status === 401) return;
      state.calendar.loading = false;
      state.calendar.error = error.message || 'Could not load the calendar.';
    }
    if (state.route.name === 'calendar') renderCalendarView();
  }

  function calendarByDay() {
    const byDay = {};
    state.calendar.items.forEach((post) => {
      if (!post.scheduled_at) return;
      const date = toDate(post.scheduled_at);
      if (!date) return;
      const key = dateKey(date);
      if (!byDay[key]) byDay[key] = [];
      byDay[key].push(post);
    });
    Object.keys(byDay).forEach((key) => {
      byDay[key].sort((a, b) => {
        const ta = toDate(a.scheduled_at);
        const tb = toDate(b.scheduled_at);
        return (ta ? ta.getTime() : 0) - (tb ? tb.getTime() : 0);
      });
    });
    return byDay;
  }

  function renderCalendarView() {
    const view = $('#view');
    if (!view) return;
    const actions =
      `<button type="button" class="btn" data-action="refresh-calendar">${icon('refresh', 15)} Refresh</button>` +
      `<button type="button" class="btn primary" data-action="new-post">${icon('plus', 15)} New post</button>`;
    const header = pageHeader('Calendar', 'A month at a glance. Click a day to compose.', actions);

    if (state.calendar.loading) {
      view.innerHTML =
        header +
        '<div class="card"><div class="calendar-toolbar"><div class="skeleton sk-title" style="width:170px"></div></div>' +
        '<div class="calendar-loading"><span class="spinner dark"></span> Loading the calendar…</div></div>';
      return;
    }

    if (state.calendar.error) {
      view.innerHTML = header + errorState(state.calendar.error, 'refresh-calendar');
      return;
    }

    const cursor = state.calendar.cursor;
    const year = cursor.getFullYear();
    const month = cursor.getMonth();
    const first = new Date(year, month, 1);
    const gridStart = new Date(year, month, 1 - first.getDay());
    const today = dateKey(new Date());
    const byDay = calendarByDay();
    const monthPosts = state.calendar.items.filter((post) => {
      const date = toDate(post.scheduled_at);
      return date && date.getFullYear() === year && date.getMonth() === month;
    });
    const scheduledCount = monthPosts.filter((post) => post.status === 'scheduled').length;

    let cells = '';
    for (let i = 0; i < 42; i += 1) {
      const date = new Date(gridStart.getFullYear(), gridStart.getMonth(), gridStart.getDate() + i);
      const key = dateKey(date);
      const otherMonth = date.getMonth() !== month;
      const posts = byDay[key] || [];
      const maxChips = 3;
      const chips = posts.slice(0, maxChips).map(calendarChip).join('');
      const more = posts.length > maxChips
        ? `<button type="button" class="cal-more" data-action="calendar-more" data-date="${key}">+${posts.length - maxChips} more</button>`
        : '';
      const label = `${formatDayKey(key)}${posts.length ? `, ${plural(posts.length, 'post')}` : ''}`;
      cells +=
        `<div class="cal-cell${otherMonth ? ' other-month' : ''}${key === today ? ' today' : ''}" ` +
        `data-action="calendar-day" data-date="${key}" role="gridcell" aria-label="${esc(label)}" title="${esc(label)}">` +
        '<div class="cal-cell-head">' +
        `<span class="cal-daynum">${date.getDate()}</span>` +
        `<button type="button" class="cal-add" data-action="calendar-day" data-date="${key}" aria-label="New post on ${esc(formatDayKey(key))}">${icon('plus', 13)}</button>` +
        '</div>' +
        `<div class="cal-posts">${chips}${more}</div>` +
        '</div>';
    }

    const toolbar =
      '<div class="calendar-toolbar">' +
      `<div class="month-title">${esc(MONTH_FMT.format(cursor))}</div>` +
      '<div class="month-nav">' +
      `<button type="button" class="icon-btn" data-action="calendar-prev" aria-label="Previous month">${icon('chevron-left', 16)}</button>` +
      '<button type="button" class="btn ghost sm" data-action="calendar-today">Today</button>' +
      `<button type="button" class="icon-btn" data-action="calendar-next" aria-label="Next month">${icon('chevron-right', 16)}</button>` +
      '</div>' +
      '<div class="calendar-toolbar-spacer"></div>' +
      `<div class="calendar-summary">${icon('calendar', 14)}<span><strong>${monthPosts.length}</strong> in ${esc(MONTH_FMT.format(cursor))} · <strong>${scheduledCount}</strong> scheduled</span></div>` +
      '</div>';

    view.innerHTML =
      header +
      '<div class="card calendar-card">' +
      toolbar +
      (state.calendar.truncated
        ? `<div class="notice-line" style="margin:0;border-radius:0;border-left:0;border-right:0">${icon('info', 14)} Showing the first ${state.calendar.items.length} posts. Use Posts for the complete history.</div>`
        : '') +
      '<div class="calendar-scroll">' +
      '<div class="calendar-grid" role="grid" aria-label="Post calendar">' +
      WEEKDAY_NAMES.map((name) => `<div class="cal-weekday" role="columnheader">${esc(name)}</div>`).join('') +
      cells +
      '</div></div>' +
      '<div class="calendar-legend">' +
      '<span class="legend-item"><span class="legend-swatch draft"></span>Draft</span>' +
      '<span class="legend-item"><span class="legend-swatch scheduled"></span>Scheduled</span>' +
      '<span class="legend-item"><span class="legend-swatch published"></span>Published</span>' +
      '<span class="legend-item"><span class="legend-swatch failed"></span>Failed</span>' +
      `<span style="margin-left:auto">${esc(state.calendar.truncated ? 'Partial month view' : 'Times shown in your local timezone')}</span>` +
      '</div></div>';
  }

  function calendarChip(post) {
    const info = statusInfo(post);
    const infoPlatform = platformInfo(post.platform);
    const when = toDate(post.scheduled_at);
    const text = post.content
      ? post.content.replace(/\s+/g, ' ').slice(0, 42)
      : `${mediaTypeLabel((post.media || [])[0] || {})} post`;
    return (
      `<button type="button" class="cal-post status-${info.cls}" data-action="edit-post" data-id="${esc(post.id)}" ` +
      `title="${esc((post.content || 'Media post').slice(0, 140))}">` +
      `<span class="cal-dot" style="background:${infoPlatform.color}"></span>` +
      `<span class="cal-time">${when ? esc(formatTime(when)) : ''}</span>` +
      `<span class="cal-text">${esc(text)}</span>` +
      '</button>'
    );
  }

  function changeCalendarMonth(delta) {
    state.calendar.cursor = addMonths(state.calendar.cursor, delta);
    renderCalendarView();
  }

  function calendarToday() {
    state.calendar.cursor = startOfMonth(new Date());
    renderCalendarView();
  }

  function openDayModal(key) {
    const posts = state.calendar.items
      .filter((post) => post.scheduled_at && dateKey(toDate(post.scheduled_at)) === key)
      .sort((a, b) => {
        const ta = toDate(a.scheduled_at);
        const tb = toDate(b.scheduled_at);
        return (ta ? ta.getTime() : 0) - (tb ? tb.getTime() : 0);
      });
    state.dayModal = { date: key, posts };
    renderModal();
  }

  function closeDayModal() {
    state.dayModal = null;
    renderModal();
  }

  /* ========================================================================
     9. Posts
     ======================================================================== */

  function showPosts(params) {
    const p = state.posts;
    const query = params || {};
    if (Object.prototype.hasOwnProperty.call(query, 'status')) p.filters.status = query.status || '';
    if (Object.prototype.hasOwnProperty.call(query, 'channel_id')) p.filters.channel_id = query.channel_id || '';
    if (Object.prototype.hasOwnProperty.call(query, 'q')) p.filters.search = query.q || '';
    p.items = [];
    p.total = 0;
    p.offset = 0;
    p.hasMore = false;
    p.loading = true;
    p.error = '';
    renderPostsView();
    loadPosts({ reset: true });
  }

  function postMatchesListFilters(post) {
    const filters = state.posts.filters;
    if (filters.status && post.status !== filters.status) return false;
    if (filters.channel_id && (post.channel_id || '') !== filters.channel_id) return false;
    return true;
  }

  async function loadPosts(opts) {
    const p = state.posts;
    const reset = Boolean(opts && opts.reset);
    if (reset) {
      p.items = [];
      p.offset = 0;
      p.total = 0;
      p.hasMore = false;
    }
    if (p.loading && !reset) return;
    const reqId = ++p.reqId;
    const startOffset = reset ? 0 : p.offset;
    p.loading = true;
    p.error = '';
    renderPostsResults();

    const params = new URLSearchParams();
    params.set('limit', String(PAGE_SIZE));
    params.set('offset', String(startOffset));
    if (p.filters.status) params.set('status', p.filters.status);
    if (p.filters.channel_id) params.set('channel_id', p.filters.channel_id);

    try {
      const payload = await api(`/posts?${params.toString()}`);
      if (reqId !== p.reqId) return;
      const items = Array.isArray(payload.data) ? payload.data : [];
      const serverCount = items.length;
      // The server orders by scheduled_at, so a just-saved draft or "now"
      // post can land outside the first page. Pin it so the composer result
      // is visible immediately; it is deduplicated once the server returns it.
      const pinned = p.pinned;
      if (reset && pinned && postMatchesListFilters(pinned) &&
        !items.some((item) => item.id === pinned.id)) {
        items.unshift(pinned);
      }
      if (reset) {
        p.items = items;
      } else {
        const seen = new Set(p.items.map((item) => item.id));
        p.items = p.items.concat(items.filter((item) => !seen.has(item.id)));
      }
      p.total = Number(payload.meta && payload.meta.total) || p.items.length;
      p.offset = startOffset + serverCount;
      p.hasMore = p.items.length < p.total && serverCount > 0;
      p.loading = false;
      p.error = '';
    } catch (error) {
      if (reqId !== p.reqId) return;
      if (error.status === 401) return;
      p.loading = false;
      p.error = error.message || 'Could not load posts.';
    }
    if (state.route.name === 'posts') renderPostsResults();
  }

  function renderPostsView() {
    const view = $('#view');
    if (!view) return;
    const p = state.posts;
    const statusOptions = [
      ['', 'All statuses'],
      ['draft', 'Draft'],
      ['scheduled', 'Scheduled'],
      ['publishing', 'Publishing'],
      ['published', 'Published'],
      ['failed', 'Failed'],
    ].map(([value, label]) =>
      `<option value="${value}"${p.filters.status === value ? ' selected' : ''}>${label}</option>`).join('');

    const channelOptions =
      '<option value="">All channels</option>' +
      state.channels.map((channel) =>
        `<option value="${esc(channel.id)}"${p.filters.channel_id === channel.id ? ' selected' : ''}>` +
        `${esc(platformLabel(channel.platform))} · ${esc(channelHandle(channel) || channelName(channel))}` +
        '</option>').join('');

    const actions =
      `<button type="button" class="btn" data-action="refresh-view">${icon('refresh', 15)} Refresh</button>` +
      `<button type="button" class="btn primary" data-action="new-post">${icon('plus', 15)} New post</button>`;

    view.innerHTML =
      pageHeader('Posts', 'Drafts, scheduled posts and the publish history.', actions) +
      '<div class="filter-bar card">' +
      `<div class="filter-group">${icon('filter', 15)}<select class="select" id="posts-status" aria-label="Filter by status">${statusOptions}</select></div>` +
      `<div class="filter-group"><select class="select" id="posts-channel" aria-label="Filter by channel">${channelOptions}</select></div>` +
      '<div class="search-box">' +
      `${icon('search', 15)}<input class="input" id="posts-search" type="search" placeholder="Search loaded posts…" value="${esc(p.filters.search)}" aria-label="Search posts">` +
      '</div>' +
      '<div class="filter-spacer"></div>' +
      '<button type="button" class="btn ghost sm" data-action="clear-post-filters">Reset</button>' +
      '</div>' +
      '<div id="posts-results"></div>';

    renderPostsResults();
  }

  function filteredPosts() {
    const p = state.posts;
    const search = p.filters.search.trim().toLowerCase();
    if (!search) return p.items;
    return p.items.filter((post) => {
      const haystack = [
        post.content,
        post.platform,
        post.platform_name,
        post.platform_username,
        postChannelLabel(post),
        statusInfo(post).label,
      ].filter(Boolean).join(' ').toLowerCase();
      return haystack.includes(search);
    });
  }

  function renderPostsResults() {
    const host = $('#posts-results');
    if (!host) return;
    const p = state.posts;
    const filtered = filteredPosts();
    const hasFilters = Boolean(p.filters.status || p.filters.channel_id || p.filters.search.trim());

    if (p.loading && !p.items.length) {
      host.innerHTML =
        '<div class="card list-card"><div class="list-head"><div class="list-head-title">Loading posts</div>' +
        '<span class="spinner dark sm"></span></div>' + skeletonRows(5) + '</div>';
      return;
    }

    if (p.error && !p.items.length) {
      host.innerHTML = errorState(p.error, 'refresh-view');
      return;
    }

    if (!p.items.length) {
      let title = 'No posts yet';
      let text = 'Compose a post, save it as a draft, or drop it on the calendar.';
      let actions = `<button type="button" class="btn primary" data-action="new-post">${icon('plus', 15)} New post</button>`;
      if (hasFilters) {
        title = 'No posts match these filters';
        text = 'Try a different status or channel, or reset the filters.';
        actions = '<button type="button" class="btn" data-action="clear-post-filters">Reset filters</button>';
      }
      host.innerHTML = '<div class="card">' + emptyState({ icon: 'inbox', title, text, actions }) + '</div>';
      return;
    }

    const rows = filtered.map(postRow).join('');
    const emptySearch = !filtered.length
      ? emptyState({
        compact: true, icon: 'search', title: 'No loaded posts match',
        text: p.hasMore ? 'Load more posts to search a wider history.' : 'Try a different search term.',
        actions: p.hasMore
          ? `<button type="button" class="btn sm" data-action="load-more-posts">${icon('chevron-down', 14)} Load more</button>`
          : '',
      })
      : '';

    const shownLabel = p.filters.search.trim()
      ? `${filtered.length} matching · ${p.items.length} of ${p.total} loaded`
      : `${p.items.length} of ${p.total} posts`;

    host.innerHTML =
      '<div class="card list-card">' +
      '<div class="list-head"><div class="list-head-title">' +
      `${icon('posts', 14)} Post library</div>` +
      `<span class="list-head-meta">${esc(shownLabel)}</span></div>` +
      (p.error ? `<div class="alert error" style="margin:12px 16px">${icon('alert', 15)}<div>${esc(p.error)}</div></div>` : '') +
      (emptySearch || rows) +
      (p.hasMore
        ? '<div class="list-foot"><span class="list-foot-text">Showing the newest posts first</span>' +
          `<button type="button" class="btn sm" data-action="load-more-posts" ${p.loading ? 'disabled' : ''}>` +
          (p.loading ? '<span class="spinner dark sm"></span> Loading…' : `${icon('chevron-down', 14)} Load more`) +
          '</button></div>'
        : '<div class="list-foot"><span class="list-foot-text">End of the list</span>' +
          `<button type="button" class="btn ghost sm" data-action="refresh-view">${icon('refresh', 13)} Refresh</button></div>`) +
      '</div>';
  }

  function postRow(post) {
    const info = statusInfo(post);
    const canEdit = post.status !== 'published' && post.status !== 'publishing' &&
      post.publish_status !== 'published' && post.publish_status !== 'publishing';
    const canPublish = post.status !== 'published' && post.publish_status !== 'published' &&
      post.status !== 'publishing' && post.publish_status !== 'publishing';
    const canDelete = post.status !== 'publishing' && post.publish_status !== 'publishing';
    const mediaCount = Array.isArray(post.media) ? post.media.length : 0;
    const scheduled = toDate(post.scheduled_at);
    const platformUrl = safeUrl(post.platform_url);

    const meta = [];
    meta.push(`<span class="post-meta-item">${esc(postChannelLabel(post))}</span>`);
    if (scheduled) {
      meta.push(`<span class="post-meta-item">${icon('clock', 12)}<span title="${esc(formatFullDate(scheduled))}">${esc(formatDateTime(scheduled))}</span></span>`);
    } else {
      meta.push(`<span class="post-meta-item">${icon('calendar', 12)}<span>Draft created ${esc(formatDate(post.created_at))}</span></span>`);
    }
    if (mediaCount) {
      meta.push(`<span class="post-meta-item">${icon('media', 12)}<span>${mediaCount}</span></span>`);
    }
    if (post.created_via) {
      meta.push(`<span class="post-meta-item">via ${esc(titleCase(post.created_via))}</span>`);
    }

    return (
      `<div class="post-row" data-post-id="${esc(post.id)}">` +
      `<div class="post-platform">${platformBadge(post.platform)}</div>` +
      '<div class="post-main">' +
      `<div class="post-content${post.content ? '' : ' empty-text'}">${post.content ? esc(post.content) : 'Media post'}</div>` +
      `<div class="post-meta">${meta.join('<span class="post-meta-sep">·</span>')}` +
      (platformUrl ? `<span class="post-meta-sep">·</span><a class="post-platform-link" href="${esc(platformUrl)}" target="_blank" rel="noopener noreferrer">${icon('external', 11)} View on platform</a>` : '') +
      '</div>' +
      (post.error_message
        ? `<div class="post-error">${icon('alert', 12)}<span>${esc(post.error_message)}</span></div>`
        : '') +
      '</div>' +
      '<div class="post-side">' +
      '<div class="post-status">' +
      statusBadge(post) +
      (post.publish_status && post.publish_status !== post.status
        ? `<span class="post-status-note">${esc(String(post.publish_status).replace(/_/g, ' '))}${post.attempts ? ` · attempt ${post.attempts}/${post.max_attempts || '?'}` : ''}</span>`
        : '') +
      '</div>' +
      '<div class="post-actions">' +
      (canEdit
        ? `<button type="button" class="icon-btn" data-action="edit-post" data-id="${esc(post.id)}" title="Edit post" aria-label="Edit post">${icon('edit', 15)}</button>`
        : '') +
      (canPublish
        ? `<button type="button" class="icon-btn" data-action="${post.status === 'failed' || post.publish_status === 'failed' ? 'retry-post' : 'publish-post'}" data-id="${esc(post.id)}" title="${post.status === 'failed' || post.publish_status === 'failed' ? 'Retry publishing' : 'Publish now'}" aria-label="${post.status === 'failed' || post.publish_status === 'failed' ? 'Retry publishing' : 'Publish now'}">${icon(post.status === 'failed' || post.publish_status === 'failed' ? 'refresh' : 'zap', 15)}</button>`
        : '') +
      (canDelete
        ? `<button type="button" class="icon-btn danger" data-action="delete-post" data-id="${esc(post.id)}" title="Delete post" aria-label="Delete post">${icon('trash', 15)}</button>`
        : '') +
      '</div></div></div>'
    );
  }

  function clearPostFilters() {
    const p = state.posts;
    p.filters = { status: '', channel_id: '', search: '' };
    renderPostsView();
    loadPosts({ reset: true });
  }

  async function deletePost(id) {
    const post = state.posts.items.find((item) => item.id === id) ||
      state.dashboard.posts.find((item) => item.id === id);
    const ok = await confirmAction({
      title: 'Delete this post?',
      message: post && post.content ? `“${post.content.slice(0, 110)}” will be permanently removed.` : 'This post will be permanently removed.',
      confirmLabel: 'Delete post',
      danger: true,
    });
    if (!ok) return;
    try {
      await api(`/posts/${escPath(id)}`, { method: 'DELETE' });
      if (state.posts.pinned && state.posts.pinned.id === id) state.posts.pinned = null;
      toast('Post deleted.', 'success');
      refreshCurrentView();
    } catch (error) {
      if (error.status === 401) return;
      toast(error.message, 'error');
    }
  }

  async function publishPost(id, retry) {
    const post = state.posts.items.find((item) => item.id === id) ||
      state.dashboard.posts.find((item) => item.id === id);
    const isRetry = Boolean(retry) || (post && (post.status === 'failed' || post.publish_status === 'failed'));
    const ok = await confirmAction({
      title: isRetry ? 'Retry publishing?' : 'Publish now?',
      message: isRetry
        ? 'The post will be queued again and the worker will retry the network request.'
        : 'The post will be queued immediately. The server publishes it in the background.',
      confirmLabel: isRetry ? 'Retry now' : 'Publish now',
      danger: false,
    });
    if (!ok) return;
    try {
      await api(`/posts/${escPath(id)}/${isRetry ? 'retry' : 'publish'}`, { method: 'POST' });
      toast(isRetry ? 'Post queued for a retry.' : 'Post queued for publishing.', 'success');
      refreshCurrentView();
    } catch (error) {
      if (error.status === 401) return;
      toast(error.message, 'error');
    }
  }

  function escPath(value) {
    return encodeURIComponent(String(value || ''));
  }

  /* ========================================================================
     10. Composer
     ======================================================================== */

  function defaultComposerDate() {
    return dateKey(new Date());
  }

  function openComposer(opts) {
    const options = opts || {};
    const available = state.channels.filter((channel) => !channel.disabled);
    if (!available.length) {
      toast('Connect a channel before composing a post.', 'warn');
      location.hash = '#/channels';
      return;
    }
    const post = options.post || null;
    if (post && (post.status === 'published' || post.status === 'publishing' ||
      post.publish_status === 'published' || post.publish_status === 'publishing')) {
      toast('This post can’t be edited anymore.', 'warn');
      return;
    }

    const initialChannel = post
      ? (channelById(post.channel_id) || available[0])
      : available[0];
    const platform = post ? post.platform : initialChannel.platform;
    const when = post && post.scheduled_at ? toDate(post.scheduled_at) : null;
    const mode = post
      ? (post.status === 'draft' ? 'draft' : 'schedule')
      : (options.date ? 'schedule' : 'draft');
    const content = post ? (post.content || '') : '';
    const media = post && Array.isArray(post.media)
      ? post.media.map((item) => ({ ...item, alt: item.alt || '' }))
      : [];

    state.returnFocus = document.activeElement;
    state.composer = {
      editing: Boolean(post),
      id: post ? post.id : null,
      channelId: post && post.channel_id ? post.channel_id : initialChannel.id,
      platform: platform || initialChannel.platform,
      content,
      mode,
      date: when ? dateKey(when) : (options.date || defaultComposerDate()),
      time: when ? timeValue(when) : (options.date ? '09:00' : nextHourTime()),
      media,
      contentType: post ? (post.content_type || '') : '',
      meta: post ? post.meta : null,
      pickerOpen: false,
      saving: false,
      uploading: false,
      uploadProgress: 0,
      uploadError: '',
      error: '',
      errorField: '',
      snapshot: '',
    };
    state.composer.snapshot = composerSnapshot(state.composer);
    renderModal();
    ensureMediaForComposer();
    setTimeout(() => {
      const input = $('#composer-content');
      if (input) input.focus();
    }, 30);
  }

  function composerSnapshot(composer) {
    return JSON.stringify({
      content: composer.content,
      mode: composer.mode,
      date: composer.date,
      time: composer.time,
      channelId: composer.channelId,
      contentType: composer.contentType,
      media: composer.media.map((item) => [item.url, item.alt || '']),
    });
  }

  function composerIsDirty(composer) {
    return composerSnapshot(composer) !== composer.snapshot;
  }

  function closeComposer() {
    state.composer = null;
    renderModal();
    restoreFocus();
  }

  function requestCloseComposer() {
    const composer = state.composer;
    if (!composer) return;
    if (composer.saving) {
      toast('Saving the post — one moment.', 'info');
      return;
    }
    if (composerIsDirty(composer)) {
      confirmAction({
        title: 'Discard this post?',
        message: 'Your changes haven’t been saved and will be lost.',
        confirmLabel: 'Discard',
        danger: true,
      }).then((confirmed) => {
        if (confirmed) closeComposer();
      });
      return;
    }
    closeComposer();
  }

  function composerHTML() {
    const composer = state.composer;
    if (!composer) return '';
    const channels = state.channels.filter((channel) =>
      !channel.disabled || channel.id === composer.channelId);
    const channel = channelById(composer.channelId) || channels[0] || null;
    const spec = platformSpec(composer.platform || (channel && channel.platform));
    const max = Number(spec.max_content_length) || 0;
    const count = runeCount(composer.content);
    const over = max > 0 && count > max;
    const maxMedia = Number(spec.max_images) || 0;
    const selectedLimit = maxMedia > 0 ? `Up to ${maxMedia} items for ${spec.label}` : 'No media count limit reported';

    const channelOptions = channels.length
      ? groupChannelOptions(channels, composer.channelId)
      : '<option value="">No channels available</option>';

    const modeSegments =
      '<div class="segmented" role="group" aria-label="Post mode">' +
      ['draft', 'schedule', 'now'].map((mode) => {
        const labels = { draft: 'Draft', schedule: 'Schedule', now: 'Publish now' };
        return `<button type="button" class="segment${composer.mode === mode ? ' active' : ''}" data-action="composer-mode" data-mode="${mode}">${labels[mode]}</button>`;
      }).join('') +
      '</div>';

    const scheduleHidden = composer.mode !== 'schedule';
    const errors = composer.error
      ? `<div class="form-alert" role="alert" id="composer-error">${icon('alert', 15)}<span>${esc(composer.error)}</span></div>`
      : '<div id="composer-error"></div>';

    const uploadStatus = composer.uploading || composer.uploadError
      ? '<div class="upload-status" id="composer-upload-status">' +
        (composer.uploading
          ? `<div class="progress"><div class="progress-bar" id="composer-upload-bar" style="width:${composer.uploadProgress}%"></div></div>` +
            `<div class="progress-meta"><span>Uploading media…</span><span id="composer-upload-percent">${composer.uploadProgress}%</span></div>`
          : `<div class="form-alert" role="alert">${icon('alert', 14)}<span>${esc(composer.uploadError)}</span></div>`) +
        '</div>'
      : '<div class="upload-status" id="composer-upload-status"></div>';

    const footNote = composer.mode === 'now'
      ? 'Queued immediately. The worker publishes in the background.'
      : composer.mode === 'schedule'
        ? 'Times use your local timezone. Past times are rejected by the server.'
        : 'Drafts are private until you schedule or publish.';

    return (
      '<div class="modal-layer" data-action="modal-backdrop">' +
      '<div class="modal wide" role="dialog" aria-modal="true" aria-labelledby="composer-title">' +
      '<form id="composer-form" novalidate>' +
      '<header class="modal-head">' +
      '<div class="modal-head-main">' +
      `<h2 class="modal-title" id="composer-title">${composer.editing ? 'Edit post' : 'New post'}</h2>` +
      `<p class="modal-sub">${composer.editing ? 'Update the content, media or schedule.' : 'One post targets one channel. Duplicate it if you need more.'}</p>` +
      '</div>' +
      `<button type="button" class="icon-btn" data-action="composer-close" aria-label="Close composer">${icon('x', 18)}</button>` +
      '</header>' +
      '<div class="modal-body">' +
      errors +
      '<div class="field">' +
      '<div class="label-row"><label for="composer-channel">Channel</label>' +
      `<span class="hint">${composer.editing ? 'Channel can’t be changed' : 'Choose a connected account'}</span></div>` +
      `<select class="select" id="composer-channel" data-composer="channel" ${composer.editing ? 'disabled' : ''}>${channelOptions}</select>` +
      `<div class="hint" id="composer-channel-hint">${esc(spec.label)}${channel ? ` · ${esc(channelHandle(channel) || channelName(channel))}` : ''}</div>` +
      '</div>' +
      '<div class="field">' +
      '<div class="label-row"><label for="composer-content">Content</label>' +
      `<span class="char-count${over ? ' over' : (max > 0 && count > max * 0.9 ? ' warn' : '')}" id="composer-counter">${count}${max ? ` / ${max}` : ''}</span></div>` +
      `<textarea class="textarea composer-content${composer.errorField === 'content' ? ' invalid' : ''}" id="composer-content" data-composer="content" ` +
      `placeholder="What do you want to share?">${esc(composer.content)}</textarea>` +
      '<div class="char-meter"><div class="char-meter-bar" id="composer-meter" style="width:' + (max > 0 ? Math.min(100, (count / max) * 100) : 0) + '%"></div></div>' +
      '<div class="hint" id="composer-hint">' + composerHintHTML(spec, count, composer.media.length) + '</div>' +
      '</div>' +
      '<div class="field">' +
      '<span class="label">Mode</span>' +
      modeSegments +
      '</div>' +
      `<div class="schedule-fields field-row${scheduleHidden ? ' hidden' : ''}" id="composer-schedule">` +
      '<div class="field"><label for="composer-date">Date</label>' +
      `<input class="input${composer.errorField === 'scheduled_at' ? ' invalid' : ''}" id="composer-date" type="date" data-composer="date" value="${esc(composer.date)}" ${scheduleHidden ? 'disabled' : ''}></div>` +
      '<div class="field"><label for="composer-time">Time</label>' +
      `<input class="input${composer.errorField === 'scheduled_at' ? ' invalid' : ''}" id="composer-time" type="time" data-composer="time" value="${esc(composer.time)}" ${scheduleHidden ? 'disabled' : ''}></div>` +
      '<p class="hint">Times use your local timezone. Scheduling in the past is rejected by the server.</p>' +
      '</div>' +
      '<div class="field">' +
      '<div class="label-row"><span class="label">Media</span>' +
      `<span class="hint media-limit" id="composer-media-limit">${esc(selectedLimit)}</span></div>` +
      `<div class="selected-media" id="composer-selected">${selectedMediaHTML(composer)}</div>` +
      '<div class="media-actions">' +
      `<button type="button" class="btn sm" id="composer-toggle-picker" data-action="composer-toggle-picker">${icon('media', 14)} ${composer.pickerOpen ? 'Hide library' : 'Add from library'}</button>` +
      `<button type="button" class="btn sm" data-action="composer-upload-browse">${icon('upload', 14)} Upload new</button>` +
      '<input type="file" id="composer-file" accept="image/*,video/*" hidden>' +
      '</div>' +
      '<div id="composer-picker">' + (composer.pickerOpen ? composerPickerHTML() : '') + '</div>' +
      uploadStatus +
      '</div>' +
      '<details class="advanced"' + (composer.contentType ? ' open' : '') + '>' +
      '<summary>Advanced</summary>' +
      '<div class="advanced-body">' +
      '<div class="field"><label for="composer-content-type">Content type</label>' +
      `<input class="input" id="composer-content-type" data-composer="content_type" placeholder="e.g. x_post" value="${esc(composer.contentType)}"></div>` +
      '<p class="hint" style="margin-top:6px">Optional platform hint. Leave blank to use the channel default.</p>' +
      '</div></details>' +
      '</div>' +
      '<footer class="modal-foot">' +
      `<span class="modal-foot-note" id="composer-foot-note">${esc(footNote)}</span>` +
      '<div class="modal-foot-actions">' +
      '<button type="button" class="btn" data-action="composer-close">Cancel</button>' +
      `<button type="submit" class="btn primary" id="composer-save" ${composer.saving ? 'disabled' : ''}>` +
      (composer.saving
        ? '<span class="spinner"></span> Saving…'
        : `${icon(composer.editing ? 'check' : 'send', 15)} ${composer.editing ? 'Save changes' : 'Save post'}`) +
      '</button>' +
      '</div></footer>' +
      '</form></div></div>'
    );
  }

  function groupChannelOptions(channels, selectedId) {
    const groups = new Map();
    channels.forEach((channel) => {
      if (!groups.has(channel.platform)) groups.set(channel.platform, []);
      groups.get(channel.platform).push(channel);
    });
    return Array.from(groups.entries()).map(([platform, list]) =>
      `<optgroup label="${esc(platformLabel(platform))}">` +
      list.map((channel) =>
        `<option value="${esc(channel.id)}"${channel.id === selectedId ? ' selected' : ''}>` +
        `${esc(channelHandle(channel) || channelName(channel))}${channel.display_name && channel.username ? ` — ${esc(channel.display_name)}` : ''}${channel.disabled ? ' (disabled)' : ''}` +
        '</option>').join('') +
      '</optgroup>').join('');
  }

  function composerHintHTML(spec, count, mediaCount) {
    const bits = [];
    if (spec.requires_content) bits.push(`${spec.label} requires text.`);
    if (spec.max_content_length) {
      const left = spec.max_content_length - count;
      bits.push(left >= 0 ? `${left} characters left` : `${Math.abs(left)} over the limit`);
    }
    if (spec.max_images === 0) bits.push('Text-only platform.');
    else if (mediaCount > spec.max_images) bits.push(`Too many media items (max ${spec.max_images}).`);
    else if (spec.max_images) bits.push(`Up to ${spec.max_images} media items.`);
    return bits.map(esc).join(' · ');
  }

  function selectedMediaHTML(composer) {
    if (!composer.media.length) {
      return '<p class="hint" style="margin:0">No media attached. Text-only posts are supported when the platform allows it.</p>';
    }
    return composer.media.map((media, index) =>
      '<div class="selected-item">' +
      `<div class="selected-thumb">${mediaThumb(media, true)}</div>` +
      '<div class="selected-body">' +
      `<div class="selected-name">${esc(mediaFilename(media))}</div>` +
      `<input class="input" type="text" data-media-alt="${index}" value="${esc(media.alt || '')}" placeholder="Alt text for accessibility" aria-label="Alt text for ${esc(mediaFilename(media))}">` +
      '</div>' +
      `<button type="button" class="icon-btn danger" data-action="composer-remove-media" data-index="${index}" aria-label="Remove ${esc(mediaFilename(media))}">${icon('x', 15)}</button>` +
      '</div>').join('');
  }

  function composerPickerHTML() {
    const composer = state.composer;
    if (!composer) return '';
    if (state.media.loading) {
      return '<div class="picker-panel"><div class="picker-head"><span>Media library</span></div>' +
        '<div class="picker-empty"><span class="spinner dark sm"></span> Loading media…</div></div>';
    }
    if (state.media.unsupported) {
      return '<div class="picker-panel"><div class="picker-head"><span>Media library</span></div>' +
        '<div class="picker-empty">The media library is not available on this server. You can still post text or use media URLs through the API.</div></div>';
    }
    if (!state.media.items.length) {
      return '<div class="picker-panel"><div class="picker-head"><span>Media library</span></div>' +
        `<div class="picker-empty">No uploaded media yet. <button type="button" class="btn ghost sm" data-action="composer-upload-browse">Upload a file</button></div></div>`;
    }
    const grid = state.media.items.map((media, index) => {
      const selected = composer.media.some((item) => item.url && item.url === media.url);
      return '<button type="button" class="picker-item' + (selected ? ' selected' : '') + '" ' +
        `data-action="composer-pick-media" data-index="${index}" aria-pressed="${selected}" ` +
        `title="${esc(mediaFilename(media))}">` +
        (isImageMedia(media) && safeUrl(media.url)
          ? `<img src="${esc(safeUrl(media.url))}" alt="${esc(media.alt || '')}" loading="lazy">`
          : `<span class="picker-file">${icon(isVideoMedia(media) ? 'play' : 'file', 20)}</span>`) +
        (selected ? `<span class="picker-check">${icon('check', 10)}</span>` : '') +
        '</button>';
    }).join('');
    return '<div class="picker-panel">' +
      `<div class="picker-head"><span>Media library</span><span>${state.media.items.length} item${state.media.items.length === 1 ? '' : 's'}</span></div>` +
      `<div class="picker-grid">${grid}</div>` +
      '<p class="hint" style="margin-top:8px">Image URLs must be publicly reachable for Instagram, Threads and Pinterest.</p>' +
      '</div>';
  }

  async function ensureMediaForComposer() {
    if (state.media.loaded || state.media.loading) return;
    state.media.loading = true;
    refreshComposerMediaSection();
    try {
      const payload = await api('/media?limit=200');
      state.media.items = Array.isArray(payload.data) ? payload.data : [];
      state.media.loaded = true;
      state.media.unsupported = false;
      state.media.error = '';
    } catch (error) {
      if (error.status === 401) return;
      if (error.status === 404 || error.status === 501 || error.status === 503) {
        state.media.unsupported = true;
      } else {
        state.media.error = error.message || 'Could not load the media library.';
      }
    } finally {
      state.media.loading = false;
      refreshComposerMediaSection();
    }
  }

  function refreshComposerMediaSection() {
    if (!state.composer) return;
    const picker = $('#composer-picker');
    if (picker && state.composer.pickerOpen) picker.innerHTML = composerPickerHTML();
    const selected = $('#composer-selected');
    if (selected) selected.innerHTML = selectedMediaHTML(state.composer);
    const limit = $('#composer-media-limit');
    if (limit) {
      const spec = platformSpec(state.composer.platform);
      limit.textContent = spec.max_images > 0
        ? `Up to ${spec.max_images} items for ${spec.label}`
        : 'No media count limit reported';
    }
  }

  function refreshComposerSelection() {
    const composer = state.composer;
    if (!composer) return;
    const selected = $('#composer-selected');
    if (selected) selected.innerHTML = selectedMediaHTML(composer);
    const picker = $('#composer-picker');
    if (picker && composer.pickerOpen) picker.innerHTML = composerPickerHTML();
    updateComposerCounter();
  }

  function updateComposerCounter() {
    const composer = state.composer;
    if (!composer) return;
    const spec = platformSpec(composer.platform);
    const max = Number(spec.max_content_length) || 0;
    const count = runeCount(composer.content);
    const counter = $('#composer-counter');
    if (counter) {
      counter.textContent = `${count}${max ? ` / ${max}` : ''}`;
      counter.classList.toggle('over', max > 0 && count > max);
      counter.classList.toggle('warn', max > 0 && count <= max && count > max * 0.9);
    }
    const meter = $('#composer-meter');
    if (meter) {
      meter.style.width = `${max > 0 ? Math.min(100, (count / max) * 100) : 0}%`;
      meter.classList.toggle('over', max > 0 && count > max);
      meter.classList.toggle('warn', max > 0 && count <= max && count > max * 0.9);
    }
    const hint = $('#composer-hint');
    if (hint) hint.innerHTML = composerHintHTML(spec, count, composer.media.length);
    const channelHint = $('#composer-channel-hint');
    const channel = channelById(composer.channelId);
    if (channelHint) {
      channelHint.textContent = `${spec.label}${channel ? ` · ${channelHandle(channel) || channelName(channel)}` : ''}`;
    }
  }

  function setComposerMode(mode) {
    const composer = state.composer;
    if (!composer) return;
    composer.mode = mode;
    $$('.segment').forEach((segment) => {
      segment.classList.toggle('active', segment.dataset.mode === mode);
    });
    const schedule = $('#composer-schedule');
    if (schedule) {
      schedule.classList.toggle('hidden', mode !== 'schedule');
      $$('input', schedule).forEach((input) => { input.disabled = mode !== 'schedule'; });
    }
    const note = $('#composer-foot-note');
    if (note) {
      note.textContent = mode === 'now'
        ? 'Queued immediately. The worker publishes in the background.'
        : mode === 'schedule'
          ? 'Times use your local timezone. Past times are rejected by the server.'
          : 'Drafts are private until you schedule or publish.';
    }
  }

  function toggleComposerPicker() {
    const composer = state.composer;
    if (!composer) return;
    composer.pickerOpen = !composer.pickerOpen;
    const picker = $('#composer-picker');
    if (picker) picker.innerHTML = composer.pickerOpen ? composerPickerHTML() : '';
    const button = $('#composer-toggle-picker');
    if (button) button.innerHTML = `${icon('media', 14)} ${composer.pickerOpen ? 'Hide library' : 'Add from library'}`;
    if (composer.pickerOpen) ensureMediaForComposer();
  }

  function pickComposerMedia(index) {
    const composer = state.composer;
    if (!composer) return;
    const media = state.media.items[index];
    if (!media) return;
    const existingIndex = composer.media.findIndex((item) => item.url && item.url === media.url);
    if (existingIndex !== -1) {
      composer.media.splice(existingIndex, 1);
    } else {
      const spec = platformSpec(composer.platform);
      if (spec.max_images > 0 && composer.media.length >= spec.max_images) {
        toast(`${spec.label} allows at most ${spec.max_images} media items.`, 'warn');
        return;
      }
      composer.media.push({ ...media, alt: media.alt || '' });
    }
    refreshComposerSelection();
  }

  function removeComposerMedia(index) {
    const composer = state.composer;
    if (!composer) return;
    composer.media.splice(index, 1);
    refreshComposerSelection();
  }

  async function uploadForComposer(file) {
    const composer = state.composer;
    if (!composer || !file || composer.uploading) return;
    composer.uploading = true;
    composer.uploadError = '';
    composer.uploadProgress = 0;
    updateComposerUploadStatus();
    try {
      const asset = await uploadMedia(file, '', (progress) => {
        composer.uploadProgress = progress;
        const bar = $('#composer-upload-bar');
        if (bar) bar.style.width = `${progress}%`;
        const label = $('#composer-upload-percent');
        if (label) label.textContent = `${progress}%`;
      });
      if (!state.composer) return;
      if (asset && asset.id && !state.media.items.some((item) => item.id === asset.id)) {
        state.media.items.unshift(asset);
      }
      state.media.loaded = true;
      state.media.unsupported = false;
      const spec = platformSpec(composer.platform);
      if (spec.max_images > 0 && composer.media.length >= spec.max_images) {
        toast(`Uploaded, but ${spec.label} allows at most ${spec.max_images} media items.`, 'warn');
      } else if (asset) {
        composer.media.push({ ...asset, alt: '' });
      }
      composer.uploading = false;
      composer.uploadProgress = 100;
      toast('Media uploaded.', 'success');
      updateComposerUploadStatus();
      refreshComposerSelection();
    } catch (error) {
      if (!state.composer) return;
      composer.uploading = false;
      if (error.status === 401) return;
      composer.uploadError = error.message || 'Upload failed.';
      updateComposerUploadStatus();
      toast(composer.uploadError, 'error');
    }
  }

  function updateComposerUploadStatus() {
    const composer = state.composer;
    const host = $('#composer-upload-status');
    if (!composer || !host) return;
    if (composer.uploading) {
      host.innerHTML =
        `<div class="progress"><div class="progress-bar" id="composer-upload-bar" style="width:${composer.uploadProgress}%"></div></div>` +
        `<div class="progress-meta"><span>Uploading media…</span><span id="composer-upload-percent">${composer.uploadProgress}%</span></div>`;
    } else if (composer.uploadError) {
      host.innerHTML = `<div class="form-alert" role="alert">${icon('alert', 14)}<span>${esc(composer.uploadError)}</span></div>`;
    } else {
      host.innerHTML = '';
    }
  }

  function focusComposerField(field) {
    const map = {
      content: '#composer-content',
      channel_id: '#composer-channel',
      scheduled_at: '#composer-date',
      media: '#composer-toggle-picker',
    };
    const selector = map[field] || '#composer-content';
    setTimeout(() => {
      const node = $(selector);
      if (node) {
        node.focus();
        if (node.scrollIntoView) node.scrollIntoView({ block: 'center', behavior: 'smooth' });
      }
    }, 30);
  }

  function composerError(message, field) {
    const composer = state.composer;
    if (!composer) return;
    composer.error = message;
    composer.errorField = field || '';
    renderModal();
    focusComposerField(field);
  }

  function toMediaInput(media) {
    const url = absoluteUrl(media.url);
    return {
      url,
      type: media.type || (isImageMedia(media) ? 'image' : (isVideoMedia(media) ? 'video' : '')),
      mime_type: media.mime_type || '',
      original_filename: media.original_filename || media.filename || mediaFilename(media),
      alt: media.alt || '',
      size: Number(media.size) || 0,
    };
  }

  async function submitComposer() {
    const composer = state.composer;
    if (!composer || composer.saving) return;
    composer.error = '';
    composer.errorField = '';

    const channel = channelById(composer.channelId);
    if (!channel) {
      composerError('Choose a channel for this post.', 'channel_id');
      return;
    }
    const spec = platformSpec(composer.platform || channel.platform);
    const content = composer.content;
    const count = runeCount(content);
    if (spec.max_content_length > 0 && count > spec.max_content_length) {
      composerError(`${spec.label} allows at most ${spec.max_content_length} characters.`, 'content');
      return;
    }
    if (!content.trim() && !composer.media.length) {
      composerError('Add some text or media before saving.', 'content');
      return;
    }
    if (spec.requires_content && !content.trim()) {
      composerError(`${spec.label} requires text content.`, 'content');
      return;
    }
    if (spec.max_images > 0 && composer.media.length > spec.max_images) {
      composerError(`${spec.label} allows at most ${spec.max_images} media items.`, 'media');
      return;
    }

    let scheduledAt = null;
    if (composer.mode === 'schedule') {
      const when = combineLocal(composer.date, composer.time);
      if (!when) {
        composerError('Pick a valid date and time, or switch to draft.', 'scheduled_at');
        return;
      }
      scheduledAt = when.toISOString();
    }

    const payload = {
      content,
      media: composer.media.map(toMediaInput),
      mode: composer.mode,
    };
    if (!composer.editing) payload.channel_id = composer.channelId;
    if (composer.mode === 'schedule' && scheduledAt) payload.scheduled_at = scheduledAt;
    if (composer.contentType.trim()) payload.content_type = composer.contentType.trim();

    const successMessage = composer.mode === 'now'
      ? 'Post queued for publishing.'
      : composer.mode === 'schedule'
        ? 'Post scheduled.'
        : 'Draft saved.';
    const editing = composer.editing;
    const postId = composer.id;

    composer.saving = true;
    renderModal();
    try {
      const response = editing
        ? await api(`/posts/${escPath(postId)}`, { method: 'PATCH', body: payload })
        : await api('/posts', { method: 'POST', body: payload });
      const saved = response && response.data ? response.data : null;
      if (saved && saved.id) state.posts.pinned = saved;
      state.composer = null;
      renderModal();
      toast(editing ? 'Post updated.' : successMessage, 'success');
      refreshCurrentView();
    } catch (error) {
      if (error.status === 401) return;
      if (!state.composer) return;
      state.composer.saving = false;
      composerError(error.message || 'Could not save the post.', error.field);
    }
  }

  /* ========================================================================
     11. Channels
     ======================================================================== */

  function showChannels() {
    state.channelsView.loading = true;
    state.channelsView.error = '';
    renderChannelsView();
    loadChannelsView();
  }

  async function loadChannelsView() {
    const view = state.channelsView;
    const reqId = ++view.reqId;
    view.loading = true;
    view.error = '';
    renderChannelsView();
    try {
      const payload = await api('/channels');
      if (reqId !== view.reqId) return;
      state.channels = Array.isArray(payload.data) ? payload.data : [];
      state.stats.channels = state.channels.length;
      view.loading = false;
      view.error = '';
      updateShell();
      updateWorkspaceCard();
    } catch (error) {
      if (reqId !== view.reqId) return;
      if (error.status === 401) return;
      view.loading = false;
      view.error = error.message || 'Could not load channels.';
    }
    if (state.route.name === 'channels') renderChannelsView();
  }

  function updateWorkspaceCard() {
    const sub = $('.workspace-sub');
    if (sub) {
      const workspace = state.workspace || {};
      sub.textContent = `${workspace.timezone || 'UTC'} · ${plural(state.channels.filter((c) => !c.disabled).length, 'channel')}`;
    }
  }

  function renderChannelsView() {
    const view = $('#view');
    if (!view) return;
    const actions =
      `<button type="button" class="btn" data-action="refresh-view">${icon('refresh', 15)} Refresh</button>` +
      `<button type="button" class="btn primary" data-action="add-channel">${icon('plus', 15)} Add channel</button>`;
    const header = pageHeader('Channels', 'Connected accounts and the credentials used to publish.', actions);

    if (state.channelsView.loading) {
      view.innerHTML = header +
        '<div class="channel-grid">' +
        Array.from({ length: 3 }, () =>
          '<div class="card card-body"><div class="skeleton" style="width:40px;height:40px;border-radius:12px"></div>' +
          '<div class="skeleton sk-line" style="width:60%;margin-top:12px"></div>' +
          '<div class="skeleton sk-line" style="width:38%;margin-top:8px;height:9px"></div></div>').join('') +
        '</div>';
      return;
    }

    if (state.channelsView.error) {
      view.innerHTML = header + errorState(state.channelsView.error, 'refresh-view');
      return;
    }

    if (!state.channels.length) {
      view.innerHTML = header +
        '<div class="card">' +
        emptyState({
          icon: 'channels',
          title: 'No channels connected',
          text: 'Connect a social account with OAuth or paste credentials manually. You need at least one channel before you can publish.',
          actions:
            `<button type="button" class="btn primary" data-action="add-channel">${icon('plus', 15)} Add a channel</button>` +
            '<a class="btn" href="#/settings">API settings</a>',
        }) +
        '</div>' +
        platformAvailabilityHTML();
      return;
    }

    view.innerHTML = header +
      '<div class="channel-grid">' +
      state.channels.map(channelCard).join('') +
      '<button type="button" class="add-channel-card" data-action="add-channel">' +
      `<span class="add-channel-icon">${icon('plus', 18)}</span>` +
      '<span class="add-channel-label">Connect another channel</span>' +
      '<span class="add-channel-sub">OAuth or manual credentials</span>' +
      '</button>' +
      '</div>' +
      platformAvailabilityHTML();
  }

  function channelCard(channel) {
    const spec = platformSpec(channel.platform);
    const status = String(channel.status || 'connected');
    const statusTone = status === 'connected' ? 'ok' : (status === 'token_expired' ? 'warn' : 'red');
    const statusLabel = status === 'connected' ? 'Connected' : titleCase(status);
    const metaEntries = Object.entries(channel.meta || {}).filter(([, value]) =>
      value != null && typeof value !== 'object').slice(0, 4);
    const expiry = toDate(channel.token_expires_at);
    const avatar = safeUrl(channel.avatar_url);

    return (
      '<div class="channel-card">' +
      '<div class="channel-head">' +
      (avatar
        ? `<div class="channel-avatar"><img src="${esc(avatar)}" alt="${esc(channelName(channel))}"></div>`
        : platformBadge(channel.platform, 'lg')) +
      '<div class="channel-body">' +
      `<div class="channel-name">${esc(channelName(channel))}` +
      `${platformBadge(channel.platform, 'sm')}</div>` +
      `<div class="channel-user">${esc(platformLabel(channel.platform))}${channel.username ? ` · ${esc(channelHandle(channel))}` : ''}</div>` +
      '<div class="channel-state">' +
      `<span class="chip ${statusTone}">${esc(statusLabel)}</span>` +
      (channel.disabled ? '<span class="chip red">Disabled</span>' : '') +
      (spec.implemented === false ? '<span class="chip warn">Publisher unavailable</span>' : '') +
      (spec.publishable === false ? '<span class="chip warn">Not publishable</span>' : '') +
      '</div></div></div>' +
      '<div class="channel-meta">' +
      `<div class="meta-line"><span class="meta-key">Account ID</span><span class="meta-val">${esc(channel.platform_user_id || '—')}</span></div>` +
      metaEntries.map(([key, value]) =>
        `<div class="meta-line"><span class="meta-key">${esc(titleCase(key))}</span><span class="meta-val">${esc(String(value))}</span></div>`).join('') +
      (expiry ? `<div class="meta-line"><span class="meta-key">Token expires</span><span class="meta-val">${esc(formatDateTime(expiry))}</span></div>` : '') +
      '</div>' +
      (channel.error_message ? `<div class="channel-error">${esc(channel.error_message)}</div>` : '') +
      '<div class="channel-foot">' +
      `<button type="button" class="btn sm" data-action="edit-channel" data-id="${esc(channel.id)}">${icon('edit', 13)} Edit</button>` +
      `<button type="button" class="btn sm" data-action="toggle-channel" data-id="${esc(channel.id)}">${icon(channel.disabled ? 'check-circle' : 'clock', 13)} ${channel.disabled ? 'Enable' : 'Disable'}</button>` +
      '<div style="flex:1"></div>' +
      `<button type="button" class="btn sm danger" data-action="delete-channel" data-id="${esc(channel.id)}">${icon('trash', 13)} Delete</button>` +
      '</div></div>'
    );
  }

  function platformAvailabilityHTML() {
    if (!state.platforms.length) return '';
    const unsupported = state.platforms.filter((platform) => platform.implemented === false);
    if (!unsupported.length) return '';
    return '<div class="notice-line" style="margin-top:16px">' + icon('info', 14) +
      `<span>${unsupported.length} platform${unsupported.length === 1 ? '' : 's'} can be connected but have no publisher in this build: ` +
      `${esc(unsupported.map((platform) => platform.label).join(', '))}. Posts will fail with an explicit unsupported error.</span></div>`;
  }

  function providerFor(platform) {
    return state.oauthProviders.find((provider) => provider.platform === platform) || null;
  }

  function openChannelForm(channel) {
    const editing = Boolean(channel);
    const defaultPlatform = state.platforms.length ? state.platforms[0].platform : 'x';
    const meta = channel && channel.meta ? { ...channel.meta } : {};
    const metaStrings = {};
    Object.keys(meta).forEach((key) => {
      if (meta[key] == null) return;
      metaStrings[key] = typeof meta[key] === 'object' ? JSON.stringify(meta[key]) : String(meta[key]);
    });
    state.returnFocus = document.activeElement;
    state.channelForm = {
      editing,
      id: channel ? channel.id : null,
      platform: channel ? channel.platform : defaultPlatform,
      values: {
        platform_user_id: channel ? (channel.platform_user_id || '') : '',
        username: channel ? (channel.username || '') : '',
        display_name: channel ? (channel.display_name || '') : '',
        avatar_url: channel ? (channel.avatar_url || '') : '',
        access_token: '',
        refresh_token: '',
        token_expires_at: channel ? toDateTimeLocal(channel.token_expires_at) : '',
      },
      meta: metaStrings,
      originalMeta: meta,
      disabled: channel ? Boolean(channel.disabled) : false,
      loading: false,
      error: '',
      errorField: '',
    };
    renderModal();
    setTimeout(() => {
      const node = $('#channel-platform') || $('#channel-user-id');
      if (node) node.focus();
    }, 30);
  }

  function closeChannelForm() {
    state.channelForm = null;
    renderModal();
    restoreFocus();
  }

  function channelFormHTML() {
    const form = state.channelForm;
    if (!form) return '';
    const platforms = state.platforms.length
      ? state.platforms
      : Object.keys(PLATFORM_INFO).map((platform) => ({ platform, label: platformInfo(platform).label }));
    const platformOptions = platforms.map((platform) =>
      `<option value="${esc(platform.platform)}"${form.platform === platform.platform ? ' selected' : ''}>${esc(platform.label)}</option>`).join('');
    const provider = providerFor(form.platform);
    const metaFields = META_FIELDS[form.platform] || [];
    const hint = PLATFORM_HINTS[form.platform] || 'Provide the account ID and a valid access token for this platform.';
    const values = form.values;

    const oauthPanel = (() => {
      if (form.editing) return '';
      if (provider && provider.configured && !provider.manual) {
        return '<div class="oauth-panel">' +
          `<div class="oauth-title">${icon('shield', 16)} Connect with ${esc(provider.label || platformLabel(form.platform))}</div>` +
          '<p class="oauth-text">You’ll be redirected to the provider, then back to the channels page. The server exchanges the code and stores the encrypted token.</p>' +
          `<button type="button" class="btn primary" data-action="oauth-connect" data-platform="${esc(form.platform)}">${icon('external', 15)} Connect with OAuth</button>` +
          '</div>';
      }
      if (provider && provider.manual) {
        return '<div class="oauth-panel plain">' +
          `<div class="oauth-title">${icon('key', 15)} Manual credentials</div>` +
          `<p class="oauth-text">${esc(provider.label || platformLabel(form.platform))} uses operator-supplied credentials rather than OAuth. Use the form below.</p>` +
          '</div>';
      }
      return '<div class="oauth-panel plain">' +
        `<div class="oauth-title">${icon('info', 15)} OAuth isn’t configured</div>` +
        '<p class="oauth-text">' +
        (state.oauthProvidersOk
          ? 'No OAuth app is configured for this platform on the server. Enter credentials manually below.'
          : 'OAuth provider status is unavailable. You can still connect manually below.') +
        '</p></div>';
    })();

    return (
      '<div class="modal-layer" data-action="modal-backdrop">' +
      '<div class="modal wide" role="dialog" aria-modal="true" aria-labelledby="channel-form-title">' +
      '<form id="channel-form" novalidate>' +
      '<header class="modal-head">' +
      '<div class="modal-head-main">' +
      `<h2 class="modal-title" id="channel-form-title">${form.editing ? 'Edit channel' : 'Connect a channel'}</h2>` +
      `<p class="modal-sub">${form.editing ? 'Update display details, metadata or rotate the access token.' : 'OAuth is quickest when configured. Manual credentials always work.'}</p>` +
      '</div>' +
      `<button type="button" class="icon-btn" data-action="channel-close" aria-label="Close">${icon('x', 18)}</button>` +
      '</header>' +
      '<div class="modal-body">' +
      (form.error ? `<div class="form-alert" role="alert">${icon('alert', 15)}<span>${esc(form.error)}</span></div>` : '') +
      '<div class="field">' +
      '<label for="channel-platform">Platform</label>' +
      `<select class="select" id="channel-platform" ${form.editing ? 'disabled' : ''}>${platformOptions}</select>` +
      '</div>' +
      oauthPanel +
      '<div class="form-divider">Manual connection</div>' +
      `<div class="platform-hint">${icon('info', 13)} ${esc(hint)}</div>` +
      '<div class="field-row">' +
      '<div class="field"><label for="channel-user-id">Platform user ID <span class="muted">*</span></label>' +
      `<input class="input${form.errorField === 'platform_user_id' ? ' invalid' : ''}" id="channel-user-id" data-channel-field="platform_user_id" value="${esc(values.platform_user_id)}" placeholder="42" ${form.editing ? 'disabled' : ''}></div>` +
      '<div class="field"><label for="channel-username">Username <span class="muted">*</span></label>' +
      `<input class="input${form.errorField === 'username' ? ' invalid' : ''}" id="channel-username" data-channel-field="username" value="${esc(values.username)}" placeholder="alice"></div>` +
      '</div>' +
      '<div class="field-row">' +
      '<div class="field"><label for="channel-display-name">Display name</label>' +
      `<input class="input" id="channel-display-name" data-channel-field="display_name" value="${esc(values.display_name)}" placeholder="Alice"></div>` +
      '<div class="field"><label for="channel-avatar">Avatar URL</label>' +
      `<input class="input" id="channel-avatar" data-channel-field="avatar_url" value="${esc(values.avatar_url)}" placeholder="https://…" inputmode="url"></div>` +
      '</div>' +
      '<div class="field-row">' +
      '<div class="field"><label for="channel-access-token">Access token <span class="muted">*</span></label>' +
      `<input class="input${form.errorField === 'access_token' ? ' invalid' : ''}" id="channel-access-token" data-channel-field="access_token" type="password" value="${esc(values.access_token)}" ` +
      `autocomplete="off" placeholder="${form.editing ? 'Leave blank to keep the current token' : 'Paste the access token'}" ${form.editing ? '' : 'required'}></div>` +
      '<div class="field"><label for="channel-refresh-token">Refresh token</label>' +
      `<input class="input" id="channel-refresh-token" data-channel-field="refresh_token" type="password" value="${esc(values.refresh_token)}" autocomplete="off" placeholder="Optional"></div>` +
      '</div>' +
      '<div class="field">' +
      '<label for="channel-token-expiry">Token expires at</label>' +
      `<input class="input" id="channel-token-expiry" data-channel-field="token_expires_at" type="datetime-local" value="${esc(values.token_expires_at)}">` +
      '<p class="hint">Optional. The scheduler refreshes OAuth tokens when a refresh token and expiry are present.</p>' +
      '</div>' +
      (metaFields.length
        ? '<div class="field"><span class="label">Platform fields</span>' +
          `<div class="field-row">${metaFields.map(metaFieldHTML).join('')}</div></div>`
        : '') +
      (form.editing
        ? '<label class="checkbox"><input type="checkbox" id="channel-disabled" ' + (form.disabled ? 'checked' : '') + '><span><strong>Pause this channel</strong><br><span class="hint">Disabled channels are hidden from the composer.</span></span></label>'
        : '') +
      '</div>' +
      '<footer class="modal-foot">' +
      '<span class="modal-foot-note">Credentials are encrypted at rest by the server.</span>' +
      '<div class="modal-foot-actions">' +
      '<button type="button" class="btn" data-action="channel-close">Cancel</button>' +
      `<button type="submit" class="btn primary" ${form.loading ? 'disabled' : ''}>` +
      (form.loading
        ? '<span class="spinner"></span> Saving…'
        : `${icon(form.editing ? 'check' : 'channels', 15)} ${form.editing ? 'Save changes' : 'Connect channel'}`) +
      '</button></div></footer>' +
      '</form></div></div>'
    );
  }

  function metaFieldHTML(field) {
    const form = state.channelForm;
    if (!form) return '';
    const value = form.meta[field.key] || '';
    return '<div class="field">' +
      `<label for="meta-${esc(field.key)}">${esc(field.label)}${field.required ? ' <span class="muted">*</span>' : ''}</label>` +
      `<input class="input" id="meta-${esc(field.key)}" data-meta-field="${esc(field.key)}" value="${esc(value)}" placeholder="${esc(field.placeholder || '')}">` +
      (field.hint ? `<p class="hint">${esc(field.hint)}</p>` : '') +
      '</div>';
  }

  function channelFormError(message, field) {
    const form = state.channelForm;
    if (!form) return;
    form.loading = false;
    form.error = message;
    form.errorField = field || '';
    renderModal();
    const ids = {
      platform: '#channel-platform',
      platform_user_id: '#channel-user-id',
      username: '#channel-username',
      access_token: '#channel-access-token',
      meta: '#meta-instance',
    };
    const node = $(ids[field] || '#channel-user-id');
    if (node) {
      node.focus();
      if (node.scrollIntoView) node.scrollIntoView({ block: 'center', behavior: 'smooth' });
    }
  }

  async function submitChannelForm() {
    const form = state.channelForm;
    if (!form || form.loading) return;
    const values = form.values;
    const userId = values.platform_user_id.trim();
    const username = values.username.trim();
    const accessToken = values.access_token.trim();
    if (!userId) return channelFormError('Platform user ID is required.', 'platform_user_id');
    if (!username) return channelFormError('Username is required.', 'username');
    if (!form.editing && !accessToken) return channelFormError('Access token is required.', 'access_token');

    const meta = { ...form.originalMeta };
    const defs = META_FIELDS[form.platform] || [];
    for (const def of defs) {
      const value = String(form.meta[def.key] || '').trim();
      if (def.required && !value) {
        return channelFormError(`${def.label} is required for ${platformLabel(form.platform)}.`, 'meta');
      }
      if (value) meta[def.key] = value;
      else delete meta[def.key];
    }

    const expires = values.token_expires_at ? toDate(values.token_expires_at) : null;
    const payload = {
      username,
      display_name: values.display_name.trim(),
      avatar_url: values.avatar_url.trim(),
      meta,
    };
    if (expires) payload.token_expires_at = expires.toISOString();
    if (accessToken) payload.access_token = accessToken;
    if (values.refresh_token.trim()) payload.refresh_token = values.refresh_token.trim();
    if (form.editing) {
      payload.disabled = form.disabled;
    } else {
      payload.platform = form.platform;
      payload.platform_user_id = userId;
      if (!payload.access_token) payload.access_token = accessToken;
    }

    form.loading = true;
    form.error = '';
    renderModal();
    try {
      if (form.editing) {
        await api(`/channels/${escPath(form.id)}`, { method: 'PATCH', body: payload });
      } else {
        await api('/channels', { method: 'POST', body: payload });
      }
      state.channelForm = null;
      renderModal();
      toast(form.editing ? 'Channel updated.' : 'Channel connected.', 'success');
      loadChannelsView();
    } catch (error) {
      if (error.status === 401) return;
      if (!state.channelForm) return;
      state.channelForm.loading = false;
      state.channelForm.error = error.message || 'Could not save the channel.';
      state.channelForm.errorField = error.field || '';
      renderModal();
    }
  }

  async function oauthConnect(platform) {
    const provider = providerFor(platform);
    if (!provider || !provider.configured) {
      toast('OAuth is not configured for this platform. Use manual credentials.', 'warn');
      return;
    }
    const form = state.channelForm;
    const params = new URLSearchParams({ return: '/#/channels' });
    if (platform === 'mastodon' && form && form.meta.instance) {
      params.set('instance', form.meta.instance);
    }
    try {
      const payload = await api(`/oauth/${encodeURIComponent(platform)}/start?${params}`, { method: 'POST' });
      const url = payload && payload.data ? payload.data.url : '';
      if (!url) throw new ApiError('The server did not return an authorisation URL.');
      try { sessionStorage.setItem('trypost_oauth_started', '1'); } catch (error) { /* ignore */ }
      window.location.href = url;
    } catch (error) {
      if (error.status === 401) return;
      toast(error.message || 'Could not start the connection.', 'error');
    }
  }

  async function toggleChannel(id) {
    const channel = channelById(id);
    if (!channel) return;
    const next = !channel.disabled;
    if (next) {
      const ok = await confirmAction({
        title: 'Pause this channel?',
        message: 'Scheduled posts for this channel may fail while it is disabled. You can re-enable it at any time.',
        confirmLabel: 'Pause channel',
        danger: false,
      });
      if (!ok) return;
    }
    try {
      await api(`/channels/${escPath(id)}`, { method: 'PATCH', body: { disabled: next } });
      toast(next ? 'Channel paused.' : 'Channel enabled.', 'success');
      loadChannelsView();
    } catch (error) {
      if (error.status === 401) return;
      toast(error.message, 'error');
    }
  }

  async function deleteChannel(id) {
    const channel = channelById(id);
    if (!channel) return;
    const ok = await confirmAction({
      title: 'Disconnect this channel?',
      message: `${channelName(channel)}${channel.username ? ` (${channelHandle(channel)})` : ''} will be removed. Existing posts stay in the library but can no longer publish to this account.`,
      confirmLabel: 'Disconnect channel',
      danger: true,
    });
    if (!ok) return;
    try {
      await api(`/channels/${escPath(id)}`, { method: 'DELETE' });
      state.channels = state.channels.filter((item) => item.id !== id);
      state.stats.channels = state.channels.length;
      toast('Channel disconnected.', 'success');
      loadChannelsView();
    } catch (error) {
      if (error.status === 401) return;
      toast(error.message, 'error');
    }
  }

  /* ========================================================================
     12. Media
     ======================================================================== */

  function showMedia() {
    state.media.loading = true;
    state.media.error = '';
    state.media.unsupported = false;
    renderMediaView();
    loadMedia();
  }

  async function loadMedia() {
    const media = state.media;
    const reqId = ++media.reqId;
    media.loading = true;
    media.error = '';
    renderMediaView();
    try {
      const payload = await api('/media?limit=200');
      if (reqId !== media.reqId) return;
      media.items = Array.isArray(payload.data) ? payload.data : [];
      media.loaded = true;
      media.unsupported = false;
      media.error = '';
      media.loading = false;
    } catch (error) {
      if (reqId !== media.reqId) return;
      if (error.status === 401) return;
      media.loading = false;
      if (error.status === 404 || error.status === 501 || error.status === 503) {
        media.unsupported = true;
        media.error = '';
      } else {
        media.error = error.message || 'Could not load the media library.';
      }
    }
    if (state.route.name === 'media') renderMediaView();
    if (state.composer) refreshComposerMediaSection();
  }

  function renderMediaView() {
    const view = $('#view');
    if (!view) return;
    const media = state.media;
    const actions =
      `<button type="button" class="btn" data-action="refresh-view">${icon('refresh', 15)} Refresh</button>` +
      (media.unsupported ? '' : `<button type="button" class="btn primary" data-action="upload-browse">${icon('upload', 15)} Upload media</button>`);
    const header = pageHeader('Media', 'Upload once, then attach files from the composer.', actions);

    let content = '';
    if (media.loading) {
      content =
        '<div class="media-grid">' +
        Array.from({ length: 6 }, () =>
          '<div class="card"><div class="skeleton" style="aspect-ratio:4/3"></div>' +
          '<div class="card-body"><div class="skeleton sk-line" style="width:70%"></div>' +
          '<div class="skeleton sk-line" style="width:40%;margin-top:7px;height:9px"></div></div></div>').join('') +
        '</div>';
    } else if (media.unsupported) {
      content =
        '<div class="card">' +
        emptyState({
          icon: 'media',
          title: 'Media library is not available',
          text: 'This server was built without media storage configured. Posts can still be created with text, or with media URLs through the API.',
          actions: '<a class="btn" href="#/settings">View settings</a>',
        }) +
        '</div>';
    } else if (media.error) {
      content = errorState(media.error, 'refresh-view');
    } else if (!media.items.length) {
      content =
        '<div class="card">' +
        emptyState({
          icon: 'upload',
          title: 'No media uploaded yet',
          text: 'Drop images or videos here. Files need to be publicly reachable for Instagram, Threads and Pinterest publishing.',
          actions: `<button type="button" class="btn primary" data-action="upload-browse">${icon('upload', 15)} Choose a file</button>`,
        }) +
        '</div>';
    } else {
      content =
        '<div class="media-grid">' +
        media.items.map(mediaCard).join('') +
        '</div>';
    }

    const dropzone = media.unsupported ? '' :
      `<input type="file" id="media-file-input" accept="image/*,video/*" hidden>` +
      '<div class="dropzone" id="dropzone" data-action="upload-browse" role="button" tabindex="0" aria-label="Upload media file">' +
      `<div class="dropzone-icon">${icon('upload', 20)}</div>` +
      '<div class="dropzone-title">Drop a file here or click to browse</div>' +
      `<div class="dropzone-sub">Images, video and documents · ${esc(plural(media.items.length, 'file'))} in the library</div>` +
      '</div>';

    const uploadPanel = media.unsupported ? '' :
      '<div class="notice-line">' + icon('info', 14) +
      '<span>Media URLs must be publicly reachable for Instagram, Threads and Pinterest. Uploads get a public, unguessable URL from this server.</span></div>' +
      dropzone +
      (state.upload ? uploadCardHTML() : '');

    view.innerHTML = header + uploadPanel + content;
  }

  function mediaCard(media) {
    const url = safeUrl(media.url);
    const kind = mediaTypeLabel(media);
    const dimensions = media.width && media.height ? `${media.width}×${media.height}` : '';
    const meta = [media.mime_type || '', formatBytes(media.size), dimensions].filter(Boolean);
    return (
      '<div class="media-card">' +
      `<div class="media-thumb${isImageMedia(media) ? '' : ' contain'}">` +
      (isImageMedia(media) && url
        ? `<img src="${esc(url)}" alt="${esc(media.alt || mediaFilename(media))}" loading="lazy">`
        : icon(isVideoMedia(media) ? 'play' : 'file', 30)) +
      `<span class="media-kind">${esc(kind)}</span>` +
      '</div>' +
      '<div class="media-info">' +
      `<div class="media-name" title="${esc(mediaFilename(media))}">${esc(mediaFilename(media))}</div>` +
      `<div class="media-meta">${meta.map((part) => `<span>${esc(part)}</span>`).join('<span>·</span>')}</div>` +
      (media.alt ? `<div class="media-alt">${esc(media.alt)}</div>` : '') +
      '</div>' +
      '<div class="media-foot">' +
      `<button type="button" class="btn" data-action="copy" data-copy="${esc(absoluteUrl(media.url))}">${icon('copy', 12)} Copy URL</button>` +
      '<div style="flex:1"></div>' +
      `<button type="button" class="btn danger" data-action="delete-media" data-id="${esc(media.id)}">${icon('trash', 12)} Delete</button>` +
      '</div></div>'
    );
  }

  function uploadCardHTML() {
    const upload = state.upload;
    if (!upload) return '';
    const isImage = upload.file && /^image\//.test(upload.file.type);
    return (
      '<div class="upload-card" id="upload-card">' +
      '<div class="upload-head">' +
      `<div class="upload-preview">${isImage && upload.previewUrl ? `<img src="${esc(upload.previewUrl)}" alt="">` : icon('file', 20)}</div>` +
      '<div class="upload-main">' +
      `<div class="upload-name">${esc(upload.file.name)}</div>` +
      `<div class="upload-sub">${esc(formatBytes(upload.file.size))} · ${esc(upload.file.type || 'unknown type')}</div>` +
      '</div>' +
      (!upload.uploading
        ? '<button type="button" class="icon-btn" data-action="upload-cancel" aria-label="Cancel upload">' + icon('x', 16) + '</button>'
        : '') +
      '</div>' +
      (!upload.uploading
        ? '<div class="field" style="margin-top:10px"><label for="upload-alt">Alt text</label>' +
          `<input class="input" id="upload-alt" data-upload-alt value="${esc(upload.alt)}" placeholder="Describe the image for screen readers"></div>` +
          (upload.error ? `<div class="form-alert" style="margin-top:10px">${icon('alert', 14)}<span>${esc(upload.error)}</span></div>` : '') +
          '<div class="modal-foot-actions" style="margin-top:11px">' +
          '<button type="button" class="btn" data-action="upload-cancel">Cancel</button>' +
          `<button type="button" class="btn primary" data-action="upload-submit">${icon('upload', 14)} Upload file</button>` +
          '</div>'
        : `<div class="progress" style="margin-top:12px"><div class="progress-bar" id="media-upload-bar" style="width:${upload.progress}%"></div></div>` +
          `<div class="progress-meta"><span>Uploading…</span><span id="media-upload-percent">${upload.progress}%</span></div>`) +
      '</div>'
    );
  }

  function selectMediaFile(file) {
    if (!file) return;
    if (state.upload && state.upload.previewUrl) URL.revokeObjectURL(state.upload.previewUrl);
    const previewUrl = /^image\//.test(file.type || '') ? URL.createObjectURL(file) : '';
    state.upload = {
      file,
      alt: '',
      previewUrl,
      uploading: false,
      progress: 0,
      error: '',
    };
    renderMediaView();
    const card = $('#upload-card');
    if (card && card.scrollIntoView) card.scrollIntoView({ block: 'center', behavior: 'smooth' });
  }

  function cancelMediaUpload() {
    if (state.upload && state.upload.previewUrl) URL.revokeObjectURL(state.upload.previewUrl);
    state.upload = null;
    renderMediaView();
  }

  async function startMediaUpload() {
    const upload = state.upload;
    if (!upload || upload.uploading) return;
    upload.uploading = true;
    upload.progress = 0;
    upload.error = '';
    renderMediaView();
    try {
      const asset = await uploadMedia(upload.file, upload.alt.trim(), (progress) => {
        upload.progress = progress;
        const bar = $('#media-upload-bar');
        if (bar) bar.style.width = `${progress}%`;
        const percent = $('#media-upload-percent');
        if (percent) percent.textContent = `${progress}%`;
      });
      if (upload.previewUrl) URL.revokeObjectURL(upload.previewUrl);
      state.upload = null;
      if (asset && asset.id) {
        state.media.items = [asset, ...state.media.items.filter((item) => item.id !== asset.id)];
      }
      state.media.loaded = true;
      state.media.unsupported = false;
      toast('Media uploaded.', 'success');
      renderMediaView();
    } catch (error) {
      if (error.status === 401) return;
      upload.uploading = false;
      upload.error = error.message || 'Upload failed.';
      renderMediaView();
      toast(upload.error, 'error');
    }
  }

  async function deleteMedia(id) {
    const item = state.media.items.find((media) => media.id === id);
    const ok = await confirmAction({
      title: 'Delete this file?',
      message: item ? `“${mediaFilename(item)}” will be removed from the media library. Posts that already use its URL may still work until the file is gone.` : 'This file will be permanently removed.',
      confirmLabel: 'Delete file',
      danger: true,
    });
    if (!ok) return;
    try {
      await api(`/media/${escPath(id)}`, { method: 'DELETE' });
      state.media.items = state.media.items.filter((media) => media.id !== id);
      toast('Media deleted.', 'success');
      renderMediaView();
      if (state.composer) refreshComposerMediaSection();
    } catch (error) {
      if (error.status === 401) return;
      toast(error.message, 'error');
    }
  }

  /* ========================================================================
     13. Settings
     ======================================================================== */

  function showSettings() {
    renderSettingsView();
  }

  function renderSettingsView() {
    const view = $('#view');
    if (!view) return;
    const workspace = state.workspace || {};
    const settings = state.settings;
    const actions = `<button type="button" class="btn" data-action="refresh-health">${icon('refresh', 15)} Check server</button>`;
    const header = pageHeader('Settings', 'Workspace details, API tokens and MCP access.', actions);

    const workspaceCard =
      '<div class="card">' +
      '<div class="card-head"><div class="card-title">' + icon('server', 16) + ' Workspace</div>' +
      `<span class="badge status-published"><span class="dot"></span>Active</span></div>` +
      '<div class="card-body">' +
      '<div class="settings-row"><span class="settings-key">Name</span><span class="settings-val">' + esc(workspace.name || '—') + '</span></div>' +
      '<div class="settings-row"><span class="settings-key">Timezone</span><span class="settings-val">' + esc(workspace.timezone || 'UTC') + '</span></div>' +
      '<div class="settings-row"><span class="settings-key">Workspace ID</span><span class="settings-val mono" style="font-size:11px">' + esc(workspace.id || '—') + '</span></div>' +
      '<div class="settings-row"><span class="settings-key">Channels</span><span class="settings-val">' + esc(state.stats.channels) + '</span></div>' +
      '<div class="settings-row"><span class="settings-key">Posts</span><span class="settings-val">' + esc(state.stats.posts) + '</span></div>' +
      '<div class="settings-row"><span class="settings-key">API base</span><span class="settings-val mono" style="font-size:11px">' + esc(location.origin + API_BASE) + '</span></div>' +
      '</div></div>';

    const tokenCard =
      '<div class="card">' +
      '<div class="card-head"><div><div class="card-title">' + icon('key', 16) + ' API tokens</div>' +
      '<div class="card-sub">Mint a scoped token for scripts, automations or an MCP client.</div></div></div>' +
      '<div class="card-body">' +
      (settings.error ? `<div class="form-alert" style="margin-bottom:13px">${icon('alert', 14)}<span>${esc(settings.error)}</span></div>` : '') +
      '<form id="token-form" novalidate>' +
      '<div class="field"><label for="token-name">Token name</label>' +
      `<input class="input" id="token-name" data-settings-field="name" value="${esc(settings.name)}" placeholder="CI deploy" autocomplete="off"></div>` +
      '<div class="field" style="margin-top:12px"><span class="label">Scopes</span>' +
      '<div class="scope-grid">' +
      TOKEN_SCOPES.map((scope) =>
        '<label class="scope-item"><input type="checkbox" name="scope" value="' + esc(scope.name) + '"' +
        (settings.scopes.includes(scope.name) ? ' checked' : '') + '>' +
        `<span><span class="scope-name">${esc(scope.name)}</span><span class="scope-desc">${esc(scope.desc)}</span></span></label>`).join('') +
      '</div></div>' +
      '<div style="display:flex;justify-content:flex-end;margin-top:13px">' +
      `<button type="submit" class="btn primary" ${settings.creating ? 'disabled' : ''}>` +
      (settings.creating ? '<span class="spinner"></span> Creating…' : `${icon('plus', 15)} Create token`) +
      '</button></div></form>' +
      (settings.newToken ? tokenRevealHTML(settings.newToken) : '') +
      '<p class="hint" style="margin-top:12px">Tokens are shown once and stored hashed. The token currently in use stays valid.</p>' +
      '</div></div>';

    const healthCard =
      '<div class="card" id="settings-health">' +
      '<div class="card-head"><div class="card-title">' + icon('shield', 16) + ' Server health</div>' +
      `<span class="badge ${state.health && state.health.ok ? 'status-published' : (state.health ? 'status-failed' : 'status-draft')}"><span class="dot"></span>` +
      (state.health ? (state.health.ok ? 'Online' : 'Unreachable') : 'Unknown') + '</span></div>' +
      '<div class="card-body">' + healthSettingsHTML() + '</div></div>';

    const mcpStdio = JSON.stringify({
      mcpServers: {
        trypost: {
          command: 'trypost',
          args: ['mcp'],
          env: {
            TRYPOST_DB: 'sqlite',
            TRYPOST_DATABASE_URL: 'file:/data/trypost.db',
            TRYPOST_ENCRYPTION_KEY: '<encryption-key>',
          },
        },
      },
    }, null, 2);

    const mcpHttp =
      `POST ${location.origin}/mcp\n` +
      'Authorization: Bearer <token>\n' +
      'Content-Type: application/json\n\n' +
      '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"my-client","version":"1.0"}}}';

    const mcpCard =
      '<div class="card">' +
      '<div class="card-head"><div><div class="card-title">' + icon('terminal', 16) + ' MCP connection</div>' +
      '<div class="card-sub">Agents can use the same workspace through MCP.</div></div></div>' +
      '<div class="card-body">' +
      '<div class="hint">Stdio transport — point your MCP client at the trypost binary:</div>' +
      '<div class="code-label">mcp.json <button type="button" class="icon-btn copy-btn" data-action="copy" data-copy-target="#mcp-stdio" aria-label="Copy stdio config">' + icon('copy', 14) + '</button></div>' +
      `<div class="codeblock"><pre id="mcp-stdio">${esc(mcpStdio)}</pre></div>` +
      '<div class="hint" style="margin-top:14px">Streamable HTTP — authenticate with a workspace token:</div>' +
      '<div class="code-label">HTTP example <button type="button" class="icon-btn copy-btn" data-action="copy" data-copy-target="#mcp-http" aria-label="Copy HTTP example">' + icon('copy', 14) + '</button></div>' +
      `<div class="codeblock"><pre id="mcp-http">${esc(mcpHttp)}</pre></div>` +
      '<div class="mcp-note">' + icon('info', 14) +
      '<span>Keep the encryption key used by the server when configuring stdio. The HTTP endpoint uses the same bearer token as the REST API.</span></div>' +
      '</div></div>';

    const sessionCard =
      '<div class="card danger-zone">' +
      '<div class="card-head"><div><div class="card-title">' + icon('logout', 16) + ' Session</div>' +
      '<div class="card-sub">The token is stored in this browser only.</div></div></div>' +
      '<div class="card-body">' +
      '<p class="hint">Signing out removes the token from localStorage. The token itself remains valid on the server until you revoke it.</p>' +
      '<button type="button" class="btn danger" style="margin-top:12px" data-action="logout">' + icon('logout', 14) + ' Sign out of this browser</button>' +
      '</div></div>';

    view.innerHTML =
      header +
      '<div class="settings-grid">' +
      '<div class="settings-stack">' + workspaceCard + tokenCard + '</div>' +
      '<div class="settings-stack">' + healthCard + mcpCard + sessionCard + '</div>' +
      '</div>';
  }

  function tokenRevealHTML(tokenData) {
    return (
      '<div class="token-reveal">' +
      `<div class="token-reveal-title">${icon('key', 14)} New token — copy it now</div>` +
      '<div class="token-value"><code>' + esc(tokenData.token) + '</code>' +
      `<button type="button" class="btn sm" data-action="copy" data-copy="${esc(tokenData.token)}">${icon('copy', 13)} Copy</button></div>` +
      '<p class="hint">This is the only time the token is shown. It has these scopes: ' +
      esc((tokenData.scopes || []).join(', ') || '—') + '.</p>' +
      '</div>'
    );
  }

  function healthSettingsHTML() {
    const health = state.health;
    if (!health) {
      return '<div class="settings-row"><span class="settings-key">Status</span><span class="settings-val">Not checked</span></div>' +
        '<div class="settings-row"><span class="settings-key">Health endpoint</span><span class="settings-val mono">/healthz</span></div>';
    }
    return (
      '<div class="settings-row"><span class="settings-key">Status</span><span class="settings-val">' +
      (health.ok ? 'Online' : 'Unreachable') + '</span></div>' +
      '<div class="settings-row"><span class="settings-key">Version</span><span class="settings-val">' +
      esc(health.version || 'unknown') + '</span></div>' +
      '<div class="settings-row"><span class="settings-key">Health endpoint</span><span class="settings-val mono">/healthz</span></div>' +
      '<div class="settings-row"><span class="settings-key">Checked</span><span class="settings-val">' +
      esc(relativeTime(new Date(health.checkedAt))) + '</span></div>'
    );
  }

  async function refreshHealth() {
    state.health = await fetchHealth();
    updateShell();
    if (state.route.name === 'settings') {
      const host = $('#settings-health');
      if (host) {
        host.innerHTML =
          '<div class="card-head"><div class="card-title">' + icon('shield', 16) + ' Server health</div>' +
          `<span class="badge ${state.health.ok ? 'status-published' : 'status-failed'}"><span class="dot"></span>` +
          (state.health.ok ? 'Online' : 'Unreachable') + '</span></div>' +
          '<div class="card-body">' + healthSettingsHTML() + '</div>';
      }
    }
    toast(state.health.ok ? 'Server is online.' : 'Server health check failed.', state.health.ok ? 'success' : 'error');
  }

  async function submitTokenForm() {
    const settings = state.settings;
    if (settings.creating) return;
    const nameInput = $('#token-name');
    const name = (nameInput ? nameInput.value : settings.name).trim();
    const scopes = $$('input[name="scope"]:checked').map((input) => input.value);
    settings.name = (nameInput ? nameInput.value : settings.name);
    if (!name) {
      settings.error = 'Give the token a name so you can identify it later.';
      renderSettingsView();
      return;
    }
    if (!scopes.length) {
      settings.error = 'Select at least one scope.';
      renderSettingsView();
      return;
    }
    settings.creating = true;
    settings.error = '';
    settings.newToken = null;
    renderSettingsView();
    try {
      const payload = await api('/tokens', { method: 'POST', body: { name, scopes } });
      settings.creating = false;
      settings.newToken = payload && payload.data ? payload.data : payload;
      settings.error = '';
      settings.name = '';
      renderSettingsView();
      toast('API token created.', 'success');
    } catch (error) {
      if (error.status === 401) return;
      settings.creating = false;
      settings.error = error.message || 'Could not create the token.';
      renderSettingsView();
    }
  }

  /* ========================================================================
     14. Modals, toasts and confirmations
     ======================================================================== */

  function activeModalKind() {
    if (state.confirm) return 'confirm';
    if (state.composer) return 'composer';
    if (state.channelForm) return 'channel';
    if (state.dayModal) return 'day';
    return '';
  }

  function renderModal() {
    const root = $('#modal-root');
    if (!root) return;
    const kind = activeModalKind();
    if (kind === 'confirm') root.innerHTML = confirmHTML();
    else if (kind === 'composer') root.innerHTML = composerHTML();
    else if (kind === 'channel') root.innerHTML = channelFormHTML();
    else if (kind === 'day') root.innerHTML = dayModalHTML();
    else root.innerHTML = '';
    document.body.classList.toggle('modal-open', Boolean(kind) || state.sidebarOpen);
    if (kind === 'confirm') {
      setTimeout(() => {
        const button = $('[data-confirm-yes]');
        if (button) button.focus();
      }, 20);
    }
  }

  function clearModalRoot() {
    const root = $('#modal-root');
    if (root) root.innerHTML = '';
    document.body.classList.remove('modal-open');
  }

  function restoreFocus() {
    const node = state.returnFocus;
    state.returnFocus = null;
    if (node && node instanceof HTMLElement && document.body.contains(node)) {
      setTimeout(() => node.focus(), 10);
    }
  }

  function confirmAction(opts) {
    const options = opts || {};
    if (state.confirmResolve) {
      const previous = state.confirmResolve;
      state.confirmResolve = null;
      state.confirm = null;
      previous(false);
    }
    return new Promise((resolve) => {
      state.confirm = {
        title: options.title || 'Are you sure?',
        message: options.message || '',
        confirmLabel: options.confirmLabel || 'Confirm',
        cancelLabel: options.cancelLabel || 'Cancel',
        danger: options.danger !== false,
      };
      state.confirmResolve = resolve;
      renderModal();
    });
  }

  function settleConfirm(value) {
    const resolve = state.confirmResolve;
    state.confirm = null;
    state.confirmResolve = null;
    renderModal();
    if (resolve) resolve(Boolean(value));
  }

  function confirmHTML() {
    const confirm = state.confirm;
    if (!confirm) return '';
    return (
      '<div class="modal-layer" data-action="modal-backdrop">' +
      '<div class="modal small confirm" role="alertdialog" aria-modal="true" aria-labelledby="confirm-title" aria-describedby="confirm-text">' +
      '<div class="confirm-body">' +
      `<div class="confirm-icon${confirm.danger ? '' : ' info'}">${icon(confirm.danger ? 'alert' : 'info', 21)}</div>` +
      `<h2 class="confirm-title" id="confirm-title">${esc(confirm.title)}</h2>` +
      `<p class="confirm-text" id="confirm-text">${esc(confirm.message)}</p>` +
      '</div>' +
      '<div class="modal-foot">' +
      `<button type="button" class="btn" data-action="confirm-cancel">${esc(confirm.cancelLabel)}</button>` +
      `<button type="button" class="btn ${confirm.danger ? 'danger solid' : 'primary'}" data-action="confirm-yes" data-confirm-yes>${esc(confirm.confirmLabel)}</button>` +
      '</div></div></div>'
    );
  }

  function dayModalHTML() {
    const modal = state.dayModal;
    if (!modal) return '';
    return (
      '<div class="modal-layer" data-action="modal-backdrop">' +
      '<div class="modal" role="dialog" aria-modal="true" aria-labelledby="day-modal-title">' +
      '<header class="modal-head"><div class="modal-head-main">' +
      `<h2 class="modal-title" id="day-modal-title">${esc(formatDayKey(modal.date))}</h2>` +
      `<p class="modal-sub">${esc(plural(modal.posts.length, 'post'))} scheduled · click one to edit</p>` +
      '</div>' +
      `<button type="button" class="icon-btn" data-action="day-close" aria-label="Close">${icon('x', 18)}</button>` +
      '</header>' +
      '<div class="modal-body">' +
      (modal.posts.length
        ? '<div class="day-list">' + modal.posts.map((post) =>
          `<button type="button" class="day-post" data-action="edit-post" data-id="${esc(post.id)}">` +
          platformBadge(post.platform) +
          '<div class="day-post-main">' +
          `<div class="day-post-text">${post.content ? esc(post.content.replace(/\s+/g, ' ')) : 'Media post'}</div>` +
          '<div class="day-post-meta">' + statusBadge(post) +
          `<span>${esc(post.scheduled_at ? formatTime(post.scheduled_at) : '')}</span>` +
          `<span>${esc(postChannelLabel(post))}</span></div>` +
          '</div>' + icon('chevron-right', 15) + '</button>').join('') + '</div>'
        : emptyState({ compact: true, icon: 'calendar', title: 'Nothing scheduled', text: 'Use the button below to compose.' })) +
      '</div>' +
      '<div class="modal-foot">' +
      '<span class="modal-foot-note">Times use your local timezone.</span>' +
      '<div class="modal-foot-actions">' +
      '<button type="button" class="btn" data-action="day-close">Close</button>' +
      `<button type="button" class="btn primary" data-action="day-compose" data-date="${esc(modal.date)}">${icon('plus', 15)} Compose for this day</button>` +
      '</div></div></div></div>'
    );
  }

  function toast(message, type) {
    const root = $('#toast-root');
    if (!root) return;
    const kind = type || 'info';
    const node = document.createElement('div');
    node.className = `toast ${kind}`;
    const iconName = kind === 'success' ? 'check-circle'
      : kind === 'error' ? 'x-circle'
        : kind === 'warn' ? 'alert' : 'info';
    node.innerHTML = `<span class="toast-icon">${icon(iconName, 14)}</span><span class="toast-msg"></span>`;
    const msg = node.querySelector('.toast-msg');
    if (msg) msg.textContent = String(message || '');
    root.appendChild(node);
    const timeout = kind === 'error' ? 6500 : 4200;
    setTimeout(() => {
      node.classList.add('out');
      setTimeout(() => {
        if (node.parentNode) node.parentNode.removeChild(node);
      }, 200);
    }, timeout);
  }

  async function copyToClipboard(text) {
    const value = String(text == null ? '' : text);
    if (!value) return;
    try {
      if (navigator.clipboard && window.isSecureContext) {
        await navigator.clipboard.writeText(value);
      } else {
        const area = document.createElement('textarea');
        area.value = value;
        area.setAttribute('readonly', 'readonly');
        area.style.position = 'fixed';
        area.style.opacity = '0';
        document.body.appendChild(area);
        area.select();
        document.execCommand('copy');
        document.body.removeChild(area);
      }
      toast('Copied to clipboard.', 'success');
    } catch (error) {
      toast('Could not copy automatically. Select the text and copy manually.', 'error');
    }
  }

  function handleCopyButton(button) {
    if (!button) return;
    const target = button.dataset.copyTarget;
    if (target) {
      const node = $(target);
      copyToClipboard(node ? node.textContent : '');
      return;
    }
    copyToClipboard(button.dataset.copy || '');
  }

  /* ========================================================================
     15. Event delegation and boot
     ======================================================================== */

  const searchPostsDebounced = debounce(() => {
    if (state.route.name === 'posts') renderPostsResults();
  }, 160);

  document.addEventListener('click', (event) => {
    const target = event.target instanceof Element ? event.target : null;
    if (!target) return;
    const actionEl = target.closest('[data-action]');
    if (!actionEl) return;
    const action = actionEl.dataset.action;

    if (action === 'modal-backdrop') {
      if (event.target !== actionEl) return;
      if (state.confirm) { settleConfirm(false); return; }
      if (state.composer) { requestCloseComposer(); return; }
      if (state.channelForm) { closeChannelForm(); return; }
      if (state.dayModal) { closeDayModal(); return; }
      return;
    }

    switch (action) {
      case 'toggle-token-visibility': toggleTokenVisibility(); break;
      case 'copy': handleCopyButton(actionEl); break;
      case 'logout': logout(); break;
      case 'retry-boot': startSession(); break;
      case 'open-sidebar': toggleSidebar(true); break;
      case 'close-sidebar': closeSidebar(); break;
      case 'refresh-view': refreshCurrentView(); break;
      case 'refresh-health': refreshHealth(); break;
      case 'new-post': openComposer(); break;

      case 'calendar-prev': changeCalendarMonth(-1); break;
      case 'calendar-next': changeCalendarMonth(1); break;
      case 'calendar-today': calendarToday(); break;
      case 'refresh-calendar': loadCalendar(); break;
      case 'calendar-day':
        openComposer({ date: actionEl.dataset.date });
        break;
      case 'calendar-more':
        openDayModal(actionEl.dataset.date);
        break;
      case 'day-close': closeDayModal(); break;
      case 'day-compose': {
        const date = actionEl.dataset.date;
        state.dayModal = null;
        openComposer({ date });
        break;
      }

      case 'edit-post': {
        const id = actionEl.dataset.id;
        const post = state.posts.items.find((item) => item.id === id) ||
          state.dashboard.posts.find((item) => item.id === id) ||
          state.calendar.items.find((item) => item.id === id) ||
          (state.dayModal && state.dayModal.posts.find((item) => item.id === id)) ||
          null;
        if (post) openComposer({ post });
        else toast('That post is no longer in the loaded list. Refresh and try again.', 'warn');
        break;
      }
      case 'delete-post': deletePost(actionEl.dataset.id); break;
      case 'publish-post': publishPost(actionEl.dataset.id, false); break;
      case 'retry-post': publishPost(actionEl.dataset.id, true); break;
      case 'load-more-posts': loadPosts({ reset: false }); break;
      case 'clear-post-filters': clearPostFilters(); break;

      case 'add-channel': openChannelForm(null); break;
      case 'edit-channel': {
        const channel = channelById(actionEl.dataset.id);
        if (channel) openChannelForm(channel);
        break;
      }
      case 'channel-close': closeChannelForm(); break;
      case 'oauth-connect': oauthConnect(actionEl.dataset.platform); break;
      case 'toggle-channel': toggleChannel(actionEl.dataset.id); break;
      case 'delete-channel': deleteChannel(actionEl.dataset.id); break;

      case 'upload-browse': {
        const input = $('#media-file-input');
        if (input) input.click();
        break;
      }
      case 'upload-cancel': cancelMediaUpload(); break;
      case 'upload-submit': startMediaUpload(); break;
      case 'delete-media': deleteMedia(actionEl.dataset.id); break;

      case 'composer-close': requestCloseComposer(); break;
      case 'composer-mode': setComposerMode(actionEl.dataset.mode); break;
      case 'composer-toggle-picker': toggleComposerPicker(); break;
      case 'composer-pick-media': pickComposerMedia(Number(actionEl.dataset.index)); break;
      case 'composer-remove-media': removeComposerMedia(Number(actionEl.dataset.index)); break;
      case 'composer-upload-browse': {
        const input = $('#composer-file');
        if (input) input.click();
        break;
      }

      case 'confirm-cancel': settleConfirm(false); break;
      case 'confirm-yes': settleConfirm(true); break;

      default: break;
    }
  });

  document.addEventListener('submit', (event) => {
    const form = event.target;
    if (!(form instanceof HTMLFormElement)) return;
    if (form.id === 'login-form') {
      event.preventDefault();
      submitLogin();
    } else if (form.id === 'composer-form') {
      event.preventDefault();
      submitComposer();
    } else if (form.id === 'channel-form') {
      event.preventDefault();
      submitChannelForm();
    } else if (form.id === 'token-form') {
      event.preventDefault();
      submitTokenForm();
    }
  });

  document.addEventListener('input', (event) => {
    const target = event.target;
    if (!(target instanceof HTMLElement)) return;

    if (target.id === 'login-token') {
      state.loginToken = target.value;
      return;
    }

    if (target.id === 'posts-search') {
      state.posts.filters.search = target.value;
      searchPostsDebounced();
      return;
    }

    const composer = state.composer;
    if (composer && target.matches('[data-composer]')) {
      const field = target.dataset.composer;
      if (field === 'content') {
        composer.content = target.value;
        updateComposerCounter();
      } else if (field === 'date') {
        composer.date = target.value;
      } else if (field === 'time') {
        composer.time = target.value;
      } else if (field === 'content_type') {
        composer.contentType = target.value;
      }
      return;
    }
    if (composer && target.matches('[data-media-alt]')) {
      const index = Number(target.dataset.mediaAlt);
      if (composer.media[index]) composer.media[index].alt = target.value;
      return;
    }

    const channelForm = state.channelForm;
    if (channelForm && target.matches('[data-channel-field]')) {
      channelForm.values[target.dataset.channelField] = target.value;
      return;
    }
    if (channelForm && target.matches('[data-meta-field]')) {
      channelForm.meta[target.dataset.metaField] = target.value;
      return;
    }

    if (target.matches('[data-upload-alt]') && state.upload) {
      state.upload.alt = target.value;
      return;
    }

    const settings = state.settings;
    if (target.matches('[data-settings-field="name"]')) {
      settings.name = target.value;
    }
  });

  document.addEventListener('change', (event) => {
    const target = event.target;
    if (!(target instanceof HTMLElement)) return;

    if (target.id === 'posts-status') {
      state.posts.filters.status = target.value;
      loadPosts({ reset: true });
      return;
    }
    if (target.id === 'posts-channel') {
      state.posts.filters.channel_id = target.value;
      loadPosts({ reset: true });
      return;
    }
    if (target.id === 'media-file-input') {
      const file = target.files && target.files[0];
      target.value = '';
      if (file) selectMediaFile(file);
      return;
    }
    if (target.id === 'composer-file') {
      const file = target.files && target.files[0];
      target.value = '';
      if (file) uploadForComposer(file);
      return;
    }
    if (target.id === 'composer-channel') {
      const composer = state.composer;
      if (!composer) return;
      composer.channelId = target.value;
      const channel = channelById(composer.channelId);
      if (channel) composer.platform = channel.platform;
      updateComposerCounter();
      refreshComposerMediaSection();
      return;
    }
    if (target.id === 'channel-platform' && state.channelForm) {
      state.channelForm.platform = target.value;
      state.channelForm.error = '';
      state.channelForm.errorField = '';
      renderModal();
      return;
    }
    if (target.id === 'channel-disabled' && state.channelForm) {
      state.channelForm.disabled = target.checked;
      return;
    }
    if (target.name === 'scope' && state.settings) {
      state.settings.scopes = $$('input[name="scope"]:checked').map((input) => input.value);
    }
  });

  document.addEventListener('keydown', (event) => {
    if (event.key === 'Escape') {
      if (state.confirm) { event.preventDefault(); settleConfirm(false); return; }
      if (state.composer) { event.preventDefault(); requestCloseComposer(); return; }
      if (state.channelForm) { event.preventDefault(); closeChannelForm(); return; }
      if (state.dayModal) { event.preventDefault(); closeDayModal(); return; }
      if (state.sidebarOpen) { closeSidebar(); return; }
    }

    if ((event.metaKey || event.ctrlKey) && event.key === 'Enter' && state.composer) {
      const form = $('#composer-form');
      if (form) {
        event.preventDefault();
        submitComposer();
      }
      return;
    }

    if (event.key === 'Tab' && activeModalKind()) {
      const modal = $('#modal-root .modal');
      if (!modal) return;
      const focusable = $$(
        'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
        modal,
      ).filter((node) => node.offsetParent !== null || node === document.activeElement);
      if (!focusable.length) return;
      const first = focusable[0];
      const last = focusable[focusable.length - 1];
      if (event.shiftKey && document.activeElement === first) {
        event.preventDefault();
        last.focus();
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault();
        first.focus();
      }
    }
  });

  document.addEventListener('keydown', (event) => {
    if (event.key === 'Enter' && !event.metaKey && !event.ctrlKey &&
      event.target instanceof HTMLElement && event.target.id === 'dropzone') {
      event.preventDefault();
      const input = $('#media-file-input');
      if (input) input.click();
    }
  });

  document.addEventListener('dragenter', (event) => {
    const target = event.target instanceof Element ? event.target.closest('#dropzone') : null;
    if (target) {
      event.preventDefault();
      target.classList.add('dragging');
    }
  });

  document.addEventListener('dragover', (event) => {
    const target = event.target instanceof Element ? event.target.closest('#dropzone') : null;
    if (target) {
      event.preventDefault();
      target.classList.add('dragging');
    }
  });

  document.addEventListener('dragleave', (event) => {
    const target = event.target instanceof Element ? event.target.closest('#dropzone') : null;
    if (target && !target.contains(event.relatedTarget)) target.classList.remove('dragging');
  });

  document.addEventListener('drop', (event) => {
    const target = event.target instanceof Element ? event.target.closest('#dropzone') : null;
    if (!target) return;
    event.preventDefault();
    target.classList.remove('dragging');
    const file = event.dataTransfer && event.dataTransfer.files ? event.dataTransfer.files[0] : null;
    if (file) selectMediaFile(file);
  });

  window.addEventListener('hashchange', () => {
    if (!state.authenticated) return;
    renderView();
  });

  window.addEventListener('online', () => {
    if (state.authenticated) toast('Back online.', 'success');
  });

  window.addEventListener('offline', () => {
    if (state.authenticated) toast('You are offline. Some actions will fail.', 'warn');
  });

  function boot() {
    normalizeInitialLocation();
    let stored = '';
    try { stored = localStorage.getItem(TOKEN_KEY) || ''; } catch (error) { stored = ''; }
    state.token = stored;
    if (!state.token) {
      renderLogin();
      return;
    }
    startSession();
  }

  boot();
})();
