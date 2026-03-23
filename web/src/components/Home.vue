<template>
  <div class="home-page">
    <header v-if="!isAuthenticated" class="home-header">
      <div class="container">
        <div class="header-content">
          <div class="logo">
            <img src="@/assets/images/logo.svg" alt="ShareInfo" class="logo-image" />
          </div>
          <button @click="goToLogin" class="btn-login">Войти</button>
        </div>
      </div>
    </header>

    <AppNavbar v-else />
    <main class="container main">
      <div class="background-img">
        <section class="hero-section">
          <div class="container">
            <p class="hero-subtitle">
              Создавайте посты с токен-доступом для незарегистрированных пользователей
            </p>
            <div class="hero-actions">
              <button v-if="!isAuthenticated" @click="goToCreatePost" class="btn-primary-orange">
                Создать пост как гость
              </button>
              <button v-else @click="goToCreatePost" class="btn-primary-orange">
                Создать пост
              </button>
            </div>
          </div>
        </section>

        <section class="features-section">
          <div class="container">
            <div class="features-grid">
              <div class="feature-card">
                <h3 class="feature-title">🔒 Приватные посты</h3>
                <p class="feature-description">
                  Создавайте посты с
                  уникальной ссылкой
                  и токеном доступа
                </p>
              </div>

              <div class="feature-card">
                <h3 class="feature-title">👤 Без регистрации</h3>
                <p class="feature-description">
                  Гости могут
                  создавать посты и
                  комментарии
                </p>
              </div>

              <div class="feature-card">
                <h3 class="feature-title">📁 Папки</h3>
                <p class="feature-description">
                  Удобная
                  организация постов
                  в папки
                </p>
              </div>

              <div class="feature-card">
                <h3 class="feature-title">⏱️ Время жизни</h3>
                <p class="feature-description">
                  Устанавливайте
                  срок действия
                  постам
                </p>
              </div>
            </div>
          </div>
        </section>
      </div>
    </main>
  </div>
</template>
<script setup>
import { ref, onMounted, onActivated } from 'vue'
import { useRouter } from 'vue-router'
import { getToken, getMyProfile } from '@/api'
import AppNavbar from './AppNavbar.vue'

const router = useRouter()
const isAuthenticated = ref(false)
const userAvatar = ref('')

function checkAuth() {
  const token = getToken()
  isAuthenticated.value = !!token
}

onMounted(async () => {
  checkAuth()
  
  if (isAuthenticated.value) {
    try {
      const profile = await getMyProfile()
      userAvatar.value = profile.photo_link
    } catch (error) {
      console.error('Ошибка загрузки профиля:', error)
    }
  }
})


onActivated(() => {
  checkAuth()
})

function goToLogin() {
  router.push('/auth')
}

function goToRegister() {
  router.push('/auth')
}

function goToCreatePost() {
  router.push('/posts/create')
}
</script>

<style scoped lang="scss">
.home-
.home-page {
  min-height: 100vh;
  background-color: $bg-primary; 
}

main {
  padding: 62px 20px 0;
  max-width: 1000px;
}

.background-img {
  background-image: url('../assets/images/rnd21.jpg');
  background-repeat: no-repeat;
  background-color: #FFFFFF;
  border-radius: 20px;
  display: flex;
  justify-content: space-between;
  padding: 54px 40px 69px;

  background-size: cover;
  background-position: top, center;
}

.home-header {
  padding: 20px 0;
  
  .container {
    max-width: 1000px;
    padding: 0 20px;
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
  }
}


.hero-section {
  text-align: center;
  display: flex;
  flex-direction: column;
  max-width: 500px;
  flex-shrink: 1;
  min-width: 0;

  .container {
    width: 100%; 
    margin: 0 auto;
    padding: 0;

    display: flex;
    flex-direction: column;
    flex-shrink: 1;
  }
  
  .hero-subtitle {
    font-family: $font-family-base;
    font-size: 35px;
    font-weight: $font-weight-black;
    color: $bg-primary; 
    margin: 0 0 20px 0;
    line-height: 1.5;
    text-align: left;
    width: 100%;
    word-wrap: break-word;      
    overflow-wrap: break-word;
  }
  
  .hero-actions {
    display: flex;
    gap: 16px;
    justify-content: flex-start;
    align-items: center;
  }
  
  .btn-primary-orange {
    background-color: #27AE60; 
    color: $bg-primary; 
    font-family: $font-family-base;
    font-size: 20px;
    font-weight: $font-weight-bold;
    padding: 17px 24px;
    border: none;
    border-radius: 12px;
    cursor: pointer;
    transition: all $transition-base;
  
    &:hover {
      background-color: darken(#27AE60, 10%);
    }
  }
  
  .btn-secondary-text {
    background: none;
    border: none;
    color: $bg-primary; 
    font-family: $font-family-base;
    font-size: 20px;
    font-weight: $font-weight-bold;
    padding: 17px 24px;
    cursor: pointer;
  }
}


.features-section {
  margin-left: 20px;
  flex-shrink: 0;
  .container {
    max-width: 634px; 
    margin: 0 auto;
    padding: 0;
    border-radius: 16px;
    max-width: 307px;

    backdrop-filter: blur(2.8px);
    box-shadow: inset 0 0 14px 4px rgba(0, 0, 0, 0.43), 3px 4px 6px 2px rgba(0, 0, 0, 0.3);
    background: rgba(206, 206, 206, 0.4);
  }
  
  .features-grid {
    display: grid;
    gap: 30px;
    padding: 24px 27px;
  }
  
  .feature-card {
    display: flex;
    flex-direction: column;
    align-items: flex-start; 
    max-width: 250px; 
  }
  
  .feature-icon {
    font-size: 48px;
    margin-bottom: 16px;
  }
  
  .feature-title {
    font-family: $font-family-heading;
    font-size: 22px;
    font-weight: $font-weight-bold;
    color: $text-primary; 
    margin: 0 0 12px 0;
    text-align: left;
  }
  
  .feature-description {
    font-family: $font-family-base;
    font-size: 16px;
    font-weight: $font-weight-normal;
    color: $bg-primary; 
    margin: 0;
    margin-left: 31px;
    line-height: 1.6;
    text-align: left; 
    flex-shrink: 0; 
  }
}


@media (max-width: 1100px) {
  main {
    max-width: 100%;
    padding: 62px 60px 0;
  }
  .background-img {
    padding: 54px 20px 40px;
  }
  .home-header .container {
    max-width: 100%;
    padding: 0 60px;
  }
}

@media (max-width: 1024px) {
  .hero-section .hero-subtitle {
    font-size: 28px;
  }

  .hero-section .btn-primary-orange {
    font-size: 18px;
  }
}

@media (max-width: 768px) {
  main {
    padding-top: 30px;
  }

  .background-img {
    background-position: top, center;
    flex-direction: column;
    padding: 20px 20px 30px;
  }

  .hero-section .container {
    align-items: center;
  }

  .hero-section .hero-subtitle {
    text-align: center;
  }

  .home-header .container,
  .hero-section .container,
  .features-section .container {
    max-width: 100%;
  }

  .hero-section {
    justify-content: center;
    max-width: 100%;
  }
  
  .hero-subtitle {
    font-size: 28px ;
  }

  .hero-section .hero-actions {
    width: 100%;
  }

  .hero-section .btn-primary-orange {
    width: 100%;
  }
  
  .features-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .features-section {
    padding: 30px 0 0;
    margin: 0;
  }

  .features-section .feature-description {
    margin-left: 0;
  }
}

@media (max-width: 560px) {
  .home-header .container, main {
    padding: 30px 20px;
  }
  .hero-subtitle {
    font-size: 20px;
  }

  .features-section .features-grid {
    gap: 20px;
    padding: 16px;
  }

  .features-section .feature-title {
    font-size: 18px;
    margin: 0;
  }

  .features-section .feature-description {
    font-size: 14px;
  }
}

@media (max-width: 468px) {
  .hero-section {
    padding: 0;
  }

  .features-section {
    padding: 0;
  }

  .hero-section .container {
    padding: 10px 0 20px;
  }

  .hero-section .hero-subtitle {
    font-size: 26px;
  }

  .features-section .features-grid {
    grid-template-columns: repeat(1, 1fr);
  }

  .features-section .feature-title {
    font-size: 22px;
    margin: 0;
  }

  .features-section .feature-description {
    font-size: 18px;
  }
}
</style>