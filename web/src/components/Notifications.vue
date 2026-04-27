<template>
  <div class="notifications-page">

    <AppNavbar />

    <div class="notifications-container">
      <div class="container">
        <div class="notifications-header">
          <h1 class="notifications-title">Уведомления</h1>
          <button 
            v-if="unreadCount > 0" 
            @click="markAllAsRead" 
            class="btn-mark-all-read"
          >
            Отметить всё как прочитанное
          </button>
        </div>
        <div v-if="loading" class="loading-state">
          Загрузка...
        </div>
        <div v-else-if="error" class="error-state">
          {{ error }}
        </div>
        <div v-else-if="notifications.length === 0" class="empty-state">
          У вас пока нет уведомлений
        </div>
        <div v-else class="notifications-list">
          <div 
            v-for="notification in notifications" 
            :key="notification.id"
            :class="['notification-card', { 'unread': !notification.is_read }]"
          >
            <div class="notification-wrap">
              <div class="notification-icon">
                💬
              </div>
              <button 
                @click="deleteNotification(notification.id)" 
                class="btn-delete-notification"
              >
                Удалить
              </button>
            </div>

            <div class="notification-content">
              <p v-if="notification.type === 'post_expiring'" class="notification-message">
                Ваш пост 
                <router-link 
                  v-if="notification.post_link" 
                  :to="`/posts/${notification.post_link}`" 
                  class="notification-post-title"
                >
                  {{ extractPostTitle(notification.message) }}
                </router-link>
                <span v-else class="notification-post-title-plain">
                  {{ extractPostTitle(notification.message) }}
                </span>
                 скоро будет архивирован
              </p>
              <p v-else class="notification-message">
                {{ notification.message }}
                <router-link 
                  v-if="notification.type === 'new_comment' && notification.post_link" 
                  :to="`/posts/${notification.post_link}`" 
                  class="notification-link"
                >
                  (открыть пост)
                </router-link>
              </p>
              
              <p 
                v-if="notification.comment_preview" 
                :class="['notification-preview', { 'unread': !notification.is_read }]"
              >
                "{{ notification.comment_preview }}"
              </p>
              <p class="notification-time">{{ formatTime(notification.created_at) }}</p>
            </div>

            <!-- <button 
              @click="deleteNotification(notification.id)" 
              class="btn-delete-notification"
            >
              Удалить
            </button> -->
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { 
  getNotifications, 
  getUnreadCount, 
  markNotificationAsRead, 
  markAllNotificationsAsRead, 
  deleteNotification as deleteNotificationAPI 
} from '@/api'
import AppNavbar from './AppNavbar.vue'

const router = useRouter()
const loading = ref(false)
const error = ref(null)
const notifications = ref([])
const unreadCount = ref(0)
const currentTime = ref(Date.now())
let updateTimer = null

onMounted(async () => {
  await loadNotifications()
  await loadUnreadCount()

  updateTimer = setInterval(() => {
    currentTime.value = Date.now()
  }, 60000)
})

onUnmounted(() => {
  if (updateTimer) {
    clearInterval(updateTimer)
  }
})

async function loadNotifications() {
  loading.value = true
  error.value = null
  try {
    const data = await getNotifications()
    notifications.value = data.notifications || []
  } catch (err) {
    console.error('Ошибка загрузки уведомлений:', err)
    error.value = err.response?.data?.error || 'Не удалось загрузить уведомления'
  } finally {
    loading.value = false
  }
}

async function loadUnreadCount() {
  try {
    const data = await getUnreadCount()
    unreadCount.value = data.unread_count || 0
  } catch (err) {
    console.error('Ошибка загрузки счетчика:', err)
  }
}

async function markAsRead(notificationId) {
  try {
    await markNotificationAsRead(notificationId)
    const notification = notifications.value.find(n => n.id === notificationId)
    if (notification) {
      notification.is_read = true
    }
    unreadCount.value = Math.max(0, unreadCount.value - 1)
    window.dispatchEvent(new CustomEvent('notifications-updated'))
  } catch (err) {
    console.error('Ошибка отметки уведомления:', err)
    alert(err.response?.data?.error || 'Не удалось отметить уведомление')
  }
}

async function markAllAsRead() {
  try {
    await markAllNotificationsAsRead()
    notifications.value.forEach(n => n.is_read = true)
    unreadCount.value = 0
    window.dispatchEvent(new CustomEvent('notifications-updated'))
    
  } catch (err) {
    console.error('Ошибка отметки всех уведомлений:', err)
    alert(err.response?.data?.error || 'Не удалось отметить уведомления')
  }
}

async function deleteNotification(notificationId) {
  if (!confirm('Удалить это уведомление?')) {
    return
  }

  try {
    await deleteNotificationAPI(notificationId)
    const index = notifications.value.findIndex(n => n.id === notificationId)
    if (index !== -1) {
      const wasUnread = !notifications.value[index].is_read
      notifications.value.splice(index, 1)
      if (wasUnread) {
        unreadCount.value = Math.max(0, unreadCount.value - 1)
        window.dispatchEvent(new CustomEvent('notifications-updated'))
      }
    }
  } catch (err) {
    console.error('Ошибка удаления уведомления:', err)
    alert(err.response?.data?.error || 'Не удалось удалить уведомление')
  }
}

function formatTime(dateString) {
  if (!dateString) return ''

  const now = currentTime.value
  const date = new Date(dateString)

  if (isNaN(date.getTime())) {
    console.error('[formatTime] Invalid date:', dateString)
    return ''
  }

  const diffMs = now - date.getTime() + 10800000

  if (diffMs < 0) {
    console.warn('[formatTime] Notification time is in the future:', dateString, 'diffMs:', diffMs)
    return '1 минуту назад'
  }
  
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMs / 3600000)
  const diffDays = Math.floor(diffMs / 86400000)

  if (diffMins < 1) return '1 минуту назад'
  if (diffMins === 1) return '1 минуту назад'
  if (diffMins < 60) return `${diffMins} мин назад`
  if (diffHours === 1) return '1 час назад'
  if (diffHours < 24) return `${diffHours} ч назад`
  if (diffDays === 1) return '1 день назад'
  if (diffDays < 7) return `${diffDays} дн назад`

  return date.toLocaleString('ru-RU', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}

function extractPostTitle(message) {
  const match = message.match(/"([^"]+)"/)
  return match ? match[1] : ''
}

</script>

<style scoped lang="scss">
@import "@/assets/styles/_variables.scss";
@import "@/assets/styles/_mixins.scss";

.notifications-page {
  min-height: 100vh;
  background-color: $bg-primary;
}


.notifications-container {
  padding: 33px 60px 40px;
  
  .container {
    max-width: 674px;
    margin: 0 auto;
    padding: 0;
  }
}

.notifications-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  margin-bottom: 40px;
}

.notifications-title {
  font-family: $font-family-heading;
  font-size: 28px;
  font-weight: $font-weight-bold;
  color: $text-primary;
  margin: 0;
}

.btn-mark-all-read {
  padding: 8px 20px;
  background-color: $accent-color;
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  white-space: nowrap;
  
  &:hover {
    background-color: darken($accent-color, 10%);
  }
}


.loading-state,
.error-state,
.empty-state {
  text-align: center;
  padding: 40px;
  font-family: $font-family-base;
  font-size: 16px;
  color: $text-secondary;
}

.error-state {
  color: $error-color;
}

.notifications-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.notification-card {
  position: relative;
  background-color: $bg-primary; 
  border-radius: 12px;
  padding: 20px;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 16px;
  transition: all $transition-base;
  
  &.unread {
    background-color: $bg-tertiary; 
  }
}

.notification-wrap {
  display: flex;
}

.notification-icon {
  flex-shrink: 0;
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 32px;
}

.notification-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.notification-message {
  font-family: $font-family-base;
  font-size: 16px;
  font-weight: $font-weight-normal;
  color: $text-primary; 
  margin: 0;
  
  :deep(.notification-link) {
    color: $primary-color; 
    text-decoration: none;
    font-weight: $font-weight-bold;
    transition: color $transition-fast;
    
    &:hover {
      color: darken($primary-color, 10%);
      text-decoration: underline;
    }
  }
}

.notification-post-title {
  color: #27AE60; 
  text-decoration: none;
  font-weight: $font-weight-bold;
  transition: color $transition-fast;
  
  &:hover {
    color: darken(#27AE60, 10%);
    text-decoration: underline;
  }
}

.notification-post-title-plain {
  color: #27AE60; 
  font-weight: $font-weight-bold;
}

.notification-preview {
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  color: $text-secondary;
  font-style: italic;
  margin: 0;
  padding-left: 12px;
  border-left: 3px solid $text-muted; 
  
  &.unread {
    border-left-color: $primary-color; 
  }
}

.notification-time {
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  color: $text-secondary; 
  margin: 0;
}

.btn-delete-notification {
  margin: 4px 0 0 10px;
  flex-shrink: 0;
  padding: 6px 21px;
  background-color: $secondary-color; 
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  align-self: flex-start;
  
  &:hover {
    background-color: darken($secondary-color, 10%);
  }
}


@media (max-width: 768px) {
  .notification-card {

    gap: 12px;
  }
  .btn-delete-notification {
    width: 96px;
    height: 27px;
  }
}

@media (max-width: 560px) {
  .notifications-header {
    flex-direction: column;
    align-items: flex-start;
  }

  .notifications-container {
      padding: 33px 20px 40px;
  }

  .notification-card {
    flex-direction: column;
  }
}
</style>