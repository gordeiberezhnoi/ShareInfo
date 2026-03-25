<template>
  <div class="admin-page">

    <AppNavbar />

    <div class="admin-container">
      <div class="container">
        <h1 class="admin-title">Панель администратора</h1>

        <div class="admin-tabs">
          <button 
            @click="switchTab('users')" 
            :class="['tab-button', { 'active': activeTab === 'users' }]"
          >
            Пользователи
          </button>
          <button 
            @click="switchTab('posts')" 
            :class="['tab-button', { 'active': activeTab === 'posts' }]"
          >
            Посты
          </button>
        </div>

        <div v-if="activeTab === 'users'" class="admin-section">
          <h2 class="section-subtitle">Все пользователи ({{ users.length }})</h2>

          <div v-if="loading" class="loading-state">Загрузка...</div>


          <div v-else-if="error" class="error-state">{{ error }}</div>

          <div v-else class="table-wrapper">
            <table class="admin-table">
              <thead>
                <tr>
                  <th>ID</th>
                  <th>Логин</th>
                  <th>Имя</th>
                  <th>E-mail</th>
                  <th>Телефон</th>
                  <th>Дата регистрации</th>
                  <th>Действия</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="user in users" :key="user.id">
                  <td>{{ user.id }}</td>
                  <td>
                    <router-link 
                      v-if="user.login !== 'admin'" 
                      :to="`/p/${user.login}`"
                      class="user-login-link"
                    >
                      {{ user.login }}
                    </router-link>
                    <span v-else>{{ user.login }}</span>
                  </td>
                  <td>{{ user.name }} {{ user.surname }}</td>
                  <td>{{ user.email }}</td>
                  <td>{{ user.phone_number || '-' }}</td>
                  <td>{{ formatDate(user.created_at) }}</td>
                  <td>
                    <button 
                      @click="deleteUser(user.id, user.login)" 
                      class="btn-delete"
                    >
                      Удалить
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <div v-if="activeTab === 'posts'" class="admin-section">
          <h2 class="section-subtitle">Все посты ({{ posts.length }})</h2>

          <div v-if="loading" class="loading-state">Загрузка...</div>

          <div v-else-if="error" class="error-state">{{ error }}</div>

          <div v-else class="table-wrapper">
            <table class="admin-table">
              <thead>
                <tr>
                  <th>ID</th>
                  <th>Заголовок</th>
                  <th>Автор</th>
                  <th>Тип</th>
                  <th>Дата создания</th>
                  <th>Действия</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="post in sortedPosts" :key="post.id">
                  <td>{{ post.id }}</td>
                  <td>{{ post.title || 'Без заголовка' }}</td>
                  <td>
                    <router-link 
                      v-if="post.username" 
                      :to="`/p/${post.username}`"
                      class="author-link"
                    >
                      {{ post.author_name || post.username }}
                    </router-link>
                    <span v-else>{{ post.guest_name || 'Гость' }}</span>
                  </td>
                  <td>
                    <span :class="['post-type-badge', post.is_private ? 'badge-private' : 'badge-public']">
                      {{ post.is_private ? 'Приватный' : 'Публичный' }}
                    </span>
                  </td>
                  <td>{{ formatDate(post.created_at) }}</td>
                  <td>
                    <div class="action-buttons">
                      <button 
                        @click="viewPost(post)" 
                        class="btn-view"
                      >
                        Просмотр
                      </button>
                      <button 
                        @click="deletePost(post.id, post.title)" 
                        class="btn-delete"
                      >
                        Удалить
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, watch, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { adminGetAllUsers, adminDeleteUser, adminGetAllPosts, adminDeletePost, getIsAdmin } from '@/api'
import AppNavbar from './AppNavbar.vue'

const router = useRouter()
const route = useRoute()
const activeTab = ref('users')
const users = ref([])
const posts = ref([])
const loading = ref(false)
const error = ref(null)


const sortedPosts = computed(() => {
  return [...posts.value].sort((a, b) => {
    
    const authorA = a.username || a.guest_name || 'Гость'
    const authorB = b.username || b.guest_name || 'Гость'
    
    if (authorA !== authorB) {
      return authorA.localeCompare(authorB, 'ru')
    }
    
    
    const dateA = new Date(a.created_at)
    const dateB = new Date(b.created_at)
    return dateB - dateA
  })
})

onMounted(async () => {

  if (!getIsAdmin()) {
    alert('Доступ запрещен')
    router.push('/')
    return
  }
  
  
  if (route.query.tab === 'posts') {
    activeTab.value = 'posts'
    await loadPosts()
  } else {
    await loadUsers()
  }
})

watch(activeTab, (newTab) => {
  if (newTab === 'users') {
    loadUsers()
  } else if (newTab === 'posts') {
    loadPosts()
  }
})

async function loadUsers() {
  loading.value = true
  error.value = null
  try {
    const response = await adminGetAllUsers()
    users.value = (response.users || []).sort((a, b) => {
      const dateA = new Date(a.created_at)
      const dateB = new Date(b.created_at)
      return dateB - dateA 
    })
  } catch (err) {
    console.error('Ошибка загрузки пользователей:', err)
    error.value = err.response?.data?.error || 'Не удалось загрузить пользователей'
  } finally {
    loading.value = false
  }
}

async function loadPosts() {
  loading.value = true
  error.value = null
  try {
    const response = await adminGetAllPosts()
    posts.value = response.posts || []
  } catch (err) {
    console.error('Ошибка загрузки постов:', err)
    error.value = err.response?.data?.error || 'Не удалось загрузить посты'
  } finally {
    loading.value = false
  }
}

async function deleteUser(userId, login) {
  if (!confirm(`Вы уверены, что хотите удалить пользователя "${login}"?`)) {
    return
  }

  try {
    await adminDeleteUser(userId)
    alert('Пользователь удален')
    await loadUsers()
  } catch (err) {
    console.error('Ошибка удаления пользователя:', err)
    alert(err.response?.data?.error || 'Не удалось удалить пользователя')
  }
}

async function deletePost(postId, title) {
  if (!confirm(`Вы уверены, что хотите удалить пост "${title || 'Без заголовка'}"?`)) {
    return
  }

  try {
    await adminDeletePost(postId)
    alert('Пост удален')
    await loadPosts()
  } catch (err) {
    console.error('Ошибка удаления поста:', err)
    alert(err.response?.data?.error || 'Не удалось удалить пост')
  }
}

function switchTab(tab) {
  activeTab.value = tab
  router.replace({ query: { tab } })
}

function viewPost(post) {

  const targetRoute = post.is_private 
    ? `/posts/${post.link}` 
    : `/p/${post.username}/${post.link}`
  
  router.push(targetRoute)
}

function formatDate(dateString) {
  if (!dateString) return '-'
  
  const date = new Date(dateString)

  if (isNaN(date.getTime())) {
    return '-'
  }
  
  const day = String(date.getDate()).padStart(2, '0')
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const year = date.getFullYear()
  const hours = String(date.getHours()).padStart(2, '0')
  const minutes = String(date.getMinutes()).padStart(2, '0')
  
  return `${day}.${month}.${year}, ${hours}:${minutes}`
}
</script>

<style scoped lang="scss">
@import "@/assets/styles/_variables.scss";

.admin-page {
  min-height: 100vh;
  background-color: $bg-primary;
}


.admin-container {
  padding: 113px 20px 40px;
  
  .container {
    max-width: 960px;
    margin: 0 auto;
    padding: 0;
  }
}


.admin-title {
  font-family: $font-family-heading;
  font-size: 34px;
  font-weight: $font-weight-bold;
  color: $text-primary; 
  margin: 0 0 49px 0;
}


.admin-tabs {
  display: flex;
  justify-content: center;
  gap: 40px;
  margin-bottom: 53px;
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
  
  &:hover {
    color: $info-color; 
  }
  
  &.active {
    color: $info-color; 
  }
}


.admin-section {
  width: 100%;
}

.section-subtitle {
  font-family: $font-family-base;
  font-size: 26px;
  font-weight: $font-weight-bold;
  color: $text-secondary;
  margin: 0 0 38px 0;
  padding-left: 10px;
}

.loading-state,
.error-state,
.empty-state {
  text-align: center;
  padding: 40px;
  font-family: $font-family-base;
  font-size: 16px;
  color: $text-secondary;
}

.error-state {
  color: $error-color;
}


.table-wrapper {
  width: 100%;
  overflow-x: auto;
}

.admin-table {
  width: 100%;
  max-width: 960px;
  border-collapse: collapse;
  
  thead {
    tr {
      border-bottom: 2px solid $text-muted; 
    }
    
    th {
      font-family: $font-family-base;
      font-size: 16px;
      font-weight: $font-weight-bold;
      color: $text-secondary; 
      text-align: left;
      padding: 10px 10px 10px 10px;
      
      &:first-child {
        padding-left: 10px;
      }
    }
  }
  
  tbody {
    tr {
      &:not(:last-child) {
        margin-bottom: 15px;
      }
    }
    
    td {
      font-family: $font-family-base;
      font-size: 16px;
      font-weight: $font-weight-normal;
      color: $text-secondary; 
      padding: 15px 10px 0 10px;
      vertical-align: top;
      
      &:first-child {
        padding-left: 10px;
      }
    }
  }
}


.btn-delete {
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
  
  &:hover {
    background-color: darken($secondary-color, 10%);
  }
}


.btn-view {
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


.action-buttons {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}


.author-link,
.user-login-link {
  color: $primary-color; 
  text-decoration: none;
  transition: color $transition-fast;
  
  &:hover {
    color: darken($primary-color, 10%);
    text-decoration: underline;
  }
}

.post-type-badge {
  padding: 4px 12px;
  border-radius: 12px;
  font-size: 14px;
  font-weight: $font-weight-normal;
  white-space: nowrap;
  
  &.badge-private {
    background-color: $text-muted; 
    color: $bg-primary;
  }
  
  &.badge-public {
    background-color: $success-color; 
    color: $bg-primary;
  }
}


@media (max-width: 768px) {
  .admin-container {
    padding-top: 80px;
  }
  
  .admin-title {
    font-size: 28px;
    margin-bottom: 30px;
  }
  
  .admin-tabs {
    gap: 20px;
    margin-bottom: 30px;
  }
  
  .tab-button {
    font-size: 18px;
  }
  
  .section-subtitle {
    font-size: 22px;
    margin-bottom: 20px;
  }
  
  .admin-table {
    font-size: 14px;
    
    thead th,
    tbody td {
      font-size: 14px;
      padding: 8px 5px;
    }
  }
  
  .action-buttons {
    flex-direction: column;
    gap: 5px;
  }
  
  .btn-view,
  .btn-delete {
    width: 100%;
    font-size: 12px;
    padding: 6px 12px;
  }
}
</style>
