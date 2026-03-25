<template>
  <div class="profile-page">
    <AppNavbar />
    <div class="profile-container">
      <div class="profile-info">
        <div class="avatar-large">
          <img 
            :src="profileData.photo_link" 
            alt="Аватар" 
            class="avatar-img"
            @error="handleImageError"
          />
        </div>
        
        <div class="profile-info-wrap">
          <div class="user-name">
          <h1 class="profile-name">{{ profileData.name }} {{ profileData.surname }}</h1>
          <p class="profile-username">@{{ profileData.login }}</p>
          </div>
          
          <div class="user-contacts">
            <div class="profile-field">
              <img src="@/assets/images/placeholders/birth_date.svg" alt="Дата рождения" class="field-icon" />
              <span class="field-text">{{ formatBirthDate(profileData.birthdate) }}</span>
            </div>

            <div class="profile-field">
              <img src="@/assets/images/placeholders/e-mail.svg" alt="Email" class="field-icon" />
              <a :href="`mailto:${profileData.email}`" class="field-link">{{ profileData.email }}</a>
            </div>
            <div v-if="profileData.phone_number" class="profile-field">
              <img src="@/assets/images/placeholders/phone.svg" alt="Телефон" class="field-icon" />
              <span class="field-link">{{ formatPhone(profileData.phone_number) }}</span>
            </div>
          </div>
        </div>
      </div>

      <div class="profile-edit">
        <div class="edit-header">
          <img src="@/assets/images/placeholders/update.svg" alt="Редактировать" class="edit-icon" />
          <h2 class="edit-title">Редактировать профиль</h2>
        </div>

        <form @submit.prevent="handleSave" class="edit-form">
          <div class="form-group">
            <label class="form-label">Никнейм</label>
            <input
              v-model="formData.login"
              type="text"
              class="form-input"
              disabled
            />
          </div>

          <div class="form-group">
            <label class="form-label">Имя</label>
            <input
              v-model="formData.name"
              type="text"
              class="form-input"
              :placeholder="profileData.name"
            />
          </div>

          <div class="form-group">
            <label class="form-label">Фамилия</label>
            <input
              v-model="formData.surname"
              type="text"
              class="form-input"
              :placeholder="profileData.surname"
            />
          </div>

          <div class="form-group">
            <label class="form-label">Фото профиля</label>
            <div class="photo-upload">
              <input
                type="file"
                @change="handlePhotoChange"
                accept="image/*"
                class="photo-input"
                id="photo-upload"
              />
              <label for="photo-upload" class="photo-label">Загрузить</label>
            </div>
          </div>

          <div class="form-group">
            <label class="form-label">Дата рождения</label>
            <input
              v-model="formData.birthdate"
              type="date"
              class="form-input"
            />
          </div>

          <div class="form-group">
            <label class="form-label">Номер телефона</label>
            <input
              v-model="formData.phone_number"
              type="tel"
              class="form-input"
              placeholder="+7 (999) 999-99-99"
            />
          </div>

          <div class="form-group">
            <label class="form-label">Электронная почта</label>
            <input
              v-model="formData.email"
              type="email"
              class="form-input"
              :placeholder="profileData.email"
            />
          </div>

          <div class="form-buttons">
            <button type="submit" class="btn-save" :disabled="loading">
              {{ loading ? 'Сохранение...' : 'Сохранить' }}
            </button>
            <button type="button" @click="showPasswordModal = true" class="btn-change-password">
              Сменить пароль
            </button>
            <button type="button" @click="handleDeleteAccount" class="btn-delete">
              Удалить аккаунт
            </button>
          </div>
        </form>
      </div>
    </div>

    <div v-if="showPasswordModal" class="modal-backdrop" @click.self="showPasswordModal = false">
      <div class="modal-password">
        <h2 class="modal-title">Сменить пароль</h2>
        
        <form @submit.prevent="handleChangePassword" class="modal-form">
          <div class="modal-field">
            <div class="password-wrapper">
              <input
                v-model="passwordForm.oldPassword"
                :type="showOldPassword ? 'text' : 'password'"
                placeholder="Старый пароль"
                class="modal-input"
                required
              />
              <button 
                type="button" 
                @click="showOldPassword = !showOldPassword" 
                class="password-toggle"
              >
                👁️
              </button>
            </div>
          </div>

          <div class="modal-field">
            <div class="password-wrapper">
              <input
                v-model="passwordForm.newPassword"
                :type="showNewPassword ? 'text' : 'password'"
                placeholder="Новый пароль (минимум 6 символов)"
                class="modal-input"
                minlength="6"
                required
              />
              <button 
                type="button" 
                @click="showNewPassword = !showNewPassword" 
                class="password-toggle"
              >
                👁️
              </button>
            </div>
          </div>
          <div class="modal-field">
            <div class="password-wrapper">
              <input
                v-model="passwordForm.confirmPassword"
                :type="showConfirmPassword ? 'text' : 'password'"
                placeholder="Подтвердите новый пароль"
                class="modal-input"
                required
              />
              <button 
                type="button" 
                @click="showConfirmPassword = !showConfirmPassword" 
                class="password-toggle"
              >
                👁️
              </button>
            </div>
          </div>
          <div class="modal-buttons">
            <button type="submit" class="btn-modal-save" :disabled="loading">
              {{ loading ? 'Сохранение...' : 'Сохранить' }}
            </button>
            <button type="button" @click="showPasswordModal = false" class="btn-modal-cancel">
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
import { getMyProfile, updateProfile, changePassword, deleteProfile, logout, removeToken, removeIsAdmin } from '@/api'
import AppNavbar from './AppNavbar.vue'

const router = useRouter()
const loading = ref(false)
const showPasswordModal = ref(false)
const showOldPassword = ref(false)
const showNewPassword = ref(false)
const showConfirmPassword = ref(false)

const profileData = ref({
  login: '',
  name: '',
  surname: '',
  email: '',
  phone_number: '',
  birthdate: '',
  photo_link: ''
})

const formData = ref({
  login: '',
  name: '',
  surname: '',
  email: '',
  phone_number: '',
  birthdate: '',
  photo: null
})

const passwordForm = ref({
  oldPassword: '',
  newPassword: '',
  confirmPassword: ''
})

onMounted(async () => {
  await loadProfile()
})

async function loadProfile() {
  try {
    const data = await getMyProfile()
    
    
    if (!data.photo_link || data.photo_link === '') {
      data.photo_link = 'http://localhost:8080/uploads/avatars/Default.jpg'
    }
    

    
    profileData.value = data
    formData.value = {
      login: data.login,
      name: '', 
      surname: '', 
      email: '',
      phone_number: data.phone_number,
      birthdate: data.birthdate && !data.birthdate.startsWith('0001-01-01') ? data.birthdate.split('T')[0] : '2000-01-01',
      photo: null
    }
    
  } catch (error) {
    console.error('Ошибка загрузки профиля:', error)
    alert('Ошибка загрузки профиля')
  }
}

function formatBirthDate(dateString) {
  if (!dateString || dateString === '0001-01-01T00:00:00Z' || dateString.startsWith('0001-01-01')) {
    return '1 января 2000'
  }
  
  const date = new Date(dateString)

  const months = ['января', 'февраля', 'марта', 'апреля', 'мая', 'июня', 
                  'июля', 'августа', 'сентября', 'октября', 'ноября', 'декабря']
  
  return `${date.getDate()} ${months[date.getMonth()]} ${date.getFullYear()}`
}

function handleImageError(event) {
  event.target.src = 'http://localhost:8080/uploads/avatars/Default.jpg'
}

function formatPhone(phone) {
  if (!phone) return 'Не указан'

  const cleaned = phone.replace(/\D/g, '')
  if (cleaned.length >= 11) {
    return `+${cleaned[0]} (${cleaned.slice(1, 4)}) ${cleaned.slice(4, 7)}-${cleaned.slice(7, 9)}-${cleaned.slice(9, 11)}`
  }
  return phone
}

function handlePhotoChange(event) {
  const file = event.target.files[0]
  if (file) {
    formData.value.photo = file
    const reader = new FileReader()
    reader.onload = (e) => {
      profileData.value.photo_link = e.target.result
    }
    reader.readAsDataURL(file)
  }
}

async function handleSave() {
  if (!confirm('Сохранить изменения профиля?')) return
  
  try {
    loading.value = true
    
    const data = new FormData()
    
    console.log('=== DEBUG: Сохранение профиля ===')
    console.log('formData.value:', formData.value)
    console.log('profileData.value:', profileData.value)

    if (formData.value.name && formData.value.name !== profileData.value.name) {
      console.log('Отправляем name:', formData.value.name)
      data.append('name', formData.value.name)
    }
    
    if (formData.value.surname && formData.value.surname !== profileData.value.surname) {
      console.log('Отправляем surname:', formData.value.surname)
      data.append('surname', formData.value.surname)
    } else {
      console.log('Surname НЕ отправляется:', {
        value: formData.value.surname,
        current: profileData.value.surname,
        isEmpty: !formData.value.surname,
        isEqual: formData.value.surname === profileData.value.surname
      })
    }
    
    if (formData.value.email && formData.value.email !== profileData.value.email) {
      console.log('Отправляем email:', formData.value.email)
      data.append('email', formData.value.email)
    }
    
    if (formData.value.phone_number !== profileData.value.phone_number) {
      console.log('Отправляем phone_number:', formData.value.phone_number)
      data.append('phone_number', formData.value.phone_number || '')
    }
    
    if (formData.value.birthdate) {
      console.log('Отправляем birthdate:', formData.value.birthdate)
      data.append('birthdate', formData.value.birthdate)
    }
    
    if (formData.value.photo) {
      console.log('Отправляем photo:', formData.value.photo.name)
      data.append('photo', formData.value.photo)
    }
    
    console.log('FormData entries:')
    for (let pair of data.entries()) {
      console.log(pair[0] + ': ' + pair[1])
    }
    
    await updateProfile(data)
    alert('Профиль успешно обновлен!')
    await loadProfile()
  } catch (error) {
    console.error('Ошибка сохранения:', error)
    console.error('Детали ошибки:', error.response?.data)
    alert(error.response?.data?.error || 'Ошибка сохранения профиля')
  } finally {
    loading.value = false
  }
}

async function handleChangePassword() {
  if (passwordForm.value.newPassword !== passwordForm.value.confirmPassword) {
    alert('Пароли не совпадают')
    return
  }
  
  if (passwordForm.value.newPassword.length < 6) {
    alert('Пароль должен содержать минимум 6 символов')
    return
  }
  
  try {
    loading.value = true
    
    await changePassword({
      old_password: passwordForm.value.oldPassword,
      new_password: passwordForm.value.newPassword
    })
    
    alert('Пароль успешно изменен!')
    showPasswordModal.value = false
    passwordForm.value = {
      oldPassword: '',
      newPassword: '',
      confirmPassword: ''
    }
  } catch (error) {
    console.error('Ошибка смены пароля:', error)
    alert(error.response?.data?.error || 'Ошибка смены пароля')
  } finally {
    loading.value = false
  }
}

async function handleDeleteAccount() {
  if (!confirm('Вы уверены, что хотите удалить аккаунт? Это действие необратимо!')) return
  
  try {
    await deleteProfile()
    removeToken()
    removeIsAdmin()
    alert('Аккаунт успешно удален')
    router.push('/')
  } catch (error) {
    console.error('Ошибка удаления аккаунта:', error)
    alert(error.response?.data?.error || 'Ошибка удаления аккаунта')
  }
}
</script>

<style scoped lang="scss">
.profile-page {
  min-height: 100vh;
  background-color: $bg-primary;
}


.profile-container {
  max-width: 915px;
  margin: 0 auto;
  padding: 33px 60px; 
  display: flex;
  justify-content: space-between;
  gap: 60px;
}


.profile-info {
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
}

.profile-info-wrap {
  display: flex;
  flex-direction: column;
}

.profile-info-wrap {
  display: flex;
  flex-direction: column;
}

.avatar-large {
  margin-bottom: 5px; 
}

.avatar-img {
  width: 191px;
  height: 191px;
  border-radius: 50%;
  object-fit: cover;
}

.profile-name {
  font-family: $font-family-heading;
  font-size: 18px;
  font-weight: $font-weight-bold;
  color: $text-primary; 
  margin: 0 0 5px 0; 
}

.profile-username {
  font-family: $font-family-base;
  font-size: 13px;
  font-weight: $font-weight-normal;
  color: $primary-color; 
  margin: 0 0 20px 0; 
}

.profile-field {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 10px; 
  
  &:first-of-type {
    margin-bottom: 10px; 
  }
}

.field-icon {
  width: 16px;
  height: 16px;
  flex-shrink: 0;
}

.field-text {
  font-family: $font-family-base;
  font-size: 13px;
  font-weight: $font-weight-normal;
  color: $text-secondary; 
}

.field-link {
  font-family: $font-family-base;
  font-size: 13px;
  font-weight: $font-weight-normal;
  color: $primary-color; 
  text-decoration: none;
  
  &:hover {
    text-decoration: underline;
  }
}


.profile-edit {
  max-width: 387px;
  flex-shrink: 0;
}

.edit-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 17px; 
}

.edit-icon {
  width: 20px;
  height: 20px;
}

.edit-title {
  font-family: $font-family-base;
  font-size: 18px;
  font-weight: $font-weight-normal;
  color: $text-primary;
  margin: 0;
}

.edit-form {
  max-width: 387px;
}

.form-group {
  margin-bottom: 15px; 
}

.form-label {
  display: block;
  font-family: $font-family-base;
  font-size: 13px;
  font-weight: $font-weight-normal;
  color: $text-primary; 
  margin-bottom: 5px;
}

.form-input {
  width: 100%;
  height: 30px;
  padding: 0 7px; 
  background-color: $bg-tertiary;
  border: 1px solid transparent;
  border-radius: 7px;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal; 
  color: $text-muted; 
  transition: all $transition-fast;
  
  &::placeholder {
    color: $text-muted; 
    font-weight: $font-weight-bold;
  }
  
  &:focus {
    outline: none;
    border-color: $primary-color; 
    background-color: $bg-primary; 
    color: $text-secondary; 
    font-weight: $font-weight-bold;
  }
  
  &:not(:placeholder-shown) {
    color: $text-secondary; 
    font-weight: $font-weight-bold;
  }
  
  &:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
}

.photo-upload {
  display: flex;
  align-items: center;
}

.photo-input {
  display: none;
}

.photo-label {
  display: inline-block;
  padding: 6px 16px;
  background-color: $secondary-color; 
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 13px;
  font-weight: $font-weight-normal;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  
  &:hover {
    background-color: darken($secondary-color, 10%);
  }
}

.form-buttons {
  display: flex;
  justify-content: center;
  gap: 12px;
  margin-top: 16px; 
  flex-wrap: wrap;
}

.btn-save {
  padding: 8px 12px;
  background-color: $accent-color; 
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 14px;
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

.btn-change-password {
  padding: 8px 12px;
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

.btn-delete {
  padding: 8px 12px;
  background-color: $error-color; 
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  
  &:hover {
    background-color: darken($error-color, 10%);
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

.modal-password {
  width: 520px;
  height: 384px;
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
  margin: 0 0 56px 0; 
}

.modal-form {
  display: flex;
  flex-direction: column;
}

.modal-field {
  margin-bottom: 15px;
}

.password-wrapper {
  position: relative;
  width: 100%;
}

.modal-input {
  width: 100%;
  height: 32px;
  padding: 0 40px 0 12px;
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

.password-toggle {
  position: absolute;
  right: 12px;
  top: 50%;
  transform: translateY(-50%);
  background: none;
  border: none;
  cursor: pointer;
  font-size: 16px;
  padding: 0;
  line-height: 1;
  transition: opacity $transition-fast;
  
  &:hover {
    opacity: 0.7;
  }
}

.modal-buttons {
  display: flex;
  gap: 16px;
  margin-top: 52px; 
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
  .profile-container {
    flex-direction: column;
    gap: 40px;
  }

  .profile-info {
    flex-direction: row;
  }

  .profile-edit {
    display: flex;
    flex-direction: column;
    min-width: 100%;
  }

  .profile-info, .profile-edit {
    padding: 0 40px;
  }

  .profile-info-wrap {
    margin-left: 30px;
  }

  .avatar-img {
    width: 155px;
    height: 155px;
  }
  
  .modal-password {
    width: 90%;
    height: auto;
    padding: 30px;
  }
}

@media (max-width: 560px) {
  .home-header .container,
  .hero-section .container,
  .features-section .container {
    max-width: 100%;
    padding: 0 20px;
  }

  .profile-container {
    padding: 20px;
  }

  .profile-info, .profile-edit {
    padding: 0;
  }
}

@media(max-width: 410px) {
  .profile-container {
    padding: 0 20px;
    gap: 20px
  }

  .form-buttons {
    flex-wrap: nowrap;
  }

  .avatar-img {
    width: 91px;
    height: 91px;
  }

  .profile-info {
    align-items: center;
    flex-direction: column;
  }

  .profile-info-wrap {
    margin-left: 0;
  }

  .user-contacts {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: 0 10px;
  }

  .user-name {
    display: flex;
    flex-direction: column;
    text-align: center;
    flex-shrink: 1;
    word-wrap: break-word;
    overflow-wrap: break-word;
    word-break: break-all;

    .profile-username {
      margin-bottom: 10px;
    }
  }
}
</style>