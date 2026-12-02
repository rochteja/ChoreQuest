const CACHE_NAME = 'chorequest-v20';
const STATIC_ASSETS = [
  '/',
  '/static/css/app.css',
  '/static/js/app.js',
  '/static/js/icons.js',
  '/static/js/chores-rewards.js',
  '/static/js/shopping.js',
  '/static/js/todos.js',
  '/static/js/wheel.js',
  '/static/js/notes.js',
  '/static/js/calendar.js',
  '/static/js/admin.js',
  '/static/js/admin-users.js',
  '/static/js/admin-shopping.js',
  '/static/icons/icon-192.png?v=2',
  '/static/icons/icon-512.png?v=2',
  '/manifest.json',
];

self.addEventListener('install', e => {
  e.waitUntil(
    caches.open(CACHE_NAME).then(cache =>
      Promise.allSettled(
        STATIC_ASSETS.map(url =>
          cache.add(url).catch(err => console.warn('SW cache miss:', url, err))
        )
      )
    ).then(() => self.skipWaiting())
  );
});

self.addEventListener('activate', e => {
  e.waitUntil(
    caches.keys().then(keys =>
      Promise.all(keys.filter(k => k !== CACHE_NAME).map(k => caches.delete(k)))
    ).then(() => self.clients.claim())
  );
});

self.addEventListener('fetch', e => {
  const url = new URL(e.request.url);
  if (url.pathname.startsWith('/api/')) {
    e.respondWith(
      fetch(e.request).catch(() => new Response(JSON.stringify({ error: 'offline' }), {
        status: 503,
        headers: { 'Content-Type': 'application/json' }
      }))
    );
    return;
  }
  e.respondWith(
    caches.match(e.request).then(cached => cached || fetch(e.request))
  );
});

self.addEventListener('push', e => {
  let payload;
  try {
    payload = e.data.json();
  } catch (err) {
    console.error('Invalid push notification:', err);
    payload = { title: 'ChoreQuest', body: 'You have a new update.' };
  }
  const page = ['todo', 'calendar', 'shopping'].includes(payload.page) ? payload.page : '';
  e.waitUntil(self.registration.showNotification(payload.title || 'ChoreQuest', {
    body: payload.body || '',
    icon: '/static/icons/icon-192.png?v=2',
    badge: '/static/icons/icon-192.png?v=2',
    data: { page },
  }));
});

self.addEventListener('notificationclick', e => {
  e.notification.close();
  const page = e.notification.data?.page || '';
  e.waitUntil(self.clients.matchAll({ type: 'window', includeUncontrolled: true }).then(async clients => {
    for (const client of clients) {
      if (new URL(client.url).origin === self.location.origin) {
        client.postMessage({ type: 'push-navigate', page });
        return client.focus();
      }
    }
    return self.clients.openWindow(page ? `/?page=${encodeURIComponent(page)}` : '/');
  }));
});