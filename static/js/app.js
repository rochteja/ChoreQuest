// ===== ChoreQuest App =====
'use strict';

// ===== State =====
const state = {
  theme: 'light',
  adminToken: null,
  kids: [],
  chores: [],
  choreStatus: [],
  rewards: [],
  shoppingLists: [],
  currentList: null,
  shoppingItems: [],
  shoppingCategories: [],
  todos: [],
  events: [],
  eventsRaw: null,
  calendarOccurrences: [],
  upcomingOccurrences: [],
  shopMode: false,
  currentNote: null,
  notePreview: false,
  notesFilter: { folder: null, tag: null },
  notesSearch: '',
  shopMode: false,
  wakeLock: null,
  currentPage: 'chores',
  currentAdminPage: 'dashboard',
  appName: 'ChoreQuest',
  selectedKidForReward: null,
  isLoading: false,
  wheelProfiles: [],
  currentWheelProfileId: null,
  wheelOptions: [],
  wheelCurrentRotation: 0,
  spinning: false,
};

// ===== API =====
const api = {
  async req(method, path, body) {
    const opts = {
      method,
      headers: { 'Content-Type': 'application/json' },
      credentials: 'same-origin',
    };
    if (state.adminToken) opts.headers['X-Admin-Token'] = state.adminToken;
    if (method === 'POST' && (path === '/api/todos' || /^\/api\/shopping\/lists\/[^/]+\/items$/.test(path))) {
      const deviceID = localStorage.getItem('cq-push-device');
      if (deviceID) opts.headers['X-Push-Device'] = deviceID;
    }
    if (body !== undefined) opts.body = JSON.stringify(body);
    const res = await fetch(path, opts);
    const text = await res.text();
    let data = {};
    if (text) {
      try {
        data = JSON.parse(text);
      } catch (_) {
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
      }
    }
    if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
    return data;
  },
  get: (path) => api.req('GET', path),
  post: (path, body) => api.req('POST', path, body),
  put: (path, body) => api.req('PUT', path, body),
  del: (path) => api.req('DELETE', path),
};

let pushSubscription = null;
let pendingPushPage = null;

function pushDeviceID() {
  let id = localStorage.getItem('cq-push-device');
  if (!id) {
    const bytes = crypto.getRandomValues(new Uint8Array(16));
    id = Array.from(bytes, b => b.toString(16).padStart(2, '0')).join('');
    localStorage.setItem('cq-push-device', id);
  }
  return id;
}

function pushKeyBytes(key) {
  const raw = atob((key + '='.repeat((4 - key.length % 4) % 4)).replace(/-/g, '+').replace(/_/g, '/'));
  return Uint8Array.from(raw, c => c.charCodeAt(0));
}

function samePushKey(subscription, publicKey) {
  const actual = subscription.options.applicationServerKey;
  if (!actual) return false;
  const bytes = new Uint8Array(actual);
  const expected = pushKeyBytes(publicKey);
  return bytes.length === expected.length && bytes.every((b, i) => b === expected[i]);
}

function updatePushButton() {
  const button = document.getElementById('notification-toggle');
  if (!button) return;
  const enabled = !!pushSubscription;
  const label = enabled ? 'Disable notifications' : 'Enable notifications';
  button.textContent = enabled ? '🔔' : '🔕';
  button.title = label;
  button.setAttribute('aria-label', label);
  button.setAttribute('aria-pressed', String(enabled));
}

async function initialisePushNotifications() {
  updatePushButton();
  if (!('serviceWorker' in navigator)) return;
  const button = document.getElementById('notification-toggle');
  button.disabled = true;
  try {
    await navigator.serviceWorker.register('/sw.js');
    const registration = await navigator.serviceWorker.ready;
    if (location.protocol !== 'https:' || !window.isSecureContext || !('PushManager' in window) || !('Notification' in window)) return;
    const subscription = await registration.pushManager.getSubscription();
    if (!subscription) {
      const deviceID = localStorage.getItem('cq-push-device');
      if (deviceID) {
        await api.post('/api/push/unsubscribe', { device_id: deviceID });
        localStorage.removeItem('cq-push-device');
        toast('Notifications need to be enabled again on this device', 'warning');
      }
      return;
    }
    const { public_key } = await api.get('/api/push/public-key');
    if (!samePushKey(subscription, public_key)) {
      toast('Notifications need to be enabled again on this device', 'warning');
      return;
    }
    await api.post('/api/push/subscribe', { device_id: pushDeviceID(), subscription: subscription.toJSON(), subject: location.origin });
    pushSubscription = subscription;
    updatePushButton();
  } catch (e) {
    console.error('Notification setup failed:', e);
    toast('Could not set up notifications on this device', 'error');
  } finally {
    button.disabled = false;
  }
}

async function togglePushNotifications() {
  if (location.protocol !== 'https:' || !window.isSecureContext || !('serviceWorker' in navigator) || !('PushManager' in window) || !('Notification' in window)) {
    toast('Notifications require HTTPS and a supported browser. On iPhone, open the installed Home Screen app.', 'warning', 6000);
    return;
  }
  const button = document.getElementById('notification-toggle');
  if (button.disabled) return;
  button.disabled = true;
  try {
    if (pushSubscription) {
      await api.post('/api/push/unsubscribe', { device_id: pushDeviceID() });
      if (!await pushSubscription.unsubscribe()) throw new Error('Browser could not unsubscribe');
      pushSubscription = null;
      localStorage.removeItem('cq-push-device');
      updatePushButton();
      toast('Notifications disabled on this device', 'success');
      return;
    }
    const permission = await Notification.requestPermission();
    if (permission !== 'granted') {
      toast('Notification permission was not granted; check your device settings', 'warning', 6000);
      return;
    }
    await navigator.serviceWorker.register('/sw.js');
    const registration = await navigator.serviceWorker.ready;
    const { public_key } = await api.get('/api/push/public-key');
    let subscription = await registration.pushManager.getSubscription();
    if (subscription && !samePushKey(subscription, public_key)) {
      if (!await subscription.unsubscribe()) throw new Error('Browser could not replace the subscription');
      subscription = null;
    }
    if (!subscription) {
      subscription = await registration.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: pushKeyBytes(public_key) });
    }
    await api.post('/api/push/subscribe', { device_id: pushDeviceID(), subscription: subscription.toJSON(), subject: location.origin });
    pushSubscription = subscription;
    updatePushButton();
    toast('Notifications enabled on this device', 'success');
  } catch (e) {
    console.error('Changing notifications failed:', e);
    toast('Could not change notifications on this device', 'error');
  } finally {
    button.disabled = false;
  }
}

if ('serviceWorker' in navigator) {
  navigator.serviceWorker.addEventListener('message', e => {
    const page = e.data?.page;
    if (e.data?.type !== 'push-navigate' || !['todo', 'calendar', 'shopping'].includes(page)) return;
    if (document.getElementById('site-lock-screen')?.style.display !== 'none') {
      pendingPushPage = page;
      return;
    }
    if (document.getElementById('admin-app')?.style.display !== 'none') exitAdmin();
    if (document.getElementById('pin-screen')?.style.display !== 'none') cancelPin();
    showPage(page);
  });
}

// ===== Toast =====
function toast(msg, type = 'default', duration = 3000) {
  const icons = { success: '✅', error: '❌', warning: '⚠️', default: 'ℹ️' };
  const container = document.getElementById('toast-container');
  const el = document.createElement('div');
  el.className = `toast ${type}`;
  el.innerHTML = `<span>${icons[type] || icons.default}</span><span>${msg}</span>`;
  container.appendChild(el);
  requestAnimationFrame(() => { requestAnimationFrame(() => el.classList.add('show')); });
  setTimeout(() => {
    el.classList.remove('show');
    setTimeout(() => el.remove(), 400);
  }, duration);
}

// ===== Theme =====
const THEME_OPTIONS = [
  { id: 'light', label: 'Light', icon: '☀️' },
  { id: 'dark', label: 'Dark', icon: '🌙' },
  { id: 'ocean', label: 'Ocean', icon: '🌊' },
  { id: 'ocean-dark', label: 'Ocean Dark', icon: '🌊' },
  { id: 'forest', label: 'Forest', icon: '🌲' },
  { id: 'forest-dark', label: 'Forest Dark', icon: '🌲' },
];
let themeRevision = 0;

function resolveTheme(theme) {
  const selected = THEME_OPTIONS.find(option => option.id === theme);
  if (!selected) {
    console.warn('Unsupported theme:', theme);
    return THEME_OPTIONS[0];
  }
  return selected;
}

function applyTheme(theme) {
  const selected = resolveTheme(theme);
  themeRevision++;
  state.theme = selected.id;
  document.documentElement.setAttribute('data-theme', selected.id);
  const icon = document.getElementById('theme-toggle-icon');
  if (icon) icon.textContent = selected.icon;
  const adminIcon = document.getElementById('admin-theme-icon');
  if (adminIcon) adminIcon.textContent = selected.icon;
  for (const id of ['theme-toggle', 'admin-theme-toggle']) {
    const button = document.getElementById(id);
    if (button) {
      button.title = `Theme: ${selected.label}. Choose theme`;
      button.setAttribute('aria-label', button.title);
    }
  }
  try {
    localStorage.setItem('cq-theme', selected.id);
  } catch (e) {
    console.error('Could not save device theme:', e);
    toast('Could not save the theme on this device', 'error');
  }
}

function openThemePicker() {
  const body = `
    <p style="color:var(--text2);font-size:.875rem">Choose a theme for this device.</p>
    <div class="theme-options">
      ${THEME_OPTIONS.map(option => `
        <button class="btn btn-secondary theme-option${option.id === state.theme ? ' active' : ''}"
          aria-pressed="${option.id === state.theme}" onclick="chooseTheme('${option.id}')">
          <span class="theme-option-icon" aria-hidden="true">${option.icon}</span>
          <span>${option.label}</span>
          ${option.id === state.theme ? '<span class="theme-option-check" aria-hidden="true">✓</span>' : ''}
        </button>`).join('')}
    </div>`;
  createModal('theme-modal', 'Choose Theme', body, '');
}

function chooseTheme(theme) {
  applyTheme(theme);
  closeModal('theme-modal');
}

// ===== Navigation =====
function showPage(page) {
  state.currentPage = page;
  document.querySelectorAll('.page').forEach(p => p.classList.remove('active'));
  document.querySelectorAll('.nav-btn').forEach(b => b.classList.remove('active'));
  document.getElementById(`page-${page}`)?.classList.add('active');
  document.querySelector(`.nav-btn[data-page="${page}"]`)?.classList.add('active');

  if (page === 'chores') loadChores();
  if (page === 'rewards') loadRewards();
  if (page === 'shopping') loadShoppingLists();
  if (page === 'todo') loadTodos();
  if (page === 'chance') loadChance();
  if (page === 'notes') loadNotes();
  if (page === 'calendar') loadCalendar();
}

function showAdminPage(page) {
  state.currentAdminPage = page;
  document.querySelectorAll('.admin-page').forEach(p => p.classList.remove('active'));
  document.querySelectorAll('.admin-nav-item').forEach(b => b.classList.remove('active'));
  document.getElementById(`admin-page-${page}`)?.classList.add('active');
  document.querySelector(`.admin-nav-item[data-page="${page}"]`)?.classList.add('active');
  closeSidebar();

  const loaders = {
    dashboard: loadAdminDashboard,
    users: loadAdminUsers,
    kids: loadAdminKids,
    chores: loadAdminChores,
    rewards: loadAdminRewards,
    claims: loadAdminClaims,
    shopping: loadAdminShopping,
    recurring: loadAdminRecurring,
    database: loadAdminDatabase,
    settings: loadAdminSettings,
  };
  loaders[page]?.();
}

// ===== Modal =====
function openModal(id) {
  const overlay = document.getElementById(id);
  if (!overlay) return;
  overlay.classList.add('show');
  document.body.style.overflow = 'hidden';
}

function closeModal(id) {
  const overlay = document.getElementById(id);
  if (!overlay) return;
  overlay.classList.remove('show');
  document.body.style.overflow = '';
}

function createModal(id, title, bodyHTML, footerHTML) {
  let overlay = document.getElementById(id);
  if (overlay) overlay.remove();
  overlay = document.createElement('div');
  overlay.className = 'modal-overlay';
  overlay.id = id;
  overlay.innerHTML = `
    <div class="modal">
      <div class="modal-header">
        <span class="modal-title">${title}</span>
        <button class="btn btn-ghost btn-icon" onclick="closeModal('${id}')">
          ${svgIcon('x')}
        </button>
      </div>
      <div class="modal-body">${bodyHTML}</div>
      ${footerHTML ? `<div class="modal-footer">${footerHTML}</div>` : ''}
    </div>`;
  overlay.addEventListener('click', e => { if (e.target === overlay) closeModal(id); });
  document.body.appendChild(overlay);
  requestAnimationFrame(() => { requestAnimationFrame(() => openModal(id)); });
}

// ===== SVG Icons =====
function svgIcon(name, cls = '') {
  const icons = {
    check: `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.5" class="${cls}"><polyline points="20 6 9 17 4 12"/></svg>`,
    x: `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>`,
    plus: `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>`,
    pencil: `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><path d="M11 4H4a2 2 0 00-2 2v14a2 2 0 002 2h14a2 2 0 002-2v-7"/><path d="M18.5 2.5a2.121 2.121 0 013 3L12 15l-4 1 1-4 9.5-9.5z"/></svg>`,
    trash: `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 01-2 2H7a2 2 0 01-2-2V6m3 0V4a2 2 0 012-2h4a2 2 0 012 2v2"/></svg>`,
    star: `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>`,
    gift: `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><polyline points="20 12 20 22 4 22 4 12"/><rect x="2" y="7" width="20" height="5"/><line x1="12" y1="22" x2="12" y2="7"/><path d="M12 7H7.5a2.5 2.5 0 010-5C11 2 12 7 12 7z"/><path d="M12 7h4.5a2.5 2.5 0 000-5C13 2 12 7 12 7z"/></svg>`,
    cart: `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><circle cx="9" cy="21" r="1"/><circle cx="20" cy="21" r="1"/><path d="M1 1h4l2.68 13.39a2 2 0 002 1.61h9.72a2 2 0 002-1.61L23 6H6"/></svg>`,
    home: `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><path d="M3 9l9-7 9 7v11a2 2 0 01-2 2H5a2 2 0 01-2-2z"/><polyline points="9 22 9 12 15 12 15 22"/></svg>`,
    settings: `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 00.33 1.82l.06.06a2 2 0 010 2.83 2 2 0 01-2.83 0l-.06-.06a1.65 1.65 0 00-1.82-.33 1.65 1.65 0 00-1 1.51V21a2 2 0 01-4 0v-.09A1.65 1.65 0 009 19.4a1.65 1.65 0 00-1.82.33l-.06.06a2 2 0 01-2.83-2.83l.06-.06A1.65 1.65 0 004.68 15a1.65 1.65 0 00-1.51-1H3a2 2 0 010-4h.09A1.65 1.65 0 004.6 9a1.65 1.65 0 00-.33-1.82l-.06-.06a2 2 0 012.83-2.83l.06.06A1.65 1.65 0 009 4.68a1.65 1.65 0 001-1.51V3a2 2 0 014 0v.09a1.65 1.65 0 001 1.51 1.65 1.65 0 001.82-.33l.06-.06a2 2 0 012.83 2.83l-.06.06A1.65 1.65 0 0019.4 9a1.65 1.65 0 001.51 1H21a2 2 0 010 4h-.09a1.65 1.65 0 00-1.51 1z"/></svg>`,
    users: `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><path d="M17 21v-2a4 4 0 00-4-4H5a4 4 0 00-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 00-3-3.87"/><path d="M16 3.13a4 4 0 010 7.75"/></svg>`,
    clipboard: `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><path d="M16 4h2a2 2 0 012 2v14a2 2 0 01-2 2H6a2 2 0 01-2-2V6a2 2 0 012-2h2"/><rect x="8" y="2" width="8" height="4" rx="1" ry="1"/></svg>`,
    'bar-chart': `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><line x1="12" y1="20" x2="12" y2="10"/><line x1="18" y1="20" x2="18" y2="4"/><line x1="6" y1="20" x2="6" y2="16"/></svg>`,
    'refresh-cw': `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><polyline points="23 4 23 10 17 10"/><polyline points="1 20 1 14 7 14"/><path d="M3.51 9a9 9 0 0114.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0020.49 15"/></svg>`,
    'chevron-down': `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><polyline points="6 9 12 15 18 9"/></svg>`,
    menu: `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><line x1="3" y1="12" x2="21" y2="12"/><line x1="3" y1="6" x2="21" y2="6"/><line x1="3" y1="18" x2="21" y2="18"/></svg>`,
    'log-out': `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><path d="M9 21H5a2 2 0 01-2-2V5a2 2 0 012-2h4"/><polyline points="16 17 21 12 16 7"/><line x1="21" y1="12" x2="9" y2="12"/></svg>`,
    'shopping-bag': `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><path d="M6 2L3 6v14a2 2 0 002 2h14a2 2 0 002-2V6l-3-4z"/><line x1="3" y1="6" x2="21" y2="6"/><path d="M16 10a4 4 0 01-8 0"/></svg>`,
    'award': `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><circle cx="12" cy="8" r="7"/><polyline points="8.21 13.89 7 23 12 20 17 23 15.79 13.88"/></svg>`,
    'coin': `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><circle cx="12" cy="12" r="10"/><path d="M12 6v2m0 8v2M9.17 9.17C9.58 8.76 10.17 8.5 10.82 8.5c1.38 0 2.5 1.12 2.5 2.5 0 .83-.4 1.57-1.02 2.03l-1.3.97c-.42.32-.5.47-.5.5v.5"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>`,
    'clock': `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>`,
    backspace: `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><path d="M21 4H8l-7 8 7 8h13a2 2 0 002-2V6a2 2 0 00-2-2z"/><line x1="18" y1="9" x2="12" y2="15"/><line x1="12" y1="9" x2="18" y2="15"/></svg>`,
    'sun': `<svg fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" class="${cls}"><circle cx="12" cy="12" r="5"/><line x1="12" y1="1" x2="12" y2="3"/><line x1="12" y1="21" x2="12" y2="23"/><line x1="4.22" y1="4.22" x2="5.64" y2="5.64"/><line x1="18.36" y1="18.36" x2="19.78" y2="19.78"/><line x1="1" y1="12" x2="3" y2="12"/><line x1="21" y1="12" x2="23" y2="12"/><line x1="4.22" y1="19.78" x2="5.64" y2="18.36"/><line x1="18.36" y1="5.64" x2="19.78" y2="4.22"/></svg>`,
  };
  return icons[name] || `<svg viewBox="0 0 24 24" class="${cls}"><circle cx="12" cy="12" r="10" fill="currentColor" opacity=".2"/></svg>`;
}

// ===== Helpers =====
function escHtml(str) {
  return String(str).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');
}

function renderItemCreator(item) {
  return item.created_by_name ? `<span class="item-creator">Added by ${escHtml(item.created_by_name)}</span>` : '';
}

function resetDeleteConfirmation(btn) {
  clearTimeout(btn._confirmTimeout);
  btn.classList.remove('confirm-delete');
  if (btn.dataset.deleteTitle !== undefined) {
    btn.title = btn.dataset.deleteTitle;
    delete btn.dataset.deleteTitle;
  }
}

async function confirmDelete(btn, action, warning) {
  if (btn.classList.contains('confirm-delete')) {
    resetDeleteConfirmation(btn);
    btn.disabled = true;
    try {
      await action();
    } finally {
      btn.disabled = false;
    }
    return;
  }
  btn.dataset.deleteTitle = btn.title;
  btn.title = 'Click again to confirm';
  btn.classList.add('confirm-delete');
  if (warning) toast(warning, 'warning');
  btn._confirmTimeout = setTimeout(() => resetDeleteConfirmation(btn), 3000);
}

const DAY_NAMES = ['Sunday','Monday','Tuesday','Wednesday','Thursday','Friday','Saturday'];

// ===== Admin Sidebar =====
function openSidebar() {
  document.getElementById('admin-sidebar')?.classList.add('open');
  document.getElementById('admin-overlay')?.classList.add('show');
}
function closeSidebar() {
  document.getElementById('admin-sidebar')?.classList.remove('open');
  document.getElementById('admin-overlay')?.classList.remove('show');
}
