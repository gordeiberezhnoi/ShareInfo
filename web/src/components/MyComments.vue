<template>
  <div class="my-comments-page">

    <AppNavbar />

    <div class="my-comments-container">

      <div v-if="commentsNotFound" class="comments-not-found">
        <h2 class="not-found-title">Комментарии не найдены</h2>
        <p class="not-found-message">Произошла ошибка при загрузке комментариев или у вас нет доступа</p>
        <button @click="router.push('/')" class="btn-go-home">На главную</button>
      </div>

      <div v-else class="container">
        <h1 class="page-title">Мои комментарии</h1>

        <div v-if="loading" class="loading-state">Загрузка...</div>
        <div v-else-if="comments.length === 0" class="empty-state">
          У вас пока нет комментариев
        </div>
        <div v-else class="comments-list">
          <div v-for="comment in comments" :key="comment.id" class="comment-card">
            <div class="comment-header">
              <router-link :to="getPostUrl(comment)" class="post-link">
                {{ comment.post_title || 'Без названия' }}
              </router-link>
              <span class="comment-date">{{ formatDateTime(comment.created_at) }}</span>
            </div>
            
            <div class="comment-content">
              <p class="comment-text">{{ comment.content }}</p>
           
              <div v-if="comment.photo_link" class="comment-file">
                <a :href="getFileUrl(comment.photo_link)" download class="file-link">
                  <img src="@/assets/images/placeholders/file.svg" alt="Файл" class="file-icon" />
                  <span class="file-name">{{ getFileName(comment.photo_link) }}</span>
                </a>
              </div>
            </div>
            
            <div class="comment-actions">
              <button @click="editComment(comment)" class="btn-edit-comment">
                Редактировать
              </button>
              <button @click="deleteComment(comment)" class="btn-delete-comment">
                Удалить
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div v-if="showEditModal" class="modal-backdrop" @click.self="showEditModal = false">
      <div class="modal-edit-comment">
        <h2 class="modal-title">Редактировать комментарий</h2>
        
        <form @submit.prevent="handleUpdate" class="modal-form">
          <div class="form-group">
            <label class="form-label">Комментарий</label>
            <textarea
              v-model="editForm.content"
              class="form-textarea"
              rows="4"
              required
            ></textarea>
          </div>
          
          <div v-if="editForm.currentFile" class="form-group">
            <label class="form-label">Текущий файл:</label>
            <div class="current-file">
              <div class="file-info">
                <img src="@/assets/images/placeholders/file.svg" alt="Файл" class="file-icon-small" />
                <span class="file-name-small">{{ getFileName(editForm.currentFile) }}</span>
              </div>
              <button type="button" @click="removeFile" class="btn-remove-file">
                Удалить файл
              </button>
            </div>
          </div>
          
          <div class="form-group">
            <label class="form-label">
              {{ editForm.currentFile ? 'Заменить файл' : 'Прикрепить файл' }} (необязательно)
            </label>
            <input
              ref="fileInput"
              type="file"
              @change="handleFileSelect"
              accept=".pdf,.doc,.docx,.xls,.xlsx,.ppt,.pptx,.jpg,.jpeg,.png,.gif,.zip,.rar"
              style="display: none"
            />
            <button type="button" @click="$refs.fileInput.click()" class="btn-select-file">
              Выбрать файл
            </button>
            <p v-if="selectedFile" class="file-selected">Выбран: {{ selectedFile.name }}</p>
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
import { useRouter } from 'vue-router'
import { getMyComments, updateComment, deleteComment as deleteCommentAPI } from '@/api'
import AppNavbar from './AppNavbar.vue'

const router = useRouter()
const loading = ref(false)
const showEditModal = ref(false)
const comments = ref([])
const commentsNotFound = ref(false)
const selectedFile = ref(null)
const fileInput = ref(null)

const editForm = ref({
  id: null,
  content: '',
  currentFile: null
})

onMounted(async () => {
  await loadComments()
})

async function loadComments() {
  loading.value = true
  commentsNotFound.value = false
  try {
    const data = await getMyComments()
    comments.value = data.comments || []
  } catch (error) {
    console.error('Ошибка загрузки комментариев:', error)
    commentsNotFound.value = true
  } finally {
    loading.value = false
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

function getFileUrl(path) {
  if (!path) return ''
  return `/${path}`
}

function getFileName(path) {
  if (!path) return ''
  const parts = path.split('/')
  const filename = parts[parts.length - 1]
  const nameParts = filename.split('_')
  if (nameParts.length >= 3) {
    return nameParts.slice(2).join('_')
  }
  return filename
}

function getPostUrl(comment) {

  if (!comment.post_is_private && comment.post_username) {
    return `p/${comment.post_username}/${comment.post_link}`
  }
  return `/posts/${comment.post_link}`
}

function editComment(comment) {
  editForm.value = {
    id: comment.id,
    content: comment.content,
    currentFile: comment.photo_link || null
  }
  selectedFile.value = null
  showEditModal.value = true
}

function handleFileSelect(event) {
  const file = event.target.files[0]
  if (file) {
    if (file.size > 20 * 1024 * 1024) {
      alert('Файл превышает максимальный размер 20 МБ')
      return
    }
    selectedFile.value = file
  }
}

function removeFile() {
  if (confirm('Удалить прикрепленный файл?')) {
    editForm.value.currentFile = null
  }
}

async function handleUpdate() {
  try {
    loading.value = true
    
    const formData = new FormData()
    formData.append('content', editForm.value.content)
    
    if (!editForm.value.currentFile && !selectedFile.value) {
      formData.append('remove_file', 'true')
    }

    if (selectedFile.value) {
      formData.append('file', selectedFile.value)
    }
    
    await updateComment(editForm.value.id, formData)
    alert('Комментарий обновлен!')
    showEditModal.value = false
    selectedFile.value = null
    await loadComments()
  } catch (error) {
    console.error('Ошибка обновления комментария:', error)
    alert(error.response?.data?.error || 'Ошибка обновления комментария')
  } finally {
    loading.value = false
  }
}

async function deleteComment(comment) {
  if (!confirm('Удалить комментарий?')) return
  
  try {
    await deleteCommentAPI(comment.id)
    alert('Комментарий удален!')
    await loadComments()
  } catch (error) {
    console.error('Ошибка удаления комментария:', error)
    alert(error.response?.data?.error || 'Ошибка удаления комментария')
  }
}
</script>

<style scoped lang="scss">
@import "@/assets/styles/_variables.scss";
@import "@/assets/styles/_mixins.scss";

.my-comments-page {
  min-height: 100vh;
  background-color: $bg-primary;
}

.my-comments-container {
  max-width: 915px;
  margin: 0 auto;
  padding: 53px 60px 40px;
}


.comments-not-found {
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

.container {
  width: 100%;
  padding: 0px;
}

.page-title {
  font-family: $font-family-base;
  font-size: 34px;
  font-weight: $font-weight-bold;
  color: #000000;
  margin: 0 0 40px 0;
}

.loading-state,
.empty-state {
  text-align: center;
  padding: 60px 20px;
  color: $text-secondary;
  font-size: 16px;
}

.comments-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.comment-card {
  width: 80%;
  background-color: $bg-tertiary;
  border-radius: 12px;
  padding: 20px;
  transition: all $transition-base;
  
  &:hover {
    box-shadow: $shadow-md;
  }
}

.comment-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.post-link {
  font-family: $font-family-base;
  font-size: 18px;
  font-weight: $font-weight-bold;
  color: #0084FF;
  text-decoration: none;
  transition: all $transition-fast;
  
  &:hover {
    text-decoration: underline;
  }
}

.comment-date {
  font-family: $font-family-base;
  font-size: 14px;
  color: #5B5B5B;
}

.comment-content {
  margin-bottom: 16px;
}

.comment-text {
  font-family: $font-family-base;
  font-size: 16px;
  color: $text-primary;
  margin: 0 0 12px 0;
  white-space: pre-wrap;
}

.comment-file {
  margin-top: 12px;
}

.file-link {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  text-decoration: none;
  color: $text-primary;
  transition: all $transition-fast;
  
  &:hover {
    opacity: 0.7;
  }
}

.file-icon {
  width: 20px;
  height: 20px;
}

.file-name {
  font-family: $font-family-base;
  font-size: 14px;
  color: #5B5B5B;
}

.comment-actions {
  display: flex;
  gap: 12px;
}

.btn-edit-comment,
.btn-delete-comment {
  padding: 10px 24px;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
}

.btn-edit-comment {
  background-color: #FF9500;
  color: $bg-primary;
  
  &:hover {
    background-color: darken(#FF9500, 10%);
  }
}

.btn-delete-comment {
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

.modal-edit-comment {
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
  margin: 0 0 20px 0;
}

.modal-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.form-label {
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  color: #5B5B5B;
}

.form-textarea {
  width: 100%;
  padding: 12px;
  background-color: $bg-tertiary;
  border: 2px solid $bg-tertiary;
  border-radius: 7px;
  font-family: $font-family-base;
  font-size: 14px;
  color: $text-primary;
  resize: vertical;
  transition: all $transition-fast;
  box-sizing: border-box;
  
  &:focus {
    outline: none;
    border-color: $primary-color;
    background-color: $bg-primary;
  }
}

.current-file {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px;
  background-color: #F5F5F5;
  border-radius: 7px;
}

.file-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.file-icon-small {
  width: 20px;
  height: 20px;
}

.file-name-small {
  font-family: $font-family-base;
  font-size: 14px;
  color: #5B5B5B;
}

.btn-remove-file {
  padding: 8px 16px;
  background-color: #FF2C41;
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 13px;
  font-weight: $font-weight-normal;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  
  &:hover {
    background-color: darken(#FF2C41, 10%);
  }
}

.btn-select-file {
  padding: 10px 24px;
  background-color: #6A00FF;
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
    background-color: darken(#6A00FF, 10%);
  }
}

.file-selected {
  font-family: $font-family-base;
  font-size: 13px;
  color: #27AE60;
  margin: 0;
}

.modal-buttons {
  display: flex;
  gap: 12px;
  margin-top: 8px;
}

.btn-modal-save,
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

@media (max-width: 768px) {
  .comments-not-found {
    margin: 60px 20px;
    padding: 40px 30px;
  }
  
  .not-found-title {
    font-size: 24px;
  }
  
  .not-found-message {
    font-size: 14px;
  }
  
  .comment-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
  }

  
  .modal-edit-comment {
    width: 90%;
    max-width: 520px;
  }
}

@media (max-width: 560px) {
  .my-comments-container {
    padding: 20px;
  }

  .comment-card {
    width: 100%;
  }
}
</style>
