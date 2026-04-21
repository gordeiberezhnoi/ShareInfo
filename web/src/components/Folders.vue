<template>
  <div class="folders-page">
    <AppNavbar />

    <div class="folders-container">
      <div class="container">
        <div class="folders-layout">
          <div class="folders-sidebar">
            <h1 class="folders-title">Мои папки</h1>
            <button 
              @click="showCreateModal = true" 
              class="btn-create-folder"
              :disabled="loading"
            >
              {{ loading ? 'Загрузка...' : 'Создать папку' }}
            </button>
          </div>

          <div class="folders-list">
            <div v-if="folders.length === 0" class="empty-state">
              У вас пока нет папок
            </div>
            <div v-else class="folders-grid">
              <div v-for="folder in folders" :key="folder.id" class="folder-card">
                <div class="folder-info">
                  <h3 class="folder-name">{{ folder.name || 'Без названия' }}</h3>
                  <p class="folder-type">
                    {{ folder.is_private ? '🔒 приватная' : '🌐 публичная' }} папка
                  </p>
                  <button @click="openFolder(folder)" class="btn-open-folder">
                    Открыть
                  </button>
                </div>
                <button 
                  v-if="!folder.is_private" 
                  @click="copyFolderLink(folder)" 
                  class="btn-copy-link" 
                  title="Скопировать ссылку"
                >
                  <img src="@/assets/images/placeholders/copy_folder_link.svg" alt="Копировать ссылку" class="icon-copy" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div v-if="showCreateModal" class="modal-backdrop" @click.self="showCreateModal = false">
      <div class="modal-create-folder">
        <h2 class="modal-title">Создать папку</h2>
        
        <form @submit.prevent="handleCreateFolder" class="modal-form">
          <div class="form-group">
            <label class="form-label">Название папки</label>
            <input
              v-model="newFolder.name"
              type="text"
              class="form-input"
              placeholder="Введите название"
              required
            />
          </div>

          <div class="form-group">
            <label class="checkbox-label">
              <input
                v-model="newFolder.is_private"
                type="checkbox"
                class="form-checkbox"
              />
              <span>Приватная папка</span>
            </label>
          </div>

          <div class="modal-buttons">
            <button type="submit" class="btn-modal-save" :disabled="loading">
              {{ loading ? 'Создание...' : 'Создать' }}
            </button>
            <button type="button" @click="showCreateModal = false" class="btn-modal-cancel">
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
import { getFolders, createFolder } from '@/api'
import AppNavbar from './AppNavbar.vue'

const router = useRouter()
const loading = ref(false)
const showCreateModal = ref(false)
const folders = ref([])

const newFolder = ref({
  name: '',
  is_private: false
})

onMounted(async () => {
  await loadFolders()
})

async function loadFolders() {
  try {
    loading.value = true
    const data = await getFolders()
    folders.value = Array.isArray(data.folders) ? data.folders : (Array.isArray(data) ? data : [])
    console.log('Загружено папок:', folders.value)
  } catch (error) {
    console.error('Ошибка загрузки папок:', error)
    
    folders.value = []
  } finally {
    loading.value = false
  }
}

async function handleCreateFolder() {
  try {
    loading.value = true
    await createFolder(newFolder.value)
    alert('Папка успешно создана!')
    showCreateModal.value = false
    newFolder.value = { name: '', is_private: false }
    await loadFolders()
  } catch (error) {
    console.error('Ошибка создания папки:', error)
    alert(error.response?.data?.error || 'Ошибка создания папки')
  } finally {
    loading.value = false
  }
}

function openFolder(folder) {
  if (folder.is_private) {
    router.push(`/folders/p/${encodeURIComponent(folder.name)}`)
  } else {
    router.push(`/folders/${folder.username}/${encodeURIComponent(folder.name)}`)
  }
}

function copyFolderLink(folder) {
  if (folder.is_private) {
    alert('Приватной папкой нельзя поделиться')
    return
  }
  
  const link = `${window.location.origin}/folders/${folder.username}/${encodeURIComponent(folder.name)}`
  navigator.clipboard.writeText(link).then(() => {
    alert('Ссылка скопирована в буфер обмена!')
  }).catch(err => {
    console.error('Ошибка копирования:', err)
    alert('Не удалось скопировать ссылку')
  })
}
</script>

<style scoped lang="scss">
@import "@/assets/styles/_variables.scss";
@import "@/assets/styles/_mixins.scss";

.folders-page {
  min-height: 100vh;
  background-color: $bg-primary;
}


.folders-container {
  padding: 53px 60px 40px;
  
  .container {
    max-width: 915px;
    margin: 0 auto;
    padding: 0px;
  }
}

.folders-layout {
  display: flex;
  gap: 40px;
  align-items: flex-start;
  justify-content: space-between;
}


.folders-sidebar {
  display: flex;
  flex-direction: column;
  gap: 20px;
  flex-shrink: 0;
}

.folders-title {
  font-family: $font-family-heading;
  font-size: 34px;
  font-weight: $font-weight-bold;
  color: $text-primary; 
  margin: 0;
}

.btn-create-folder {
  padding: 12px 24px;
  background-color: $secondary-color;
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  
  &:hover:not(:disabled) {
    background-color: darken($secondary-color, 10%);
  }
  
  &:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
}


.folders-list {
  flex: 1;
  max-width: 470px;
}

.loading,
.empty-state {
  text-align: center;
  padding: 40px;
  color: $text-secondary;
  font-size: 16px;
}

.folders-grid {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.folder-card {
  position: relative;
  background-color: $bg-tertiary; 
  border-radius: 7px;
  padding: 13px 20px;
  width: 100%;
  max-width: 470px;
  min-height: 135px;
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
}

.folder-info {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.folder-name {
  font-family: $font-family-base;
  font-size: 20px;
  font-weight: $font-weight-normal;
  color: $text-primary; 
  margin: 0 0 8px 0;
}

.folder-type {
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  color: $text-secondary; 
  margin: 0 0 19px 0;
}

.btn-open-folder {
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
  align-self: flex-start;
  
  &:hover {
    background-color: darken($accent-color, 10%);
  }
}

.btn-copy-link {
  position: absolute;
  bottom: 13px;
  right: 20px;
  background: none;
  border: none;
  cursor: pointer;
  padding: 0;
  transition: opacity $transition-fast;
  
  &:hover {
    opacity: 0.7;
  }
}

.icon-copy {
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

.modal-create-folder {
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

@media (max-width: 560px) {
  .folders-layout {
    gap: 30px;

  }

  .folders-container {
    padding: 20px;
  }

  
  .modal-create-folder {
    width: 90%;
    padding: 30px;
  }

  .folder-card {
    position: relative;
    background-color: $bg-tertiary; 
    border-radius: 7px;
    padding: 13px 20px;
    width: 100%;
    max-width: 700px;
    min-width: 300px;
    min-height: 135px;
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
  }

  .folders-title {
    font-size: 26px;
  }

  .btn-create-folder {
    padding: 10px 16px;
  }
}

@media (max-width: 460px) {
  .folders-title {
    font-size: 26px;
  }

  .folders-layout {
    flex-direction: column;
    gap: 30px;
    align-items: center;
  }

  .folders-sidebar {
    flex-direction: row;
  }

  .btn-create-folder {
    padding: 10px 16px;
  }
}
</style>

