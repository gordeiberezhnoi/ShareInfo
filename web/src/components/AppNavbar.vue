<template>
  <header class="app-navbar">
    <div class="navbar-container">
      <div class="header-content">
        <router-link to="/" class="logo">
          <img src="@/assets/images/logo.svg" alt="ShareInfo" class="logo-image" />
        </router-link>

        <nav v-if="isAuthenticated" class="nav-menu" :class="{ 'mobile-menu-open': isMobileMenuOpen, 'admin-menu': isAdmin }">
          <router-link v-if="isAdmin" to="/admin" class="nav-link nav-link-admin" @click="closeMobileMenu">Админ-панель</router-link>
          <router-link to="/posts" class="nav-link" @click="closeMobileMenu">Мои посты</router-link>
          <router-link to="/my-comments" class="nav-link" @click="closeMobileMenu">Мои комментарии</router-link>
          <router-link to="/folders" class="nav-link" @click="closeMobileMenu">Папки</router-link>
          <router-link to="/profile" class="nav-link" @click="closeMobileMenu">Профиль</router-link>
        </nav>

        <div v-if="isAuthenticated" class="nav-icons">
          <router-link to="/notifications" class="nav-link-icon notification-icon-wrapper">
            <img src="@/assets/images/placeholders/notification.svg" alt="Уведомления" class="icon-notification" />
            <span v-if="unreadCount > 0" class="notification-badge">{{ unreadCount }}</span>
          </router-link>
          <div class="logout-wrapper">
            <button @click="showLogoutModal = true" class="nav-link-icon">
              <img src="@/assets/images/placeholders/logout.svg" alt="Выход" class="icon-logout" />
            </button>

            <div v-if="showLogoutModal" class="logout-modal">
              <p class="logout-modal-text">Вы уверены, что хотите выйти?</p>
              <div class="logout-modal-buttons">
                <button @click="confirmLogout" class="btn-logout-yes">Да</button>
                <button @click="showLogoutModal = false" class="btn-logout-no">Нет</button>
              </div>
            </div>
          </div>
          <button @click="toggleMobileMenu" class="burger-menu" aria-label="Меню">
            <span class="burger-line"></span>
            <span class="burger-line"></span>
            <span class="burger-line"></span>
          </button>
        </div>

        <div v-else class="guest-actions">
          <router-link to="/auth" class="btn-login">Войти</router-link>
        </div>
      </div>
    </div>
  </header>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { logout, getToken, getUnreadCount, getIsAdmin, getMyProfile, setIsAdmin, getUsername, setUsername } from '@/api'

const router = useRouter()
const isMobileMenuOpen = ref(false)
const isAuthenticated = ref(false)
const isAdmin = ref(false)
const unreadCount = ref(0)
const showLogoutModal = ref(false)
let intervalId = null
let eventSource = null


onMounted(async () => {
  isAuthenticated.value = !!getToken()
  isAdmin.value = getIsAdmin()
  
  if (isAuthenticated.value) {

    await syncAdminStatus()
    
    await loadUnreadCount()

    connectSSE()

    intervalId = setInterval(loadUnreadCount, 30000)

    window.addEventListener('notifications-updated', loadUnreadCount)
  }

  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  if (intervalId) {
    clearInterval(intervalId)
  }
  if (eventSource) {
    eventSource.close()
  }
  window.removeEventListener('notifications-updated', loadUnreadCount)
  document.removeEventListener('click', handleClickOutside)
})

function connectSSE() {
  const token = getToken()
  if (!token) return

  if (eventSource) {
    eventSource.close()
  }
  
  eventSource = new EventSource(`/api/notifications/stream?token=${token}`)
  
  eventSource.onopen = () => {
    console.log('[SSE] Connected to notification stream')
  }
  
  eventSource.onmessage = (event) => {
    try {
      const notification = JSON.parse(event.data)
      console.log('[SSE] Received notification:', notification)

      unreadCount.value++
     
    } catch (error) {
      console.error('[SSE] Error parsing notification:', error)
    }
  }
  
  eventSource.onerror = (error) => {
    console.error('[SSE] Connection error:', error)

    if (eventSource) {
      eventSource.close()
      eventSource = null
    }
    
    
    setTimeout(() => {
      const currentToken = getToken()
      if (currentToken && isAuthenticated.value) {
        console.log('[SSE] Reconnecting...')
        connectSSE()
      }
    }, 5000)
  }
}

async function syncAdminStatus() {
  try {
    const profile = await getMyProfile()
    if (profile.is_admin !== undefined) {
      setIsAdmin(profile.is_admin)
      isAdmin.value = profile.is_admin
    }

    if (profile.login && !getUsername()) {
      setUsername(profile.login)
      console.log('[AppNavbar] Username synchronized:', profile.login)
    }
  } catch (error) {
    console.error('Ошибка синхронизации статуса админа:', error)
  }
}

async function loadUnreadCount() {
  try {
    const data = await getUnreadCount()
    unreadCount.value = data.unread_count || 0
  } catch (error) {
    console.error('Ошибка загрузки количества непрочитанных:', error)
  }
}

async function confirmLogout() {
  showLogoutModal.value = false
  
  try {

    if (eventSource) {
      eventSource.close()
      eventSource = null
    }
    
    await logout()
    
    
    if (router.currentRoute.value.path === '/') {
      window.location.reload()
    } else {
      router.push('/')
    }
  } catch (error) {
    console.error('Ошибка выхода:', error)
  }
}

function toggleMobileMenu() {
  isMobileMenuOpen.value = !isMobileMenuOpen.value
}

function closeMobileMenu() {
  isMobileMenuOpen.value = false
}

function handleClickOutside(event) {
  const logoutWrapper = event.target.closest('.logout-wrapper')
  if (!logoutWrapper && showLogoutModal.value) {
    showLogoutModal.value = false
  }
}
</script>

<style scoped lang="scss">
@import "@/assets/styles/_variables.scss";
@import "@/assets/styles/_mixins.scss";

.app-navbar {
  padding: 20px 60px;
  border-bottom: 1px solid $border-color;
  position: relative;
  z-index: 100;
  background-color: $bg-primary;
  
  .navbar-container {
    max-width: 960px;
    margin: 0 auto;
  }
  
  .header-content {
    display: flex;
    align-items: center;
    justify-content: space-between;
    position: relative;
  }
  
  .logo {
    flex-shrink: 0;
  }
  
  .logo-image {
    width: 85px;
    height: 53px;
  }
  
  .nav-menu {
    display: flex;
    align-items: center;
    gap: 23px;
    margin-left: 314px;
    position: relative;
    z-index: 1;
    
    &.admin-menu {
      margin-left: 189px;
    }
  }
  
  .nav-icons {
    display: flex;
    align-items: center;
    gap: 23px;
    margin-left: 48px;
    position: relative;
    z-index: 1;
  }
  
  .burger-menu {
    display: none;
    flex-direction: column;
    justify-content: space-between;
    width: 30px;
    height: 24px;
    background: none;
    border: none;
    cursor: pointer;
    padding: 0;
    
    .burger-line {
      width: 100%;
      height: 3px;
      background-color: $text-secondary;
      border-radius: 2px;
      transition: all $transition-fast;
    }
  }
  
  .nav-link {
    font-family: $font-family-base;
    font-size: 14px;
    font-weight: bold;
    color: $text-secondary;
    text-decoration: none;
    transition: color $transition-fast;
    white-space: nowrap;
    cursor: pointer;
    position: relative;
    z-index: 2;
    pointer-events: auto;
    
    &:hover,
    &.router-link-active {
      color: $primary-color;
    }
    
    &.nav-link-admin {
      color: $error-color; 
      
      &:hover,
      &.router-link-active {
        color: darken($error-color, 10%);
      }
    }
  }
  
  .nav-link-icon {
    background: none;
    border: none;
    cursor: pointer;
    padding: 0;
    display: flex;
    align-items: center;
    transition: opacity $transition-fast;
    flex-shrink: 0;
    
    &:hover {
      opacity: 0.7;
    }
  }
  
  .notification-icon-wrapper {
    position: relative;
  }
  
  .notification-badge {
    position: absolute;
    top: -5px;
    right: -10px;
    background-color: $error-color; 
    color: $bg-primary; 
    border-radius: 50%;
    padding: 2px 6px;
    font-size: 10px;
    font-weight: $font-weight-bold;
    min-width: 18px;
    text-align: center;
    line-height: 1.2;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
  }
  
  .icon-notification {
    width: 24px;
    height: 24px;
    flex-shrink: 0;
  }
  
  .icon-logout {
    width: 31px;
    height: 31px;
    flex-shrink: 0;
  }
}

.logout-wrapper {
  position: relative;
}

.logout-modal {
  position: absolute;
  top: calc(100% + 10px);
  right: 0;
  background-color: $bg-primary;
  border: 1px solid $border-color;
  border-radius: 12px;
  padding: 16px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  z-index: 1000;
  min-width: 220px;
  
  .logout-modal-text {
    font-family: $font-family-base;
    font-size: 14px;
    color: $text-primary;
    margin: 0 0 12px 0;
    text-align: center;
  }
  
  .logout-modal-buttons {
    display: flex;
    gap: 8px;
    justify-content: center;
  }
  
  .btn-logout-yes {
    background-color: #FF9500;
    color: $bg-primary;
    border: none;
    border-radius: 8px;
    padding: 8px 20px;
    font-family: $font-family-base;
    font-size: 14px;
    font-weight: $font-weight-bold;
    cursor: pointer;
    transition: all $transition-fast;
    
    &:hover {
      background-color: darken(#FF9500, 10%);
    }
  }
  
  .btn-logout-no {
    background-color: transparent;
    color: #5B5B5B;
    border: none;
    border-radius: 8px;
    padding: 8px 20px;
    font-family: $font-family-base;
    font-size: 14px;
    font-weight: $font-weight-bold;
    cursor: pointer;
    transition: all $transition-fast;
    
    &:hover {
      background-color: rgba(91, 91, 91, 0.1);
    }
  }
}

.guest-actions {
  margin-left: auto;
}

.btn-login {
  color: $text-secondary;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-bold;
  text-decoration: none;
  border-radius: 12px;
  display: inline-block;
  
}

@media (min-width: 1441px) {
  .app-navbar .nav-menu {
    margin-left: 314px;
    
    &.admin-menu {
      margin-left: 189px;
    }
  }
}

@media (max-width: 1440px) {
  .app-navbar .nav-menu {
    margin-left: 150px;
    
    &.admin-menu {
      margin-left: 100px;
    }
  }
}

@media (max-width: 1100px) {
  .app-navbar .nav-menu {
    margin-left: 50px;
    gap: 15px;
    
    &.admin-menu {
      margin-left: 30px;
    }
  }
}

@media (max-width: 768px) {
  .app-navbar {
    .nav-menu {
      position: fixed;
      top: 73px;
      left: 0;
      right: 0;
      background-color: $bg-primary;
      flex-direction: column;
      align-items: flex-start;
      padding: 20px;
      margin-left: 0;
      gap: 15px;
      box-shadow: $shadow-lg;
      transform: translateX(100%);
      transition: transform $transition-base;
      z-index: $z-index-dropdown;
      
      &.mobile-menu-open {
        transform: translateX(0);
      }
    }
    
    .nav-link {
      font-size: 16px;
      width: 100%;
      padding: 10px 0;
      border-bottom: 1px solid $border-color;
      
      &:last-child {
        border-bottom: none;
      }
    }
    
    .burger-menu {
      display: flex;
    }
    
    .nav-icons {
      margin-left: auto;
      gap: 15px;
    }
  }
}

@media (max-width: 560px) {
  .app-navbar {
    padding: 20px;
  }
}
</style>
