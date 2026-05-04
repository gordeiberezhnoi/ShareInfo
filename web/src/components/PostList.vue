<template>
  <div class="post-list-page">

    <AppNavbar />

    <div class="post-list-container">
      <div class="container">
        <div class="page-header">
          <h1 class="page-title">Мои посты</h1>
          <button @click="goToCreatePost" class="btn-create-post">
            Создать пост
          </button>
        </div>

        <div class="tabs">
          <button
            @click="activeTab = 'active'"
            :class="['tab-button', { active: activeTab === 'active' }]"
          >
            Активные ({{ activePosts.length }})
          </button>
          <button
            @click="activeTab = 'archived'"
            :class="['tab-button', { active: activeTab === 'archived' }]"
          >
            Архивированные ({{ archivedPosts.length }})
          </button>
        </div>
        <div v-if="activeTab === 'active'" class="posts-section">
          <div v-if="loading" class="loading-state">Загрузка...</div>
          <div v-else-if="activePosts.length === 0" class="empty-state">
            У вас нет активных постов
          </div>
          <div v-else class="posts-grid">
            <div v-for="post in activePosts" :key="post.id" class="post-card">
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
              </div>
            </div>
          </div>
        </div>

        <!-- Archived Posts -->
        <div v-if="activeTab === 'archived'" class="posts-section">
          <div v-if="loading" class="loading-state">Загрузка...</div>
          <div v-else-if="archivedPosts.length === 0" class="empty-state">
            У вас нет архивированных постов
          </div>
          <div v-else class="posts-grid">
            <div v-for="post in archivedPosts" :key="post.id" class="post-card archived">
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
                <span class="post-archived-date">Архивирован: {{ formatDateTime(post.deleted_at) }}</span>
              </div>
              
              <div class="post-actions">
                <button @click="activatePostModal(post)" class="btn-activate-post">
                  Активировать
                </button>
                <button @click="deletePermanently(post)" class="btn-delete-post">
                  Удалить навсегда
                </button>
              </div>
            </div>
          </div>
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

    <!-- Modal: Activate Post -->
    <div v-if="showActivateModal" class="modal-backdrop" @click.self="showActivateModal = false">
      <div class="modal-activate-post">
        <h2 class="modal-title">Активировать пост</h2>
        <p class="modal-subtitle">"{{ selectedPost?.title || 'Без названия' }}"</p>
        
        <form @submit.prevent="handleActivate" class="modal-form">
          <div class="form-group">
            <label class="form-label">Новый срок жизни (часы)</label>
            <input
              v-model.number="activateForm.life_period"
              type="number"
              min="1"
              class="form-input"
              placeholder="Оставьте пустым для бессрочного"
            />
            <p class="form-hint">Оставьте пустым для бессрочного поста</p>
          </div>
          
          <div class="modal-buttons">
            <button type="submit" class="btn-modal-save" :disabled="loading">
              {{ loading ? 'Активация...' : 'Активировать' }}
            </button>
            <button type="button" @click="showActivateModal = false" class="btn-modal-cancel">
              Отмена
            </button>
          </div>
        </form>
      </div>
    </div>

    <div v-if="showActivateResult" class="modal-backdrop" @click.self="showActivateResult = false">
      <div class="modal-activate-result">
        <h2 class="modal-title">Пост активирован!</h2>
        
        <div class="result-info">
          <div class="form-group">
            <label class="form-label"><strong>Новая ссылка на пост:</strong></label>
            <input
              v-model="activateResult.new_link"
              type="text"
              class="form-input copy-input"
              readonly
              @click="selectText"
            />
          </div>
          
          <div v-if="activateResult.new_token" class="token-warning">
            <p class="warning-text">ВАЖНО! Новый токен доступа:</p>
            <input
              v-model="activateResult.new_token"
              type="text"
              class="form-input copy-input"
              readonly
              @click="selectText"
            />
            <p class="warning-hint">
              Сохраните токен! Он нужен для редактирования и удаления поста.
            </p>
          </div>
        </div>
        
        <div class="modal-buttons">
          <button @click="goToActivatedPost" class="btn-modal-save">
            Перейти к посту
          </button>
          <button @click="showActivateResult = false" class="btn-modal-cancel">
            Закрыть
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getMyPosts, getMyArchivedPosts, getFolders, addPostToFolder, activatePost, deletePostPermanently, getToken } from '@/api'
import AppNavbar from './AppNavbar.vue'

const router = useRouter()
const loading = ref(false)
const loadingFolders = ref(false)
const activeTab = ref('active')
const showFolderModal = ref(false)
const showActivateModal = ref(false)
const showActivateResult = ref(false)

const activePosts = ref([])
const archivedPosts = ref([])
const folders = ref([])
const selectedPost = ref(null)
const selectedFolderId = ref('')

const activateForm = ref({
  life_period: null
})

const activateResult = ref({
  new_link: '',
  new_token: '',
  short_link: '' 
})

onMounted(async () => {
  await loadAllPosts()
})

async function loadAllPosts() {
  loading.value = true
  try {
    const [activeData, archivedData] = await Promise.all([
      getMyPosts(50, 0),
      getMyArchivedPosts(50, 0)
    ])
    
    activePosts.value = activeData.posts || []
    archivedPosts.value = archivedData.posts || []
  } catch (error) {
    console.error('Ошибка загрузки постов:', error)
    alert('Ошибка загрузки постов')
  } finally {
    loading.value = false
  }
}

async function loadFolders() {
  loadingFolders.value = true
  try {
    const data = await getFolders()
    folders.value = data.folders || []
  } catch (error) {
    console.error('Ошибка загрузки папок:', error)
  } finally {
    loadingFolders.value = false
  }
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
  if (!post.is_private && post.username) {

    router.push(`/p/${post.username}/${post.link}`)
  } else {
    router.push(`/posts/${post.link}`)
  }
}

function showAddToFolderModal(post) {
  selectedPost.value = post
  selectedFolderId.value = ''
  showFolderModal.value = true
  loadFolders()
}

async function addToFolder() {
  if (!selectedFolderId.value || !selectedPost.value) return
  
  try {
    await addPostToFolder(selectedFolderId.value, selectedPost.value.id)
    alert('Пост добавлен в папку')
    showFolderModal.value = false
  } catch (error) {
    console.error('Ошибка добавления в папку:', error)
    alert(error.response?.data?.error || 'Ошибка добавления в папку')
  }
}

function activatePostModal(post) {
  selectedPost.value = post
  activateForm.value.life_period = null
  showActivateModal.value = true
}

async function handleActivate() {
  try {
    loading.value = true
    const data = await activatePost(
      selectedPost.value.link,
      activateForm.value.life_period
    )
    
    const fullUrl = `${window.location.origin}/posts/${data.new_link}`
    
    activateResult.value = {
      new_link: fullUrl,
      new_token: data.new_token || '',
      short_link: data.new_link 
    }
    
    showActivateModal.value = false
    showActivateResult.value = true
    
    await loadAllPosts()
  } catch (error) {
    console.error('Ошибка активации поста:', error)
    alert(error.response?.data?.error || 'Ошибка активации поста')
  } finally {
    loading.value = false
  }
}

async function deletePermanently(post) {
  if (!confirm(`Удалить пост "${post.title || 'Без названия'}" навсегда? Это действие необратимо!`)) return
  
  try {
    await deletePostPermanently(post.link)
    alert('Пост удален навсегда')
    await loadAllPosts()
  } catch (error) {
    console.error('Ошибка удаления:', error)
    alert(error.response?.data?.error || 'Ошибка удаления')
  }
}

function goToActivatedPost() {
  const link = activateResult.value.short_link || activateResult.value.new_link
  router.push(`/posts/${link}`)
  showActivateResult.value = false
}

function goToCreatePost() {
  router.push('/posts/create')
}

function goToFolders() {
  showFolderModal.value = false
  router.push('/folders')
}

function selectText(event) {
  event.target.select()
}
</script>

<style scoped lang="scss">
@import "@/assets/styles/_variables.scss";
@import "@/assets/styles/_mixins.scss";

.post-list-page {
  min-height: 100vh;
  background-color: $bg-primary;
}

.post-list-container {
  max-width: 795px;
  margin: 0 auto;
  padding: 53px 0px 40px;
}

.container {
  width: 100%;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 40px;
}

.page-title {
  font-family: $font-family-base;
  font-size: 34px;
  font-weight: $font-weight-bold;
  color: #000000;
  margin: 0;
}

.btn-create-post {
  padding: 12px 32px;
  background-color: #FF9500;
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 16px;
  font-weight: $font-weight-bold;
  border: none;
  border-radius: 12px;
  cursor: pointer;
  transition: all $transition-base;
  
  &:hover {
    background-color: darken(#FF9500, 10%);
  }
}

.tabs {
  display: flex;
  gap: 40px;
  margin-bottom: 30px;
  border-bottom: 2px solid $border-color;
}

.tab-button {
  padding: 12px 0;
  background: none;
  border: none;
  font-family: $font-family-base;
  font-size: 20px;
  font-weight: $font-weight-normal;
  color: #5B5B5B;
  cursor: pointer;
  transition: all $transition-fast;
  position: relative;
  
  &.active {
    color: #0084FF;
    font-weight: $font-weight-bold;
    
    &::after {
      content: '';
      position: absolute;
      bottom: -2px;
      left: 0;
      right: 0;
      height: 2px;
      background-color: #0084FF;
    }
  }
  
  &:hover:not(.active) {
    color: #0084FF;
  }
}

.posts-section {
  margin-top: 30px;
}

.loading-state,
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
  background-color: $bg-tertiary;
  border-radius: 12px;
  padding: 20px;
  transition: all $transition-base;
  
  &.archived {
    opacity: 0.8;
  }
  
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
.post-archive-date,
.post-archived-date {
  font-family: $font-family-base;
  font-size: 14px;
  color: #5B5B5B;
}

.post-archive-date {
  color: #27AE60;
}

.post-archived-date {
  color: #FF9500;
}

.post-actions {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}

.btn-open-post,
.btn-add-to-folder,
.btn-activate-post,
.btn-delete-post {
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
}

.btn-add-to-folder {
  background-color: #6A00FF;
  color: $bg-primary;
  
  &:hover {
    background-color: darken(#6A00FF, 10%);
  }
}

.btn-activate-post {
  background-color: #FF9500;
  color: $bg-primary;
  
  &:hover {
    background-color: darken(#FF9500, 10%);
  }
}

.btn-delete-post {
  background-color: #6A00FF;
  color: $bg-primary;
  
  &:hover {
    background-color: darken(#6A00FF, 10%);
  }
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

.modal-add-to-folder,
.modal-activate-post,
.modal-activate-result {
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
  font-size: 18px;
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

.form-input,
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
  
  &::placeholder {
    color: $text-muted;
    font-weight: $font-weight-bold;
  }
  
  &:focus {
    outline: none;
    border-color: $primary-color;
    background-color: $bg-primary;
  }
}

.form-hint {
  font-family: $font-family-base;
  font-size: 12px;
  color: #5B5B5B;
  margin: 6px 0 0 0;
}

.copy-input {
  font-family: 'Courier New', monospace;
  font-size: 13px;
  background-color: #F5F5F5;
  cursor: pointer;
  user-select: all;
}

.modal-buttons {
  display: flex;
  gap: 12px;
  margin-top: 24px;
}

.btn-modal-save,
.btn-modal-cancel,
.btn-go-to-folders {
  flex: 1;
  padding: 12px;
  font-family: $font-family-base;
  font-size: 16px;
  font-weight: $font-weight-bold;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
}

.btn-modal-save {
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

.btn-modal-cancel {
  background-color: #5B5B5B;
  color: $bg-primary;
  
  &:hover {
    background-color: darken(#5B5B5B, 10%);
  }
}

.btn-go-to-folders {
  background-color: #6A00FF;
  color: $bg-primary;
  margin-top: 16px;
  
  &:hover {
    background-color: darken(#6A00FF, 10%);
  }
}

.result-info {
  margin: 20px 0;
}

.token-warning {
  margin-top: 20px;
  padding: 16px;
  background-color: #FFF3E0;
  border-radius: 7px;
  border-left: 4px solid #FF9500;
}

.warning-text {
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-bold;
  color: #FF9500;
  margin: 0 0 12px 0;
}

.warning-hint {
  font-family: $font-family-base;
  font-size: 12px;
  color: #5B5B5B;
  margin: 8px 0 0 0;
}

@media (max-width: 1100px) {
  .container {
    padding: 0px 60px;
  }
}

@media (max-width: 768px) {
  .page-header {
    flex-direction: column;
    gap: 20px;
    align-items: flex-start;
  }
  
  .tabs {
    gap: 20px;
  }
  
  .tab-button {
    font-size: 18px;
  }
  
  
  .modal-add-to-folder,
  .modal-activate-post,
  .modal-activate-result {
    width: 90%;
    max-width: 520px;
  }
}

@media (max-width: 560px) {
  .container {
    padding: 0px 20px;
  }
}
</style>
