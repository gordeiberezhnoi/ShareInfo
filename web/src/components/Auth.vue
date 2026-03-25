<template>
  <div class="auth-page">
    <!-- Navbar -->
    <header class="auth-header">
      <div class="container">
        <div class="header-content">
          <router-link to="/" class="logo">
            <img src="@/assets/images/logo.svg" alt="ShareInfo" class="logo-image" />
          </router-link>
        </div>
      </div>
    </header>

    <!-- Auth Form -->
    <div class="auth-container">
      <!-- Tabs -->
      <div class="auth-tabs">
        <button 
          @click="mode = 'login'" 
          :class="['tab-button', { active: mode === 'login' }]"
        >
          Вход
        </button>
        <button 
          @click="mode = 'register'" 
          :class="['tab-button', { active: mode === 'register' }]"
        >
          Регистрация
        </button>
      </div>

      <!-- Title -->
      <h1 class="auth-title">{{ mode === 'login' ? 'Вход' : 'Регистрация' }}</h1>

      <!-- Login Form -->
      <form v-if="mode === 'login'" @submit.prevent="handleLogin" class="auth-form">
        <div class="form-field">
          <input
            v-model="loginForm.login"
            type="text"
            placeholder="Логин или e-mail"
            :class="['input-field', { 'input-error': errorMessage }]"
            required
          />
          <div v-if="errorMessage" class="field-error">{{ errorMessage }}</div>
        </div>

        <div class="form-field">
          <div class="password-wrapper">
            <input
              v-model="loginForm.password"
              :type="showPassword ? 'text' : 'password'"
              placeholder="Пароль"
              class="input-field"
              required
            />
            <button 
              type="button" 
              @click="showPassword = !showPassword" 
              class="password-toggle"
            >
              👁️
            </button>
          </div>
        </div>

        <button type="submit" class="btn-submit" :disabled="loading">
          {{ loading ? 'Загрузка...' : 'Войти' }}
        </button>
      </form>


      <!-- Register Form -->
      <form v-if="mode === 'register'" @submit.prevent="handleRegister" class="auth-form">
        <div class="form-field">
          <input
            v-model="registerForm.login"
            type="text"
            placeholder="Логин (3-30 символов, только буквы и цифры)"
            :class="['input-field', { 'input-error': validationErrors.login }]"
            required
          />
          <div v-if="validationErrors.login" class="field-error">{{ validationErrors.login }}</div>
        </div>

        <div class="form-field">
          <input
            v-model="registerForm.email"
            type="email"
            placeholder="E-mail"
            :class="['input-field', { 'input-error': validationErrors.email }]"
            required
          />
          <div v-if="validationErrors.email" class="field-error">{{ validationErrors.email }}</div>
        </div>

        <div class="form-field">
          <input
            v-model="registerForm.name"
            type="text"
            placeholder="Имя (минимум 2 символа)"
            :class="['input-field', { 'input-error': validationErrors.name }]"
            required
          />
          <div v-if="validationErrors.name" class="field-error">{{ validationErrors.name }}</div>
        </div>

        <div class="form-field">
          <input
            v-model="registerForm.surname"
            type="text"
            placeholder="Фамилия (минимум 2 символа)"
            :class="['input-field', { 'input-error': validationErrors.surname }]"
            required
          />
          <div v-if="validationErrors.surname" class="field-error">{{ validationErrors.surname }}</div>
        </div>

        <div class="form-field">
          <div class="password-wrapper">
            <input
              v-model="registerForm.password"
              :type="showPassword ? 'text' : 'password'"
              placeholder="Пароль (минимум 6 символов)"
              :class="['input-field', { 'input-error': validationErrors.password }]"
              required
            />
            <button 
              type="button" 
              @click="showPassword = !showPassword" 
              class="password-toggle"
            >
              👁️
            </button>
          </div>
          <div v-if="validationErrors.password" class="field-error">{{ validationErrors.password }}</div>
        </div>

        <!-- Checkboxes -->
        <div class="checkboxes">
          <label class="checkbox-label">
            <input type="checkbox" v-model="registerForm.agreePersonalData" required />
            <span>
              Согласен с 
              <a href="/docs/personal-data-policy.pdf" target="_blank" class="link">
                политикой обработки персональных данных
              </a>
            </span>
          </label>

          <label class="checkbox-label">
            <input type="checkbox" v-model="registerForm.agreePrivacy" required />
            <span>
              Согласен с 
              <a href="/docs/privacy-policy.pdf" target="_blank" class="link">
                политикой конфиденциальности
              </a>
            </span>
          </label>
        </div>

        <button 
          type="submit" 
          :class="['btn-submit', { 'btn-submit-disabled': !canRegister }]" 
          :disabled="loading || !canRegister"
        >
          {{ loading ? 'Загрузка...' : 'Зарегистрироваться' }}
        </button>
      </form>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, computed } from 'vue'
import { useRouter } from 'vue-router'
import { login, register } from '@/api'

const router = useRouter()
const mode = ref('login') // 'login' или 'register' - по умолчанию вход
const showPassword = ref(false)
const loading = ref(false)
const errorMessage = ref('')
const errorField = ref('') // 'login' или 'email' - поле с ошибкой
const validationErrors = ref({
  login: '',
  email: '',
  name: '',
  surname: '',
  password: ''
})

// Проверка, можно ли зарегистрироваться (оба чекбокса отмечены)
const canRegister = computed(() => {
  return registerForm.value.agreePersonalData && registerForm.value.agreePrivacy
})

// Очищаем ошибку при переключении режима
watch(mode, () => {
  errorMessage.value = ''
  errorField.value = ''
  validationErrors.value = {
    login: '',
    email: '',
    name: '',
    surname: '',
    password: ''
  }
})

const loginForm = ref({
  login: '',
  password: ''
})

const registerForm = ref({
  login: '',
  email: '',
  name: '',
  surname: '',
  password: '',
  agreePersonalData: false,
  agreePrivacy: false
})

// Очищаем ошибки при изменении полей
watch(() => registerForm.value.login, () => {
  if (validationErrors.value.login) validationErrors.value.login = ''
})
watch(() => registerForm.value.email, () => {
  if (validationErrors.value.email) validationErrors.value.email = ''
})
watch(() => registerForm.value.name, () => {
  if (validationErrors.value.name) validationErrors.value.name = ''
})
watch(() => registerForm.value.surname, () => {
  if (validationErrors.value.surname) validationErrors.value.surname = ''
})
watch(() => registerForm.value.password, () => {
  if (validationErrors.value.password) validationErrors.value.password = ''
})

async function handleLogin() {
  try {
    loading.value = true
    errorMessage.value = ''
    errorField.value = ''
    
    await login({
      login: loginForm.value.login,
      password: loginForm.value.password
    })
    
    router.push('/profile') // Редирект на профиль
  } catch (error) {
    console.error('Ошибка входа:', error)
    errorMessage.value = error.response?.data?.error || 'Ошибка входа. Проверьте данные.'
    errorField.value = 'login'
  } finally {
    loading.value = false
  }
}

// Валидация формы регистрации
function validateRegisterForm() {
  validationErrors.value = {
    login: '',
    email: '',
    name: '',
    surname: '',
    password: ''
  }
  
  let isValid = true
  
  // Валидация логина (3-30 символов, только буквы и цифры)
  if (registerForm.value.login.length < 3 || registerForm.value.login.length > 30) {
    validationErrors.value.login = 'Логин должен содержать от 3 до 30 символов'
    isValid = false
  } else if (!/^[a-zA-Z0-9]+$/.test(registerForm.value.login)) {
    validationErrors.value.login = 'Логин может содержать только буквы и цифры'
    isValid = false
  }
  
  // Валидация email
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  if (!emailRegex.test(registerForm.value.email)) {
    validationErrors.value.email = 'Введите корректный e-mail'
    isValid = false
  }
  
  // Валидация имени (2-50 символов)
  if (registerForm.value.name.length < 2 || registerForm.value.name.length > 50) {
    validationErrors.value.name = 'Имя должно содержать от 2 до 50 символов'
    isValid = false
  }
  
  // Валидация фамилии (2-50 символов)
  if (registerForm.value.surname.length < 2 || registerForm.value.surname.length > 50) {
    validationErrors.value.surname = 'Фамилия должна содержать от 2 до 50 символов'
    isValid = false
  }
  
  // Валидация пароля (6-100 символов)
  if (registerForm.value.password.length < 6 || registerForm.value.password.length > 100) {
    validationErrors.value.password = 'Пароль должен содержать от 6 до 100 символов'
    isValid = false
  }
  
  return isValid
}

async function handleRegister() {
  try {
    loading.value = true
    
    // Очищаем предыдущие ошибки
    validationErrors.value = {
      login: '',
      email: '',
      name: '',
      surname: '',
      password: ''
    }
    
    // Проверка чекбоксов
    if (!registerForm.value.agreePersonalData || !registerForm.value.agreePrivacy) {
      alert('Необходимо согласиться с политиками')
      return
    }
    
    // Клиентская валидация
    if (!validateRegisterForm()) {
      return
    }
    
    await register({
      login: registerForm.value.login,
      email: registerForm.value.email,
      name: registerForm.value.name,
      surname: registerForm.value.surname,
      password: registerForm.value.password
    })
    
    // После регистрации автоматически входим
    await login({
      login: registerForm.value.login,
      password: registerForm.value.password
    })
    
    router.push('/profile') // Редирект на профиль
  } catch (error) {
    console.error('Ошибка регистрации:', error)
    const errorText = error.response?.data?.error || 'Ошибка регистрации. Попробуйте снова.'
    
    // Определяем поле с ошибкой по тексту ошибки от сервера
    if (errorText.toLowerCase().includes('email') || errorText.toLowerCase().includes('e-mail') || errorText.toLowerCase().includes('почта')) {
      validationErrors.value.email = errorText
    } else if (errorText.toLowerCase().includes('логин') || errorText.toLowerCase().includes('login')) {
      validationErrors.value.login = errorText
    } else {
      // Общая ошибка - показываем в первом поле
      validationErrors.value.login = errorText
    }
  } finally {
    loading.value = false
  }
}
</script>

<style scoped lang="scss">
.auth-page {
  min-height: 100vh;
  background-color: $bg-primary; // #FFFFFF
}

// ============================================
// NAVBAR
// ============================================

.auth-header {
  padding: 20px 0;
  
  .container {
    max-width: 960px;
    margin: 0 auto;
    //padding: 0 480px; // Фиксированные отступы по бокам
  }
  
  .header-content {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  
  .logo-image {
    width: 85px;
    height: 53px;
  }
  
  .btn-login {
    background: none;
    border: none;
    color: $text-secondary; // #5B5B5B
    font-family: $font-family-base;
    font-size: 14px;
    font-weight: $font-weight-bold;
    cursor: pointer;
    padding: 8px 16px;
    transition: opacity $transition-fast;
    
    &:hover {
      opacity: 0.7;
    }
  }
}

// ============================================
// AUTH CONTAINER
// ============================================

.auth-container {
  max-width: 468px;
  margin: 0 auto;
  padding: 0 20px;
  padding-top: 212px; // От navbar до табов
}

// ============================================
// TABS
// ============================================

.auth-tabs {
  display: flex;
  gap: 20px;
  justify-content: center;
  margin-bottom: 22px; // От табов до заголовка
}

.tab-button {
  background: none;
  border: none;
  font-family: $font-family-base;
  font-size: 20px;
  font-weight: $font-weight-normal;
  color: $text-secondary; // #5B5B5B
  cursor: pointer;
  padding: 0;
  transition: color $transition-fast;
  
  &.active {
    color: $primary-color; // #0084FF
  }
  
  &:hover {
    opacity: 0.8;
  }
}

// ============================================
// TITLE
// ============================================

.auth-title {
  font-family: $font-family-heading;
  font-size: 34px;
  font-weight: $font-weight-bold;
  color: $text-primary; // #000000
  text-align: center;
  margin: 0 0 41px 0; // От заголовка до полей
}

// ============================================
// ERROR MESSAGE
// ============================================

.field-error {
  color: $error-color; // #FF2C41
  font-size: 12px;
  margin-top: 4px;
  font-weight: $font-weight-normal;
}

.input-error {
  border-color: $error-color !important; // #FF2C41
  background-color: rgba($error-color, 0.05) !important;
}

// ============================================
// FORM
// ============================================

.auth-form {
  width: 100%;
}

.form-field {
  margin-bottom: 25px; // Расстояние между полями
}

.input-field {
  width: 100%;
  height: 32px;
  padding: 0 12px;
  background-color: $bg-tertiary; // #D9D9D9
  border: 1px solid transparent;
  border-radius: 7px;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-bold;
  color: $text-secondary; // #5B5B5B
  transition: all $transition-fast;
  
  &::placeholder {
    color: $text-muted; // #A1A1A1
    font-weight: $font-weight-bold;
  }
  
  &:focus {
    outline: none;
    border-color: $primary-color; // #0084FF
    background-color: $bg-primary; // #FFFFFF
  }
}

// ============================================
// PASSWORD FIELD
// ============================================

.password-wrapper {
  position: relative;
  width: 100%;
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

// ============================================
// CHECKBOXES
// ============================================

.checkboxes {
  margin-bottom: 12px; // От чекбоксов до кнопки
  display: flex;
  flex-direction: column;
  gap: 12px; // Между чекбоксами
}

.checkbox-label {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  font-family: $font-family-base;
  font-size: 14px;
  color: $text-secondary; // #5B5B5B
  cursor: pointer;
  
  input[type="checkbox"] {
    margin-top: 2px;
    cursor: pointer;
    flex-shrink: 0;
  }
  
  span {
    line-height: 1.4;
  }
  
  .link {
    color: $primary-color; // #0084FF
    text-decoration: none;
    
    &:hover {
      text-decoration: underline;
    }
  }
}

// ============================================
// SUBMIT BUTTON
// ============================================

.btn-submit {
  width: 100%;
  height: 40px;
  background-color: $accent-color; // #FF9500
  color: $bg-primary; // #FFFFFF
  font-family: $font-family-base;
  font-size: 16px;
  font-weight: $font-weight-normal;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  
  &:hover:not(:disabled) {
    background-color: darken($accent-color, 10%);
    transform: translateY(-2px);
    box-shadow: $shadow-md;
  }
  
  &:active:not(:disabled) {
    transform: translateY(0);
  }
  
  &:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
}

// Неактивная кнопка регистрации (чекбоксы не отмечены)
.btn-submit-disabled {
  background-color: transparent !important;
  color: $text-secondary !important; // #5B5B5B
  border: 1px solid $border-color;
  cursor: default !important;
  
  &:hover {
    transform: none !important;
    box-shadow: none !important;
    background-color: transparent !important;
  }
}

// ============================================
// АДАПТИВНОСТЬ
// ============================================

@media (max-width: 1440px) {
  .auth-header .container {
    padding: 0 200px; // Уменьшаем отступы
  }
}

@media (max-width: 1100px) {
  .auth-header .container {
    padding: 0 20px; // Минимальные отступы
  }
  
  .auth-header .header-content {
    justify-content: center; // Логотип по центру
  }
}

@media (max-width: 768px) {
  .auth-container {
    padding-top: 100px; // Уменьшаем отступ сверху на мобильных
  }
}

@media (max-width: 480px) {
  .auth-container {
    padding-top: 60px;
  }
  
  .auth-title {
    font-size: 28px;
  }
  
  .tab-button {
    font-size: 18px;
  }
}
</style>
