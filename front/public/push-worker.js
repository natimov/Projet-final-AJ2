self.addEventListener('push', (event) => {
  const message = event.data ? event.data.text() : 'Vous avez une nouvelle notification.'
  event.waitUntil(self.registration.showNotification('UpcycleConnect', { body: message, icon: '/favicon.ico' }))
})

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  event.waitUntil(clients.matchAll({ type: 'window', includeUncontrolled: true }).then((windows) => {
    if (windows.length) return windows[0].focus()
    return clients.openWindow('/')
  }))
})
