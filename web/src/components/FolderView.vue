<template>
  <div class="folder-view-page">

    <AppNavbar />


    <div class="folder-container">

      <div v-if="folderNotFound" class="folder-not-found">
        <h2 class="not-found-title">Папка не найдена</h2>
        <p class="not-found-message">Папка была удалена, является приватной или не существует</p>
        <button @click="router.push('/')" class="btn-go-home">На главную</button>
      </div>

      <div v-else class="container">
        <div class="folder-header">
          <h1 class="folder-title">{{ folder.name || 'Папка' }}</h1>
          <button 
            v-if="isAuthenticated" 
            @click="showEditModal = true" 
            class="btn-edit-folder"
          >
            Редактировать
          </button>
        </div>
        <div class="folder-layout">
          <div class="folder-sidebar">
            <p class="folder-posts-count">Посты в папке ({{ posts.length }})</p>
            <p class="folder-type-info">
              {{ folder.is_private ? '🔒 приватная' : '🌐 публичная' }}
            </p>
            <button 
              v-if="isAuthenticated" 
              @click="handleDeleteFolder" 
              class="btn-delete-folder"
            >
              Удалить папку
            </button>
          </div>

          <div class="posts-list">
            <div v-if="posts.length === 0" class="empty-state">
              В папке пока нет постов
            </div>
            <div v-else class="posts-grid">
              <div v-for="post in posts" :key="post.id" class="post-card">
                <div class="post-header">
                  <div class="post-info">
                    <h3 class="post-title">{{ post.title || 'Без названия' }}</h3>
                    <p class="post-type">
                      {{ post.is_private ? '🔒 приватный' : '🌐 публичный' }}
                    </p>
                  </div>
                  <span class="post-date">{{ formatDate(post.created_at) }}</span>
                </div>
                
                <div class="post-actions">
                  <button @click="openPost(post)" class="btn-open-post">
                    Открыть
                  </button>
                  <button 
                    v-if="isAuthenticated" 
                    @click="removePostFromFolder(post)" 
                    class="btn-remove-post"
                  >
                    Убрать
                  </button>
                  <button @click="copyPostLink(post)" class="btn-copy-post-link" title="Скопировать ссылку">
                    <img src="@/assets/images/placeholders/copy_post_link.svg" alt="Копировать ссылку" class="icon-copy-post" />
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div v-if="showEditModal" class="modal-backdrop" @click.self="showEditModal = false">
      <div class="modal-edit-folder">
        <h2 class="modal-title">Редактировать папку</h2>
        
        <form @submit.prevent="handleEditFolder" class="modal-form">
          <div class="form-group">
            <label class="form-label">Название папки</label>
            <input
              v-model="editForm.name"
              type="text"
              class="form-input"
              placeholder="Введите название"
              required
            />
          </div>

          <div class="form-group">
            <label class="checkbox-label">
              <input
                v-model="editForm.is_private"
                type="checkbox"
                class="form-checkbox"
              />
              <span>Приватная папка</span>
            </label>
          </div>

          <div class="modal-buttons">
            <button type="submit" class="btn-modal-save" :disabled="loading">
              {{ loading ? 'Сохранение...' : 'Сохранить' }}
            </button>
            <button type="button" @click="showEditModal = false" class="btn-modal-cancel">
              Отмена
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { getPrivateFolderPosts, getFolderByUserAndName, updateFolder, deleteFolder, removePostFromFolder as removePostAPI, getToken } from '@/api'
import AppNavbar from './AppNavbar.vue'

const router = useRouter()
const route = useRoute()
const loading = ref(false)
const showEditModal = ref(false)
const isAuthenticated = ref(false)
const folderNotFound = ref(false)

const folder = ref({
  id: null,
  name: '',
  is_private: false,
  username: ''
})

const posts = ref([])

const editForm = ref({
  name: '',
  is_private: false
})

onMounted(async () => {

  isAuthenticated.value = !!getToken()
  
  await loadFolderData()
})

async function loadFolderData() {
  try {
    loading.value = true
    folderNotFound.value = false
    if (route.params.folder_name && !route.params.username) {
      const folderName = route.params.folder_name
      const data = await getPrivateFolderPosts(folderName)
      folder.value = data.folder || data
      posts.value = data.posts || []
    } else if (route.params.username && route.params.folder_name) {
      const username = route.params.username
      const folderName = route.params.folder_name
      const data = await getFolderByUserAndName(username, folderName)
      folder.value = data.folder || data
      posts.value = data.posts || []
    }

    editForm.value = {
      name: folder.value.name,
      is_private: folder.value.is_private
    }
  } catch (error) {
    console.error('Ошибка загрузки папки:', error)
    folderNotFound.value = true
  } finally {
    loading.value = false
  }
}

async function handleEditFolder() {
  try {
    loading.value = true
    await updateFolder(folder.value.id, editForm.value)
    alert('Папка успешно обновлена!')
    showEditModal.value = false
    
    const oldName = folder.value.name
    const oldIsPrivate = folder.value.is_private
    
    await loadFolderData()

    if (editForm.value.name !== oldName || editForm.value.is_private !== oldIsPrivate) {
      if (editForm.value.is_private) {
        router.push(`/folders/p/${encodeURIComponent(editForm.value.name)}`)
      } else {
        router.push(`/folders/${folder.value.username}/${encodeURIComponent(editForm.value.name)}`)
      }
    }
  } catch (error) {
    console.error('Ошибка обновления папки:', error)
    alert(error.response?.data?.error || 'Ошибка обновления папки')
  } finally {
    loading.value = false
  }
}

async function handleDeleteFolder() {
  if (!confirm('Вы уверены, что хотите удалить эту папку?')) return
  
  try {
    await deleteFolder(folder.value.id)
    alert('Папка успешно удалена!')
    router.push('/folders')
  } catch (error) {
    console.error('Ошибка удаления папки:', error)
    alert(error.response?.data?.error || 'Ошибка удаления папки')
  }
}

async function removePostFromFolder(post) {
  if (!confirm('Убрать пост из папки?')) return
  
  try {
    await removePostAPI(folder.value.id, post.id)
    alert('Пост убран из папки!')
    await loadFolderData()
  } catch (error) {
    console.error('Ошибка удаления поста из папки:', error)
    alert(error.response?.data?.error || 'Ошибка удаления поста из папки')
  }
}

function openPost(post) {
  router.push(`/posts/${post.link}`)
}

function copyPostLink(post) {
  const link = `${window.location.origin}/posts/${post.link}`
  navigator.clipboard.writeText(link).then(() => {
    alert('Ссылка скопирована в буфер обмена!')
  }).catch(err => {
    console.error('Ошибка копирования:', err)
    alert('Не удалось скопировать ссылку')
  })
}

function formatDate(dateString) {
  if (!dateString) return ''
  const date = new Date(dateString)
  return date.toLocaleDateString('ru-RU', { day: '2-digit', month: '2-digit', year: 'numeric' })
}
</script>

<style scoped lang="scss">
@import "@/assets/styles/_variables.scss";
@import "@/assets/styles/_mixins.scss";

.folder-view-page {
  min-height: 100vh;
  background-color: $bg-primary;
}


.folder-container {
  padding: 33px 0px 40px;
  
  .container {
    max-width: 915px;
    margin: 0 auto;
    padding: 0 60px;
  }
}


.folder-not-found {
  max-width: 600px;
  margin: 100px auto;
  padding: 60px 40px;
  text-align: center;
  background-color: $bg-secondary;
  border-radius: 12px;
  box-shadow: $shadow-md;
}

.not-found-title {
  font-family: $font-family-heading;
  font-size: 32px;
  font-weight: $font-weight-bold;
  color: $text-primary;
  margin: 0 0 16px 0;
}

.not-found-message {
  font-family: $font-family-base;
  font-size: 16px;
  font-weight: $font-weight-normal;
  color: $text-secondary;
  margin: 0 0 32px 0;
  line-height: 1.5;
}

.btn-go-home {
  padding: 12px 32px;
  background-color: $accent-color;
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 16px;
  font-weight: $font-weight-normal;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  
  &:hover {
    background-color: darken($accent-color, 10%);
  }
}

.folder-layout {
  display: flex;
  gap: 40px;
  justify-content: space-between;
  align-items: flex-start;
}


.folder-sidebar {
  display: flex;
  flex-direction: column;
  gap: 18px;
  flex-shrink: 0;
  align-self: flex-start;
}

.folder-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
}

.folder-title {
  font-family: $font-family-heading;
  font-size: 34px;
  font-weight: $font-weight-bold;
  color: $text-primary; 
  margin: 0;
}

.btn-edit-folder {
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

.folder-posts-count {
  font-family: $font-family-base;
  font-size: 20px;
  font-weight: $font-weight-normal;
  color: $text-secondary; 
  margin: 0;
}

.folder-type-info {
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  color: $text-secondary; 
  margin: 0;
}

.btn-delete-folder {
  padding: 8px 20px;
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


.posts-list {
  flex: 1;
  width: 90%;
  margin-top: 40px;
}

.empty-state {
  text-align: center;
  padding: 40px;
  color: $text-secondary;
  font-size: 16px;
}

.posts-grid {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.post-card {
  position: relative;
  background-color: $bg-tertiary; 
  border-radius: 7px;
  padding: 13px 20px;
  width: 100%;
  max-width: 470px;
  min-height: 135px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
}

.post-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 19px;
}

.post-info {
  flex: 1;
}

.post-title {
  font-family: $font-family-base;
  font-size: 20px;
  font-weight: $font-weight-normal;
  color: $text-primary; 
  margin: 0 0 8px 0;
}

.post-type {
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  color: $text-secondary; 
  margin: 0;
}

.post-date {
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  color: $text-secondary; 
  white-space: nowrap;
}

.post-actions {
  display: flex;
  align-items: center;
  gap: 12px;
  position: relative;
}

.btn-open-post {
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
  
  &:hover {
    background-color: darken($accent-color, 10%);
  }
}

.btn-remove-post {
  padding: 8px 20px;
  background: none;
  color: $text-secondary; 
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  border: none;
  cursor: pointer;
  transition: all $transition-fast;
  
  &:hover {
    color: $error-color;
  }
}

.btn-copy-post-link {
  position: absolute;
  bottom: 0;
  right: 0;
  background: none;
  border: none;
  cursor: pointer;
  padding: 0;
  transition: opacity $transition-fast;
  
  &:hover {
    opacity: 0.7;
  }
}

.icon-copy-post {
  width: 24px;
  height: 20px;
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

.modal-edit-folder {
  width: 520px;
  background-color: $bg-primary;
  border-radius: 12px;
  padding: 40px;
  box-shadow: $shadow-xl;
}

.modal-title {
  font-family: $font-family-heading;
  font-size: 34px;
  font-weight: $font-weight-bold;
  color: $text-primary;
  margin: 0 0 30px 0;
}

.modal-form {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.form-label {
  font-family: $font-family-base;
  font-size: 13px;
  font-weight: $font-weight-normal;
  color: $text-primary;
}

.form-input {
  width: 100%;
  height: 32px;
  padding: 0 12px;
  background-color: $bg-tertiary;
  border: 1px solid transparent;
  border-radius: 7px;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-bold;
  color: $text-secondary;
  transition: all $transition-fast;
  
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

.checkbox-label {
  display: flex;
  align-items: center;
  gap: 10px;
  font-family: $font-family-base;
  font-size: 14px;
  color: $text-secondary;
  cursor: pointer;
}

.form-checkbox {
  width: 18px;
  height: 18px;
  cursor: pointer;
}

.modal-buttons {
  display: flex;
  gap: 16px;
  margin-top: 20px;
}

.btn-modal-save {
  padding: 10px 24px;
  background-color: $accent-color;
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 16px;
  font-weight: $font-weight-normal;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  
  &:hover:not(:disabled) {
    background-color: darken($accent-color, 10%);
  }
  
  &:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
}

.btn-modal-cancel {
  padding: 10px 24px;
  background-color: $bg-primary;
  color: $text-secondary;
  font-family: $font-family-base;
  font-size: 16px;
  font-weight: $font-weight-normal;
  border: 1px solid $border-color;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  
  &:hover {
    background-color: $bg-tertiary;
  }
}

@media (max-width: 768px) {
  .folder-not-found {
    margin: 60px 20px;
    padding: 40px 30px;
  }
  
  .not-found-title {
    font-size: 24px;
  }
  
  .not-found-message {
    font-size: 14px;
  }
  
  .folder-layout {
    flex-direction: column;
    gap: 0;
  }
  
  .folder-header {
    flex-direction: row;
    align-items: flex-start;
    margin-bottom: 20px;
  }
  
  .modal-edit-folder {
    width: 90%;
    padding: 30px;
  }
  
  .post-card {
    max-width: 100%;
  }
}

@media (max-width: 560px) {
  .folder-header {
    flex-direction: column;
    align-items: center;
  }
  .folder-container {
    .container {
      padding: 0 20px;
    }
  }
  .folder-title {
    text-align: center;
  }

  .folder-layout {
    align-items: flex-start;
  }

  .posts-list {
    width: 100%;
  }

  .post-card {
    width: 100%;
  }
}
</style>
