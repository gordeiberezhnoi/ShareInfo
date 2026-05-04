<template>
  <div class="public-profile-page">

    <AppNavbar />

    <div class="public-profile-container">
      <div v-if="loading" class="loading-state">Загрузка...</div>
      <div v-else-if="error" class="error-state">{{ error }}</div>
      
      <div v-else-if="user" class="profile-layout">

        <h1 class="page-title">Все посты ({{ posts.length }})</h1>
        
        <div class="profile-content">

          <aside class="profile-sidebar">
            <div class="profile-card">

              <div class="profile-avatar">
                <img 
                  v-if="user.photo_link" 
                  :src="user.photo_link" 
                  :alt="`${user.name} ${user.surname}`"
                  class="avatar-image"
                  @error="handleImageError"
                />
                <div v-else class="avatar-placeholder">
                  {{ getInitials(user.name, user.surname) }}
                </div>
              </div>
              
              <div class="profile-info-wrap">

                <h2 class="profile-name">{{ user.name }} {{ user.surname }}</h2>

                <p class="profile-username">@{{ user.login }}</p>

                <div v-if="isAdmin && (user.email || user.phone_number)" class="profile-admin-info">
                    <div v-if="user.email" class="info-item">
                    <img src="@/assets/images/placeholders/e-mail.svg" alt="Email" class="info-icon" />
                    <span class="info-value">{{ user.email }}</span>
                    </div>
                    <div v-if="user.phone_number" class="info-item">
                    <img src="@/assets/images/placeholders/phone.svg" alt="Телефон" class="info-icon" />
                    <span class="info-value">{{ user.phone_number }}</span>
                    </div>
                </div>
              </div>
            </div>
          </aside>

          <main class="posts-section">
            <div v-if="posts.length === 0" class="empty-state">
              У этого пользователя пока нет постов
            </div>


              <div v-for="post in posts" :key="post.id" class="post-card">
                <div class="post-header">
                  <div class="post-info">
                    <h3 class="post-title">{{ post.title || 'Без названия' }}</h3>
                    <p class="post-type">
                      {{ post.is_private ? '🔒 приватный' : '🌐 публичный' }}
                    </p>
                  </div>
                </div>
                
                <div class="post-meta">
                  <span class="post-date">Создан: {{ formatDateTime(post.created_at) }}</span>
                  <span v-if="post.archive_date" class="post-archive-date">
                    Архивация: {{ formatArchiveDate(post.archive_date) }}
                  </span>
                </div>
                
                <div class="post-actions">
                  <button @click="openPost(post)" class="btn-open-post">
                    Открыть
                  </button>
                  <button @click="showAddToFolderModal(post)" class="btn-add-to-folder">
                    Добавить в папку
                  </button>
                  <button @click="copyPostLink(post)" class="btn-copy-link" title="Копировать ссылку">
                    <img src="@/assets/images/placeholders/copy_post_link.svg" alt="Копировать ссылку" class="copy-icon" />
                  </button>
                </div>
              </div>
            
          </main>
        </div>
      </div>
    </div>

    <div v-if="showFolderModal" class="modal-backdrop" @click.self="showFolderModal = false">
      <div class="modal-add-to-folder">
        <h2 class="modal-title">Добавить пост в папку</h2>
        
        <div v-if="loadingFolders" class="loading-state">Загрузка папок...</div>
        <div v-else-if="folders.length === 0" class="empty-state">
          <p>У вас нет папок. Создайте папку сначала.</p>
          <button @click="goToFolders" class="btn-go-to-folders">Перейти к папкам</button>
        </div>
        <div v-else class="modal-form">
          <div class="form-group">
            <label class="form-label">Выберите папку:</label>
            <select v-model="selectedFolderId" class="form-select">
              <option value="">-- Выберите папку --</option>
              <option v-for="folder in folders" :key="folder.id" :value="folder.id">
                {{ folder.name }} {{ folder.is_private ? '🔒' : '🌐' }}
              </option>
            </select>
          </div>
          
          <div class="modal-buttons">
            <button @click="addToFolder" :disabled="!selectedFolderId" class="btn-modal-save">
              Добавить
            </button>
            <button @click="showFolderModal = false" class="btn-modal-cancel">
              Отмена
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { getProfile, getPublicUserPosts, getAllUserPosts, getIsAdmin, getFolders, addPostToFolder, getToken } from '@/api'
import AppNavbar from './AppNavbar.vue'

const router = useRouter()
const route = useRoute()
const username = route.params.username

const user = ref(null)
const posts = ref([])
const loading = ref(false)
const error = ref(null)
const showFolderModal = ref(false)
const selectedPost = ref(null)
const folders = ref([])
const selectedFolderId = ref('')
const loadingFolders = ref(false)

const isAdmin = ref(false)
const isAuthenticated = ref(false)

onMounted(async () => {
  isAdmin.value = getIsAdmin()
  isAuthenticated.value = !!getToken()
  await loadProfile()
})

async function loadProfile() {
  loading.value = true
  error.value = null
  
  try {

    const userResponse = await getProfile(username)

    if (!userResponse.photo_link || userResponse.photo_link === '') {
      userResponse.photo_link = 'http://shareinfo.ru/uploads/avatars/Default.jpg'
    }
    
    user.value = userResponse

    let postsResponse
    if (isAdmin.value) {
      postsResponse = await getAllUserPosts(username)
    } else {
      postsResponse = await getPublicUserPosts(username)
    }
    
    posts.value = postsResponse.posts || []
  } catch (err) {
    console.error('Ошибка загрузки профиля:', err)
    error.value = err.response?.data?.error || 'Пользователь не найден'
  } finally {
    loading.value = false
  }
}

function getInitials(name, surname) {
  const firstInitial = name ? name.charAt(0).toUpperCase() : ''
  const lastInitial = surname ? surname.charAt(0).toUpperCase() : ''
  return firstInitial + lastInitial || username.charAt(0).toUpperCase()
}

function handleImageError(event) {
  event.target.src = 'http://shareinfo.ru/uploads/avatars/Default.jpg'
}

function formatDateTime(dateString) {
  if (!dateString) return ''
  const date = new Date(dateString)

  const correctedDate = new Date(date.getTime() - 10800000)
  
  const day = String(correctedDate.getDate()).padStart(2, '0')
  const month = String(correctedDate.getMonth() + 1).padStart(2, '0')
  const year = correctedDate.getFullYear()
  const hours = String(correctedDate.getHours()).padStart(2, '0')
  const minutes = String(correctedDate.getMinutes()).padStart(2, '0')
  return `${day}.${month}.${year}, ${hours}:${minutes}`
}

function formatArchiveDate(dateString) {
  if (!dateString) return ''

  const date = new Date(dateString)
  const day = String(date.getDate()).padStart(2, '0')
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const year = date.getFullYear()
  const hours = String(date.getHours()).padStart(2, '0')
  const minutes = String(date.getMinutes()).padStart(2, '0')
  return `${day}.${month}.${year}, ${hours}:${minutes}`
}

function openPost(post) {
  if (post.is_private) {
    router.push(`/posts/${post.link}`)
  } else {
    router.push(`/p/${username}/${post.link}`)
  }
}

function showAddToFolderModal(post) {

  if (!isAuthenticated.value) {
    alert('Для добавления поста в папку необходимо авторизоваться')
    router.push('/auth')
    return
  }
  
  selectedPost.value = post
  selectedFolderId.value = ''
  showFolderModal.value = true
  loadFolders()
}

async function loadFolders() {
  loadingFolders.value = true
  try {
    const data = await getFolders()
    folders.value = data.folders || []
  } catch (error) {
    console.error('Ошибка загрузки папок:', error)
    alert('Ошибка загрузки папок')
  } finally {
    loadingFolders.value = false
  }
}

async function addToFolder() {
  if (!selectedFolderId.value || !selectedPost.value) {
    alert('Выберите папку')
    return
  }
  
  try {
    await addPostToFolder(selectedFolderId.value, selectedPost.value.id)
    alert('Пост добавлен в папку')
    showFolderModal.value = false
    selectedPost.value = null
    selectedFolderId.value = ''
  } catch (error) {
    console.error('Ошибка добавления в папку:', error)
    alert(error.response?.data?.error || 'Ошибка добавления в папку')
  }
}

function goToFolders() {
  showFolderModal.value = false
  router.push('/folders')
}

function copyPostLink(post) {
  let postUrl
  if (post.is_private) {
    postUrl = `${window.location.origin}/posts/${post.link}`
  } else {
    postUrl = `${window.location.origin}/p/${username}/${post.link}`
  }
  
  navigator.clipboard.writeText(postUrl).then(() => {
    alert('Ссылка скопирована в буфер обмена')
  }).catch(err => {
    console.error('Ошибка копирования:', err)
    alert('Не удалось скопировать ссылку')
  })
}
</script>

<style scoped lang="scss">
@import "@/assets/styles/_variables.scss";

.public-profile-page {
  min-height: 100vh;
  background-color: $bg-primary;
}

.public-profile-container {
  max-width: 835px;
  margin: 0 auto;
  padding: 10px 20px 40px;
}

.loading-state,
.error-state {
  text-align: center;
  padding: 60px 20px;
  font-family: $font-family-base;
  font-size: 16px;
}

.loading-state {
  color: $text-secondary;
}

.error-state {
  color: $error-color;
}

.page-title {
  font-family: $font-family-base;
  font-size: 34px;
  font-weight: $font-weight-bold;
  color: #000000;
  margin: 0 0 15px 0;
}

.profile-layout {
  width: 100%;
}

.profile-content {
  display: flex;
  justify-content: space-between;
  gap: 40px;
  align-items: flex-start;
}

.profile-sidebar {
  position: sticky;
  flex-shrink: 0;
  top: 80px;
}

.profile-card {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  text-align: center;
}

.profile-avatar {
  width: 120px;
  height: 120px;
  margin-bottom: 5px;
  border-radius: 50%;
  overflow: hidden;
  background-color: $bg-tertiary;
  display: flex;
  align-items: center;
  justify-content: center;
}

.avatar-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.avatar-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-family: $font-family-base;
  font-size: 32px;
  font-weight: $font-weight-bold;
  color: $text-secondary;
  background-color: $bg-tertiary;
}

.profile-info-wrap {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
}

.profile-name {
  font-family: $font-family-base;
  font-size: 18px;
  font-weight: $font-weight-bold;
  color: #000000;
  margin: 0 0 3px 0;
}

.profile-username {
  font-family: $font-family-base;
  font-size: 13px;
  color: #0084FF;
  margin: 0;
}

.profile-admin-info {
  margin-top: 18px;
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.info-item {
  display: flex;
  align-items: center;
  gap: 8px;

  border-radius: 7px;
}

.info-icon {
  width: 16px;
  height: 16px;
  flex-shrink: 0;
}

.info-value {
  font-family: $font-family-base;
  font-size: 13px;
  color: $text-secondary;
  word-break: break-word;
}

.posts-section {
  min-width: 470px;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.empty-state {
  text-align: center;
  padding: 60px 20px;
  color: $text-secondary;
  font-size: 16px;
}

.posts-grid {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.post-card {
  display:flex;
  flex-direction: column;


  background-color: $bg-tertiary;
  border-radius: 12px;
  padding: 20px;
  transition: all $transition-base;
  
  &:hover {
    box-shadow: $shadow-md;
  }
}

.post-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 12px;
}

.post-info {
  flex: 1;
}

.post-title {
  font-family: $font-family-base;
  font-size: 20px;
  font-weight: $font-weight-bold;
  color: #000000;
  margin: 0 0 8px 0;
}

.post-type {
  font-family: $font-family-base;
  font-size: 14px;
  color: #5B5B5B;
  margin: 0;
}

.post-meta {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-bottom: 16px;
}

.post-date,
.post-archive-date {
  font-family: $font-family-base;
  font-size: 14px;
  color: #5B5B5B;
}

.post-archive-date {
  color: #27AE60;
}

.post-actions {
  display: flex;
  gap: 12px;
  align-items: center;
  flex-wrap: wrap;
}

.btn-open-post,
.btn-add-to-folder {
  padding: 10px 24px;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
}

.btn-open-post {
  background-color: #FF9500;
  color: $bg-primary;
  
  &:hover {
    background-color: darken(#FF9500, 10%);
  }
}

.btn-add-to-folder {
  background-color: #6A00FF;
  color: $bg-primary;
  
  &:hover {
    background-color: darken(#6A00FF, 10%);
  }
}

.btn-copy-link {
  width: 32px;
  height: 32px;
  padding: 0;
  background: none;
  border: none;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all $transition-fast;
  
  &:hover {
    opacity: 0.7;
  }
}

.copy-icon {
  width: 24px;
  height: 24px;
}

.modal-backdrop {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background-color: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: $z-index-modal-backdrop;
}

.modal-add-to-folder {
  width: 520px;
  background-color: #FFFFFF;
  border-radius: 12px;
  padding: 22px 26px 41px 26px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
  max-height: 90vh;
  overflow-y: auto;
}

.modal-title {
  font-family: $font-family-base;
  font-size: 34px;
  font-weight: $font-weight-bold;
  color: #000000;
  margin: 0 0 12px 0;
}

.modal-subtitle {
  font-family: $font-family-base;
  font-size: 16px;
  color: #5B5B5B;
  margin: 0 0 20px 0;
}

.modal-form {
  margin-top: 20px;
}

.form-group {
  margin-bottom: 16px;
}

.form-label {
  display: block;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  color: #5B5B5B;
  margin-bottom: 8px;
}

.form-select {
  width: 100%;
  padding: 12px;
  background-color: $bg-tertiary;
  border: 2px solid $bg-tertiary;
  border-radius: 7px;
  font-family: $font-family-base;
  font-size: 14px;
  color: $text-primary;
  transition: all $transition-fast;
  box-sizing: border-box;
  
  &:focus {
    outline: none;
    border-color: $primary-color;
    background-color: $bg-primary;
  }
}

.loading-state,
.empty-state {
  text-align: center;
  padding: 20px;
  color: $text-secondary;
  font-size: 14px;
  
  p {
    margin: 0 0 16px 0;
  }
}

.btn-go-to-folders {
  padding: 12px 24px;
  background-color: #6A00FF;
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-bold;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  
  &:hover {
    background-color: darken(#6A00FF, 10%);
  }
}

.modal-buttons {
  display: flex;
  gap: 12px;
  margin-top: 24px;
}

.btn-modal-cancel {
  flex: 1;
  padding: 12px;
  font-family: $font-family-base;
  font-size: 16px;
  font-weight: $font-weight-bold;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  background-color: #5B5B5B;
  color: $bg-primary;
  
  &:hover {
    background-color: darken(#5B5B5B, 10%);
  }
}

.btn-modal-save {
  flex: 1;
  padding: 12px;
  font-family: $font-family-base;
  font-size: 16px;
  font-weight: $font-weight-bold;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  background-color: #0084FF;
  color: $bg-primary;
  
  &:hover:not(:disabled) {
    background-color: darken(#0084FF, 10%);
  }
  
  &:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
}

@media (max-width: 768px) {
  .profile-content {
    gap: 30px;
    justify-items: center;
  }
  
  .profile-sidebar {
    position: static;
    display: flex;
  }
  
  .page-title {
    font-size: 28px;
  }
  
  .post-actions {
    flex-wrap: wrap;
  }

  .profile-avatar {
    width: 120px;
    height: 120px
  }
  
  .profile-name {
    text-align: left;
  }

  .posts-section {
    display: flex;
    max-width: 470px;
    width: 100%;
    min-width: 0;
  }

  .posts-grid {
    width: 100%;
  }

  .post-card {
    display: flex;
    flex-direction: column;
    width: 100%;
  }
  
  .modal-add-to-folder {
    width: 90%;
    max-width: 520px;
  }
}

@media(max-width: 540px) {
  .app-navbar {
    padding-bottom: 0px;
  }

  .profile-sidebar {
    margin-bottom: 15px;
  }

  .profile-content {
    flex-direction: column;
    align-items: flex-start;
    gap: 0;
  }

  .profile-card {
    flex-direction: row;
  }

  .profile-avatar {
    max-width: 100px;
    max-height: 100px
  }

  .profile-info-wrap {
    margin-left: 20px;
  }

  .profile-username {
    margin: 0
  }

  .profile-username {
    margin-bottom: 10px;
  }

  .profile-admin-info {
    margin-top: 0;
    gap: 3px;
  }
}

</style>
