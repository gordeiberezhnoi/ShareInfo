<template>
  <div class="post-create-page">

    <AppNavbar />

    <div class="post-create-container">
      <div class="container">
        <h1 v-if="!isGuest" class="page-title">Создать пост</h1>
        <h1 v-if="isGuest" class="page-title">Создать гостевой приватный пост</h1>
        <form @submit.prevent="handleSubmit" class="create-form">
        
          <div v-if="isGuest" class="form-group">
            <label class="form-label">Ваше имя</label>
            <input
              v-model="formData.guest_name"
              type="text"
              class="form-input"
              placeholder="Введите ваше имя (обязательно для гостей)"
              required
            />
          </div>

          <div class="form-group">
            <label class="form-label">Заголовок</label>
            <input
              v-model="formData.title"
              type="text"
              class="form-input"
              placeholder="Введите заголовок (необязательно, до 200 символов)"
              maxlength="200"
            />
          </div>

          <div class="form-group">
            <label class="form-label">Контент</label>
            <textarea
              v-model="formData.content"
              class="form-textarea"
              placeholder="Введите текст поста"
              rows="8"
            ></textarea>
          </div>

          <div class="form-group">
            <div class="files-header">
              <span class="files-label">Прикрепить файлы (до 3 файлов, макс 20 MB каждый) - </span>
              <span class="files-count">Выбрано {{ selectedFiles.length }}/3</span>
            </div>
            
            <input
              ref="fileInput"
              type="file"
              @change="handleFileSelect"
              multiple
              accept=".pdf,.doc,.docx,.xls,.xlsx,.ppt,.pptx,.jpg,.jpeg,.png,.gif,.zip,.rar"
              style="display: none"
            />
            
            <button type="button" @click="$refs.fileInput.click()" class="btn-select-files">
              Выбрать файлы
            </button>
            
            <div class="files-info">
              <p class="files-allowed">Разрешены: документы (PDF, Word, Excel, PowerPoint), изображения, архивы</p>
              <p class="files-remaining">Можно выбрать ещё {{ 3 - selectedFiles.length }} файла</p>
            </div>

            <div v-if="selectedFiles.length > 0" class="selected-files">
              <h3 class="selected-files-title">Выбранные файлы:</h3>
              <div v-for="(file, index) in selectedFiles" :key="index" class="file-item">
                <div class="file-info">
                  <img src="@/assets/images/placeholders/file.svg" alt="Файл" class="file-icon" />
                  <div class="file-details">
                    <p class="file-name">{{ file.name }}</p>
                    <p class="file-size">{{ formatFileSize(file.size) }}</p>
                  </div>
                </div>
                <button type="button" @click="removeFile(index)" class="btn-remove-file">
                  Убрать
                </button>
              </div>
            </div>
          </div>

          <div class="form-group" :class="{'guest-style': isGuest, 'user-style': !isGuest}">
            <label v-if="!isGuest" class="checkbox-label">
              <input
                v-model="formData.is_private"
                type="checkbox"
                class="form-checkbox"
                :disabled="isGuest"
              />
              <span>Приватный пост</span>
            </label>
            <p v-if="!isGuest" class="form-hint">Приватные посты доступны только по ссылке</p>
          </div>

          <div class="form-group">
            <label class="form-label">Время жизни (часы)</label>
            <input
              v-model.number="formData.life_period"
              type="number"
              class="form-input"
              placeholder="Введите количество часов"
              min="0"
            />
            <p class="form-hint">Оставьте пустым для бессрочного поста</p>
          </div>


          <button type="submit" class="btn-create-post" :disabled="loading">
            {{ loading ? 'Создание...' : 'Создать пост' }}
          </button>
        </form>
      </div>
    </div>

    <div v-if="showPrivateModal" class="modal-backdrop" @click.self="closePrivateModal">
      <div class="modal-content">
        <h2 class="modal-title">Приватный пост создан!</h2>
        <p class="modal-text">Ваш пост доступен только по ссылке</p>
        
        <div class="modal-links">
          <div class="link-group">
            <label class="link-label">Ссылка для просмотра:</label>
            <div class="link-box">
              <a 
                :href="createdPost.view_link" 
                target="_blank"
                class="link-clickable"
              >
                {{ createdPost.view_link }}
              </a>
              <button @click="copyLink(createdPost.view_link)" class="btn-copy">
                Копировать
              </button>
            </div>
          </div>

          <div class="link-group">
            <label class="link-label">Токен для редактирования:</label>
            <div class="link-box">
              <input
                :value="createdPost.access_token"
                readonly
                class="link-input"
              />
              <button @click="copyLink(createdPost.access_token)" class="btn-copy">
                Копировать
              </button>
            </div>
          </div>
        </div>

        <button @click="closePrivateModal" class="btn-modal-close">
          Закрыть
        </button>
      </div>
    </div>

    <div v-if="showPublicModal" class="modal-backdrop" @click.self="closePublicModal">
      <div class="modal-content">
        <h2 class="modal-title">Публичный пост создан!</h2>
        <p class="modal-text">Ваш пост опубликован и доступен всем</p>
        
        <div class="modal-links">
          <div class="link-group">
            <label class="link-label">Ссылка на пост:</label>
            <div class="link-box">
              <a 
                :href="createdPost.view_link" 
                target="_blank"
                class="link-clickable"
              >
                {{ createdPost.view_link }}
              </a>
              <button @click="copyLink(createdPost.view_link)" class="btn-copy">
                Копировать
              </button>
            </div>
          </div>
        </div>

        <button @click="closePublicModal" class="btn-modal-close">
          Закрыть
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { createPost, getToken } from '@/api'
import AppNavbar from './AppNavbar.vue'

const router = useRouter()
const loading = ref(false)
const fileInput = ref(null)
const selectedFiles = ref([])
const showPrivateModal = ref(false)
const showPublicModal = ref(false)
const isAuthenticated = ref(false)

const isGuest = computed(() => !isAuthenticated.value)

onMounted(() => {

  isAuthenticated.value = !!getToken()

  if (isGuest.value) {
    formData.value.is_private = true
  }
})

const formData = ref({
  title: '',
  content: '',
  guest_name: '',
  is_private: false,
  life_period: null
})

const createdPost = ref({
  view_link: '',
  access_token: ''
})

function handleFileSelect(event) {
  const files = Array.from(event.target.files)

  if (selectedFiles.value.length + files.length > 3) {
    alert('Можно выбрать максимум 3 файла')
    return
  }

  for (const file of files) {
    if (file.size > 20 * 1024 * 1024) { 
      alert(`Файл "${file.name}" превышает максимальный размер 20 MB`)
      return
    }
  }
  
  selectedFiles.value.push(...files)

  event.target.value = ''
}

function removeFile(index) {
  selectedFiles.value.splice(index, 1)
}

function formatFileSize(bytes) {
  if (bytes === 0) return '0 Bytes'
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i]
}

async function handleSubmit() {
  try {
    loading.value = true

    const hasTitle = formData.value.title && formData.value.title.trim() !== ''
    const hasContent = formData.value.content && formData.value.content.trim() !== ''
    const hasFiles = selectedFiles.value.length > 0
    
    if (!hasTitle && !hasContent && !hasFiles) {
      alert('Пустой пост создать нельзя. Добавьте заголовок, контент или прикрепите файлы.')
      loading.value = false
      return
    }

    const formDataToSend = new FormData()
    
    if (formData.value.title) {
      formDataToSend.append('title', formData.value.title)
    }
    
    if (formData.value.content) {
      formDataToSend.append('content', formData.value.content)
    }

    if (isGuest.value && formData.value.guest_name) {
      formDataToSend.append('guest_name', formData.value.guest_name)
    }
    
    formDataToSend.append('is_private', formData.value.is_private)
    
    if (formData.value.life_period) {
      formDataToSend.append('life_period', formData.value.life_period)
    }

    selectedFiles.value.forEach((file, index) => {
      formDataToSend.append(`file${index + 1}`, file)
    })
    
    const response = await createPost(formDataToSend)
    
    const postLink = response.post_link || response.link
    createdPost.value.view_link = `${window.location.origin}/posts/${postLink}`
    createdPost.value.access_token = response.access_token || ''

    if (formData.value.is_private) {
      showPrivateModal.value = true
    } else {
      showPublicModal.value = true
    }

    formData.value = {
      title: '',
      content: '',
      guest_name: '',
      is_private: isGuest.value ? true : false,
      life_period: null
    }
    selectedFiles.value = []
    
  } catch (error) {
    console.error('Ошибка создания поста:', error)
    alert(error.response?.data?.error || 'Ошибка создания поста')
  } finally {
    loading.value = false
  }
}

function copyLink(text) {
  navigator.clipboard.writeText(text).catch(err => {
    console.error('Ошибка копирования:', err)
    alert('Не удалось скопировать')
  })
}

function closePrivateModal() {
  showPrivateModal.value = false
}

function closePublicModal() {
  showPublicModal.value = false
}
</script>

<style scoped lang="scss">
@import "@/assets/styles/_variables.scss";
@import "@/assets/styles/_mixins.scss";

.post-create-page {
  min-height: 100vh;
  background-color: $bg-primary;
}

.post-create-container {
  padding: 53px 20px 40px;
  
  .container {
    max-width: 634px;
    margin: 0 auto;
  }
}

.page-title {
  font-family: $font-family-heading;
  font-size: 34px;
  font-weight: $font-weight-bold;
  color: $text-primary; 
  margin: 0 0 25px 0;
}

.create-form {
  display: flex;
  flex-direction: column;
}

.form-group .user-style{
  margin-bottom: 25px;
}

.form-label {
  display: block;
  font-family: $font-family-base;
  font-size: 18px;
  font-weight: $font-weight-bold;
  color: $text-secondary; 
  margin-bottom: 9px;
}

.form-input,
.form-textarea {
  width: 100%;
  max-width: 634px;
  padding: 12px;
  background-color: $bg-tertiary; 
  border: 2px solid $bg-tertiary;
  border-radius: 7px;
  font-family: $font-family-base;
  font-size: 14px;
  color: $text-primary;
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

.form-textarea {
  resize: vertical;
  min-height: 150px;
}

.form-hint {
  font-family: $font-family-base;
  font-size: 14px;
  color: $text-secondary; 
  margin: 9px 0 0 0;
}

.form-hint-warning {
  color: $accent-color; 
  font-weight: $font-weight-bold;
}


.files-header {
  font-family: $font-family-base;
  font-size: 14px;
  margin-bottom: 9px;
}

.files-label {
  color: $text-secondary; 
}

.files-count {
  color: $success-color; 
  font-weight: $font-weight-bold;
}

.btn-select-files {
  padding: 10px 24px;
  background-color: $secondary-color; 
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  
  &:hover {
    background-color: darken($secondary-color, 10%);
  }
}

.files-info {
  margin-top: 15px;
}

.files-allowed {
  font-family: $font-family-base;
  font-size: 14px;
  color: $text-secondary; 
  margin: 0 0 5px 0;
}

.files-remaining {
  font-family: $font-family-base;
  font-size: 14px;
  color: $success-color; 
  margin: 0;
}


.selected-files {
  margin-top: 25px;
  margin-left: 25px;
}

.selected-files-title {
  font-family: $font-family-base;
  font-size: 18px;
  font-weight: $font-weight-bold;
  color: $text-secondary; 
  margin: 0 0 15px 0;
}

.file-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 0;
  border-bottom: 1px solid $border-color;
  
  &:last-child {
    border-bottom: none;
  }
}

.file-info {
  display: flex;
  align-items: center;
  gap: 12px;
}

.file-icon {
  width: 24px;
  height: 24px;
  flex-shrink: 0;
}

.file-details {
  display: flex;
  flex-direction: column;
}

.file-name {
  font-family: $font-family-base;
  font-size: 14px;
  color: $text-secondary; 
  margin: 0 0 4px 0;
}

.file-size {
  font-family: $font-family-base;
  font-size: 12px;
  color: $text-muted; 
  margin: 0;
}

.btn-remove-file {
  padding: 6px 16px;
  background: none;
  color: $secondary-color; 
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  border: none;
  cursor: pointer;
  transition: all $transition-fast;
  
  &:hover {
    color: darken($secondary-color, 10%);
    text-decoration: underline;
  }
}


.checkbox-label {
  display: flex;
  align-items: center;
  gap: 10px;
  font-family: $font-family-base;
  font-size: 16px;
  color: $text-primary;
  cursor: pointer;
  margin-bottom: 9px;
}

.form-checkbox {
  width: 18px;
  height: 18px;
  cursor: pointer;
  
  &:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
}


.btn-create-post {
  padding: 12px 32px;
  background-color: $accent-color; 
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 16px;
  font-weight: $font-weight-bold;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  align-self: flex-start;
  margin-top: 25px;
  
  &:hover:not(:disabled) {
    background-color: darken($accent-color, 10%);
  }
  
  &:disabled {
    opacity: 0.6;
    cursor: not-allowed;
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

.modal-content {
  width: 90%;
  max-width: 600px;
  background-color: $bg-primary;
  border-radius: 12px;
  padding: 40px;
  box-shadow: $shadow-xl;
}

.modal-title {
  font-family: $font-family-heading;
  font-size: 28px;
  font-weight: $font-weight-bold;
  color: $text-primary;
  margin: 0 0 20px 0;
  text-align: center;
}

.modal-text {
  font-family: $font-family-base;
  font-size: 16px;
  color: $text-secondary;
  margin: 0 0 30px 0;
  text-align: center;
}

.modal-links {
  display: flex;
  flex-direction: column;
  gap: 20px;
  margin-bottom: 30px;
}

.link-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.link-label {
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-bold;
  color: $text-secondary;
}

.link-box {
  display: flex;
  gap: 10px;
}

.link-input {
  flex: 1;
  padding: 10px;
  background-color: $bg-tertiary;
  border: 1px solid $border-color;
  border-radius: 7px;
  font-family: $font-family-base;
  font-size: 14px;
  color: $text-primary;
}

.link-clickable {
  flex: 1;
  padding: 10px;
  background-color: $bg-tertiary;
  border: 1px solid $border-color;
  border-radius: 7px;
  font-family: $font-family-base;
  font-size: 14px;
  color: $primary-color; 
  text-decoration: none;
  display: flex;
  align-items: center;
  word-break: break-all;
  transition: all $transition-fast;
  
  &:hover {
    background-color: darken($bg-tertiary, 5%);
    color: darken($primary-color, 10%);
    text-decoration: underline;
  }
  
  &:active {
    background-color: darken($bg-tertiary, 10%);
  }
}

.btn-copy {
  padding: 10px 20px;
  background-color: $primary-color;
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
    background-color: darken($primary-color, 10%);
  }
}

.btn-modal-close {
  width: 100%;
  padding: 12px;
  background-color: $accent-color;
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 16px;
  font-weight: $font-weight-bold;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  
  &:hover {
    background-color: darken($accent-color, 10%);
  }
}


@media (max-width: 768px) {
  .page-title {
    font-size: 28px;
  }
  
  .modal-content {
    padding: 30px 20px;
  }
  
  .link-box {
    flex-direction: column;
  }
  
  .link-clickable {
    font-size: 13px;
    padding: 8px;
  }
}
</style>
