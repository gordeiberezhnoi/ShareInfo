<template>
  <div class="auth-page">
    <header class="auth-header">
      <div class="container">
        <div class="header-content">
          <router-link to="/" class="logo">
            <img src="@/assets/images/logo.svg" alt="ShareInfo" class="logo-image" />
          </router-link>
        </div>
      </div>
    </header>

    <div class="auth-container">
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

      <h1 class="auth-title">{{ mode === 'login' ? 'Вход' : 'Регистрация' }}</h1>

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
const mode = ref('login') 
const showPassword = ref(false)
const loading = ref(false)
const errorMessage = ref('')
const errorField = ref('') 
const validationErrors = ref({
  login: '',
  email: '',
  name: '',
  surname: '',
  password: ''
})


const canRegister = computed(() => {
  return registerForm.value.agreePersonalData && registerForm.value.agreePrivacy
})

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
    
    router.push('/profile') 
  } catch (error) {
    console.error('Ошибка входа:', error)
    errorMessage.value = error.response?.data?.error || 'Ошибка входа. Проверьте данные.'
    errorField.value = 'login'
  } finally {
    loading.value = false
  }
}

function validateRegisterForm() {
  validationErrors.value = {
    login: '',
    email: '',
    name: '',
    surname: '',
    password: ''
  }
  
  let isValid = true
  
  
  if (registerForm.value.login.length < 3 || registerForm.value.login.length > 30) {
    validationErrors.value.login = 'Логин должен содержать от 3 до 30 символов'
    isValid = false
  } else if (!/^[a-zA-Z0-9]+$/.test(registerForm.value.login)) {
    validationErrors.value.login = 'Логин может содержать только буквы и цифры'
    isValid = false
  }
  
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  if (!emailRegex.test(registerForm.value.email)) {
    validationErrors.value.email = 'Введите корректный e-mail'
    isValid = false
  }
  
  
  if (registerForm.value.name.length < 2 || registerForm.value.name.length > 50) {
    validationErrors.value.name = 'Имя должно содержать от 2 до 50 символов'
    isValid = false
  }
  
  if (registerForm.value.surname.length < 2 || registerForm.value.surname.length > 50) {
    validationErrors.value.surname = 'Фамилия должна содержать от 2 до 50 символов'
    isValid = false
  }
  
  if (registerForm.value.password.length < 6 || registerForm.value.password.length > 100) {
    validationErrors.value.password = 'Пароль должен содержать от 6 до 100 символов'
    isValid = false
  }
  
  return isValid
}

async function handleRegister() {
  try {
    loading.value = true

    validationErrors.value = {
      login: '',
      email: '',
      name: '',
      surname: '',
      password: ''
    }

    if (!registerForm.value.agreePersonalData || !registerForm.value.agreePrivacy) {
      alert('Необходимо согласиться с политиками')
      return
    }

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

    await login({
      login: registerForm.value.login,
      password: registerForm.value.password
    })
    
    router.push('/profile') 
  } catch (error) {
    console.error('Ошибка регистрации:', error)
    const errorText = error.response?.data?.error || 'Ошибка регистрации. Попробуйте снова.'
    

    if (errorText.toLowerCase().includes('email') || errorText.toLowerCase().includes('e-mail') || errorText.toLowerCase().includes('почта')) {
      validationErrors.value.email = errorText
    } else if (errorText.toLowerCase().includes('логин') || errorText.toLowerCase().includes('login')) {
      validationErrors.value.login = errorText
    } else {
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
  background-color: $bg-primary; 
}

.auth-header {
  padding: 20px 0;
  
  .container {
    max-width: 960px;
    margin: 0 auto;
    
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
    color: $text-secondary; 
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


.auth-container {
  max-width: 468px;
  margin: 0 auto;
  padding: 0 20px;
  padding-top: 212px; 
}


.auth-tabs {
  display: flex;
  gap: 20px;
  justify-content: center;
  margin-bottom: 22px; 
}

.tab-button {
  background: none;
  border: none;
  font-family: $font-family-base;
  font-size: 20px;
  font-weight: $font-weight-normal;
  color: $text-secondary;
  cursor: pointer;
  padding: 0;
  transition: color $transition-fast;
  
  &.active {
    color: $primary-color; 
  }
  
  &:hover {
    opacity: 0.8;
  }
}


.auth-title {
  font-family: $font-family-heading;
  font-size: 34px;
  font-weight: $font-weight-bold;
  color: $text-primary; 
  text-align: center;
  margin: 0 0 41px 0; 
}


.field-error {
  color: $error-color; 
  font-size: 12px;
  margin-top: 4px;
  font-weight: $font-weight-normal;
}

.input-error {
  border-color: $error-color !important; 
  background-color: rgba($error-color, 0.05) !important;
}

.auth-form {
  width: 100%;
}

.form-field {
  margin-bottom: 25px;
}

.input-field {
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

.checkboxes {
  margin-bottom: 12px; 
  display: flex;
  flex-direction: column;
  gap: 12px; 
}

.checkbox-label {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  font-family: $font-family-base;
  font-size: 14px;
  color: $text-secondary; 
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
    color: $primary-color; 
    text-decoration: none;
    
    &:hover {
      text-decoration: underline;
    }
  }
}

.btn-submit {
  width: 100%;
  height: 40px;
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

.btn-submit-disabled {
  background-color: transparent !important;
  color: $text-secondary !important; 
  border: 1px solid $border-color;
  cursor: default !important;
  
  &:hover {
    transform: none !important;
    box-shadow: none !important;
    background-color: transparent !important;
  }
}



@media (max-width: 1440px) {
  .auth-header .container {
    padding: 0 200px; 
  }
}

@media (max-width: 1100px) {
  .auth-header .container {
    padding: 0 20px;
  }
  
  .auth-header .header-content {
    justify-content: center; 
  }
}

@media (max-width: 768px) {
  .auth-container {
    padding-top: 100px; 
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
