<template>
  <div class="post-view-page">

    <AppNavbar />
    <div class="post-container">
      <div v-if="postNotFound" class="post-not-found">
        <h2 class="not-found-title">Пост не найден</h2>
        <p class="not-found-message">Пост был удален, архивирован или не существует</p>
        <button @click="router.push('/')" class="btn-go-home">На главную</button>
      </div>

      <div v-else-if="post" class="post-content">
        <div class="post-header">
          <div class="post-title-group">
            <h1 class="post-title">{{ post.title || 'Без названия' }}</h1>
            <button @click="copyPostLink" class="btn-copy-link" title="Скопировать ссылку">
              <img src="@/assets/images/placeholders/copy_post_link_black.svg" alt="Копировать" class="icon-copy" />
            </button>
          </div>
          
          <div class="post-actions">

            <template v-if="(post.username == isOthersPost.currentUsername && !post.is_private) || post.is_private">
              <button @click="handleEdit" class="btn-edit">Редактировать</button>
              <button v-if="isAuthenticated && post.is_private && post.username == isOthersPost.currentUsername" @click="handleRegenerateToken" class="btn-regenerate">Получить новый токен</button>
              <button v-if="isAuthenticated && post.username == isOthersPost.currentUsername" @click="handleArchive" class="btn-archive">Архивировать</button>
              <button @click="handleDelete" class="btn-delete">Удалить</button>
            </template>

            <template v-else>
              <button v-if="isAuthenticated" @click="showAddToFolderModal" class="btn-add-to-folder">Добавить в папку</button>
              <p v-else class="info-guest-message">Войдите, чтобы добавить пост в папку</p>
            </template>
          </div>
        </div>

        <p v-if="post.content" class="post-text">{{ post.content }}</p>

        <div v-if="hasImages" class="post-images">
          <div v-if="post.photo1_link && isImage(post.photo1_link)" class="image-wrapper" @click="openImageModal(getFileUrl(post.photo1_link))">
            <img :src="getFileUrl(post.photo1_link)" alt="Изображение 1" class="post-image" />
            <div class="image-overlay"></div>
          </div>
          <div v-if="post.photo2_link && isImage(post.photo2_link)" class="image-wrapper" @click="openImageModal(getFileUrl(post.photo2_link))">
            <img :src="getFileUrl(post.photo2_link)" alt="Изображение 2" class="post-image" />
            <div class="image-overlay"></div>
          </div>
          <div v-if="post.photo3_link && isImage(post.photo3_link)" class="image-wrapper" @click="openImageModal(getFileUrl(post.photo3_link))">
            <img :src="getFileUrl(post.photo3_link)" alt="Изображение 3" class="post-image" />
            <div class="image-overlay"></div>
          </div>
        </div>

        <div v-if="hasFiles" class="post-files">
          <h3 class="files-title">Файлы:</h3>
          <div class="files-list">
            <div v-if="post.photo1_link && isFile(post.photo1_link)" class="file-item">
              <img src="@/assets/images/placeholders/file.svg" alt="Файл" class="file-icon" />
              <div class="file-details">
                <a 
                  class="file-name" 
                  :href="getFileUrl(post.photo1_link)" 
                  :target="isPDF(post.photo1_link) ? '_blank' : '_self'"
                  :download="!isPDF(post.photo1_link) ? getFileName(post.photo1_link) : null"
                  rel="noopener noreferrer"
                >
                  {{ getFileName(post.photo1_link) }}
                </a>
              </div>
              <a :href="getFileUrl(post.photo1_link)" download class="btn-download">Скачать</a>
            </div>
            <div v-if="post.photo2_link && isFile(post.photo2_link)" class="file-item">
              <img src="@/assets/images/placeholders/file.svg" alt="Файл" class="file-icon" />
              <div class="file-details">
                <a 
                  class="file-name" 
                  :href="getFileUrl(post.photo2_link)" 
                  :target="isPDF(post.photo2_link) ? '_blank' : '_self'"
                  :download="!isPDF(post.photo2_link) ? getFileName(post.photo2_link) : null"
                  rel="noopener noreferrer"
                >
                  {{ getFileName(post.photo2_link) }}
                </a>
              </div>
              <a :href="getFileUrl(post.photo2_link)" download class="btn-download">Скачать</a>
            </div>
            <div v-if="post.photo3_link && isFile(post.photo3_link)" class="file-item">
              <img src="@/assets/images/placeholders/file.svg" alt="Файл" class="file-icon" />
              <div class="file-details">
                <a 
                  class="file-name" 
                  :href="getFileUrl(post.photo3_link)" 
                  :target="isPDF(post.photo3_link) ? '_blank' : '_self'"
                  :download="!isPDF(post.photo3_link) ? getFileName(post.photo3_link) : null"
                  rel="noopener noreferrer"
                >
                  {{ getFileName(post.photo3_link) }}
                </a>
              </div>
              <a :href="getFileUrl(post.photo3_link)" download class="btn-download">Скачать</a>
            </div>
          </div>
        </div>

        <div class="post-info">
          <span class="info-text">
            <div>
                Автор: 
                <router-link 
                  v-if="!post.is_private && post.username && post.username !== 'admin'" 
                  :to="`/p/${post.username}`"
                  class="author-link"
                >
            
                {{ post.author_name || post.username }}
                </router-link>
                <span v-else>{{post.author_name || post.guest_name || 'Аноним' }}</span>
            </div>
          </span>
          <span class="info-text">{{ formatDateTime(post.created_at) }}</span>
          <span v-if="post.is_private" class="info-private">🔒 Приватный</span>
          <span v-else class="info-private">🌐 Публичный</span>
          <span v-if="post.archive_date" class="info-archive">Архивация: {{ formatArchiveDate(post.archive_date) }}</span>
        </div>

        <div class="comments-section">
          <h2 class="comments-title">
            Комментарии<span v-if="comments.length > 0"> ({{ comments.length }})</span>
          </h2>
          
          <div class="comments-list">
            <div v-for="comment in comments" :key="comment.id" class="comment-item">
              <div class="comment-header">
                <p class="comment-author">{{ comment.author_name || comment.guest_name || 'Аноним' }}</p>
                
                <div class="comment-actions">
                  <button v-if="canEditComment(comment)" @click="editComment(comment)" class="btn-comment-edit">
                    Редактировать
                  </button>
                  <button v-if="canDeleteComment(comment)" @click="deleteCommentAction(comment)" class="btn-comment-delete">
                    Удалить
                  </button>
                  <button v-if="isAdmin && !canDeleteComment(comment)" @click="adminDeleteCommentAction(comment.id)" class="btn-admin-delete">
                    Удалить (Админ)
                  </button>
                </div>
              </div>
              
              <div class="comment-content-wrap">
                <p class="comment-text">{{ comment.content }}</p>

                <div v-if="comment.photo_link && comment.photo_link.trim() !== ''" class="comment-file">
                  <div class="file-item in-comment">
                    <img src="@/assets/images/placeholders/file.svg" alt="Файл" class="file-icon" />
                    <div class="file-details">
                      <a 
                        class="file-name" 
                        :href="getFileUrl(comment.photo_link)" 
                        :target="isPDF(comment.photo_link) ? '_blank' : '_self'"
                        :download="!isPDF(comment.photo_link) ? getFileName(comment.photo_link) : null"
                        rel="noopener noreferrer"
                      >
                        {{ getFileName(comment.photo_link) }}
                      </a>
                    </div>

                    <div class="comment-btn-wrap">
                      <a :href="getFileUrl(comment.photo_link)" download class="btn-download">Скачать</a>
                    </div>
                  </div>
                </div>
                
                <p class="comment-date">{{ formatDateTime(comment.created_at) }}</p>
              </div>
            </div>
          </div>

          <div class="add-comment">
            <h3 class="add-comment-title">Добавить комментарий</h3>
            <form @submit.prevent="handleAddComment" class="comment-form">
              <div v-if="!isAuthenticated" class="form-group">
                <input
                  v-model="newComment.guest_name"
                  type="text"
                  class="comment-input"
                  placeholder="Ваше имя (обязательно для гостей)"
                  required
                />
              </div>
              
              <textarea
                v-model="newComment.content"
                class="comment-textarea"
                placeholder="Введите комментарий"
                rows="4"
                required
              ></textarea>
              
              <input
                ref="commentFileInput"
                type="file"
                @change="handleCommentFileSelect"
                accept=".pdf,.doc,.docx,.xls,.xlsx,.ppt,.pptx,.jpg,.jpeg,.png,.gif,.zip,.rar"
                style="display: none"
              />
              
              <div v-if="newComment.file" class="selected-file">
                <span>{{ newComment.file.name }}</span>
                <button type="button" @click="newComment.file = null" class="btn-remove-file">×</button>
              </div>
              
              <div class="comment-form-actions">
                <button type="submit" class="btn-submit-comment" :disabled="commentLoading">
                  {{ commentLoading ? 'Отправка...' : 'Отправить' }}
                </button>
                <button type="button" @click="$refs.commentFileInput.click()" class="btn-attach-file">
                  Прикрепить файл
                </button>
              </div>
            </form>
          </div>
        </div>
      </div>
    </div>

    <div v-if="showImageModal" class="modal-backdrop modal-image-backdrop" @click="closeImageModal">
      <div class="modal-image-content" @click.stop>
        <button @click="closeImageModal" class="btn-close-image">×</button>
        <img :src="selectedImage" alt="Увеличенное изображение" class="modal-image" />
      </div>
    </div>

    <div v-if="showDeletePostModal" class="modal-backdrop" @click.self="showDeletePostModal = false">
      <div class="modal-delete-post">
        <h2 class="modal-title">Удалить пост?</h2>
        
       
        <div v-if="post.username !== isOthersPost.currentUsername" class="form-group">
          <label class="form-label">Токен доступа</label>
          <input
            v-model="deletePostForm.accessToken"
            type="text"
            class="form-input"
            placeholder="Введите токен доступа для удаления"
          />
        </div>
        
        <button @click="confirmDeletePost" class="btn-confirm-delete" :disabled="loading">
          {{ loading ? 'Удаление...' : 'Удалить' }}
        </button>
      </div>
    </div>

    <div v-if="showEditCommentModal" class="modal-backdrop" @click.self="closeEditCommentModal">
      <div class="modal-edit-comment">
        <h2 class="modal-title">Редактировать комментарий</h2>

        <div v-if="!isAuthenticated" class="form-group">
          <label class="form-label">Токен доступа</label>
          <input
            v-model="editCommentForm.accessToken"
            type="text"
            class="form-input"
            placeholder="Введите токен доступа для редактирования"
          />
        </div>
        
        <div class="form-group">
          <label class="form-label">Комментарий</label>
          <textarea
            v-model="editCommentForm.content"
            class="form-textarea"
            placeholder="Тут был текст"
            rows="4"
          ></textarea>
        </div>

        <div v-if="editCommentForm.currentFile" class="form-group">
          <label class="form-label">Текущий файл:</label>
          <div class="file-item-edit">
            <div class="file-info-edit">
              <img src="@/assets/images/placeholders/file.svg" alt="Файл" class="file-icon-small" />
              <div class="file-details-edit">
                <p class="file-name-small">{{ getFileName(editCommentForm.currentFile) }}</p>
              </div>
            </div>
            <button
              type="button"
              @click="editCommentForm.removeFile = !editCommentForm.removeFile"
              :class="['btn-delete-file', { active: editCommentForm.removeFile }]"
            >
              {{ editCommentForm.removeFile ? 'Отменить' : 'Удалить' }}
            </button>
          </div>
        </div>

        <div class="form-group">
          <label class="form-label">Заменить файл (необязательно)</label>
          <input
            ref="editCommentFileInput"
            type="file"
            @change="handleEditCommentFileSelect"
            accept=".pdf,.doc,.docx,.xls,.xlsx,.ppt,.pptx,.jpg,.jpeg,.png,.gif,.zip,.rar"
            style="display: none"
          />
          <button type="button" @click="$refs.editCommentFileInput.click()" class="btn-select-files">
            Выбрать файл
          </button>
          
          <div v-if="editCommentForm.newFile" class="selected-file-edit">
            <span>{{ editCommentForm.newFile.name }}</span>
            <button type="button" @click="editCommentForm.newFile = null" class="btn-remove-file-x">×</button>
          </div>
        </div>
        
        <button @click="confirmEditComment" class="btn-save-post" :disabled="commentLoading">
          {{ commentLoading ? 'Сохранение...' : 'Сохранить' }}
        </button>
      </div>
    </div>

    <div v-if="showDeleteCommentModal" class="modal-backdrop" @click.self="showDeleteCommentModal = false">
      <div class="modal-delete-comment">
        <h2 class="modal-title">Удалить комментарий?</h2>

        <div v-if="deleteCommentForm.needsToken" class="form-group">
          <label class="form-label">Токен доступа</label>
          <input
            v-model="deleteCommentForm.accessToken"
            type="text"
            class="form-input"
            placeholder="Введите токен доступа для удаления"
          />
        </div>
        
        <button @click="confirmDeleteComment" class="btn-confirm-delete" :disabled="commentLoading">
          {{ commentLoading ? 'Удаление...' : 'Удалить' }}
        </button>
      </div>
    </div>

    <div v-if="showTokenModal" class="modal-backdrop" @click.self="showTokenModal = false">
      <div class="modal-new-token">
        <h2 class="modal-title">Новый токен доступа</h2>
        
        <p class="warning-text">ВАЖНО! Сохраните новый токен. Старый токен больше недействителен.</p>
        
        <div class="form-group">
          <label class="form-label"><strong>Новый токен доступа:</strong></label>
          <input
            v-model="newTokenData.token"
            type="text"
            class="form-input token-input"
            readonly
            @click="selectToken"
          />
          <button @click="copyToken" class="btn-copy-token">
            Копировать токен
          </button>
        </div>
        
        <div class="token-info">
          <p><strong>Срок действия:</strong> {{ newTokenData.lifePeriod }} часов</p>
          <p><strong>Использование:</strong> Этот токен нужен для редактирования и удаления поста</p>
        </div>
        
        <button @click="showTokenModal = false" class="btn-close-token">Закрыть</button>
      </div>
    </div>

    <div v-if="showCommentTokenModal" class="modal-backdrop" @click.self="showCommentTokenModal = false">
      <div class="modal-new-token">
        <h2 class="modal-title">Комментарий добавлен!</h2>
        
        <p class="warning-text">ВАЖНО! Сохраните токен для редактирования и удаления комментария.</p>
        
        <div class="form-group">
          <label class="form-label"><strong>Токен доступа к комментарию:</strong></label>
          <input
            v-model="commentTokenData.token"
            type="text"
            class="form-input token-input"
            readonly
            @click="$event.target.select()"
          />
          <button @click="copyCommentToken" class="btn-copy-token">
            Копировать токен
          </button>
        </div>
        
        <div class="token-info">
          <p><strong v-if="commentTokenData.lifePeriod < 5">Срок действия:</strong> {{ commentTokenData.lifePeriod - 3 }} ч</p>

          <p><strong>Использование:</strong> Этот токен нужен для редактирования и удаления вашего комментария</p>
        </div>
        
        <button @click="showCommentTokenModal = false" class="btn-close-token">Закрыть</button>
      </div>
    </div>

    <div v-if="showEditModal" class="modal-backdrop" @click.self="showEditModal = false">
      <div class="modal-edit-post">
        <h2 class="modal-title">Редактировать пост</h2>

        <div v-if="post.username !== isOthersPost.currentUsername" class="form-group">
          <label class="form-label">Токен доступа</label>
          <input
            v-model="editPostForm.accessToken"
            type="text"
            class="form-input"
            placeholder="Введите токен доступа для редактирования"
          />
        </div>
        
        <div class="form-group">
          <label class="form-label">Заголовок</label>
          <input
            v-model="editPostForm.title"
            type="text"
            class="form-input"
            placeholder="Введите заголовок"
            maxlength="200"
          />
        </div>
        
        <div class="form-group">
          <label class="form-label">Контент</label>
          <textarea
            v-model="editPostForm.content"
            class="form-textarea"
            placeholder="Введите содержимое поста"
            rows="4"
          ></textarea>
        </div>

        <div v-if="post.photo1_link || post.photo2_link || post.photo3_link" class="form-group">
          <label class="form-label">Текущие файлы:</label>
          <div class="existing-files">
            <div v-if="post.photo1_link" class="file-item-edit">
              <div class="file-info-edit">
                <img src="@/assets/images/placeholders/file.svg" alt="Файл" class="file-icon-small" />
                <div class="file-details-edit">
                  <p class="file-name-small">{{ getFileName(post.photo1_link) }}</p>
                </div>
              </div>
              <button
                type="button"
                @click="toggleDeleteFile(1)"
                :class="['btn-delete-file', { active: editPostForm.deleteFiles.includes(1) }]"
              >
                {{ editPostForm.deleteFiles.includes(1) ? 'Отменить' : 'Удалить' }}
              </button>
            </div>
            <div v-if="post.photo2_link" class="file-item-edit">
              <div class="file-info-edit">
                <img src="@/assets/images/placeholders/file.svg" alt="Файл" class="file-icon-small" />
                <div class="file-details-edit">
                  <p class="file-name-small">{{ getFileName(post.photo2_link) }}</p>
                </div>
              </div>
              <button
                type="button"
                @click="toggleDeleteFile(2)"
                :class="['btn-delete-file', { active: editPostForm.deleteFiles.includes(2) }]"
              >
                {{ editPostForm.deleteFiles.includes(2) ? 'Отменить' : 'Удалить' }}
              </button>
            </div>
            <div v-if="post.photo3_link" class="file-item-edit">
              <div class="file-info-edit">
                <img src="@/assets/images/placeholders/file.svg" alt="Файл" class="file-icon-small" />
                <div class="file-details-edit">
                  <p class="file-name-small">{{ getFileName(post.photo3_link) }}</p>
                </div>
              </div>
              <button
                type="button"
                @click="toggleDeleteFile(3)"
                :class="['btn-delete-file', { active: editPostForm.deleteFiles.includes(3) }]"
              >
                {{ editPostForm.deleteFiles.includes(3) ? 'Отменить' : 'Удалить' }}
              </button>
            </div>
          </div>
        </div>

        <div class="form-group">
          <label class="form-label">Добавить новые файлы (до {{ 3 - editPostForm.deleteFiles.length }} файлов)</label>
          <input
            ref="editFileInput"
            type="file"
            @change="handleEditFileSelect"
            accept=".pdf,.doc,.docx,.xls,.xlsx,.ppt,.pptx,.jpg,.jpeg,.png,.gif,.zip,.rar"
            multiple
            style="display: none"
          />
          <button type="button" @click="$refs.editFileInput.click()" class="btn-select-files">
            Выбрать файлы
          </button>
          <p class="file-hint">Разрешены: документы, изображения, архивы (макс 20 МБ каждый)</p>
          
          <div v-if="editPostForm.files.length > 0" class="selected-files-list">
            <div v-for="(file, index) in editPostForm.files" :key="index" class="file-item-edit">
              <div class="file-info-edit">
                <img src="@/assets/images/placeholders/file.svg" alt="Файл" class="file-icon-small" />
                <div class="file-details-edit">
                  <p class="file-name-small">{{ file.name }}</p>
                </div>
              </div>
              <button type="button" @click="removeEditFile(index)" class="btn-remove-file-x">×</button>
            </div>
          </div>
        </div>
        
        <button @click="handleEditPost" class="btn-save-post" :disabled="loading">
          {{ loading ? 'Сохранение...' : 'Сохранить' }}
        </button>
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
  </div>
</template>


<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { getPostByLink, getComments, createComment, updateComment, deleteComment as deleteCommentAPI, 
         deletePost, archivePost, updatePost, getToken, regeneratePostToken, getPostByUsernameAndLink,
         getFolders, addPostToFolder, getUsername, getMyProfile, setUsername, getIsAdmin, adminDeleteComment } from '@/api'
import AppNavbar from './AppNavbar.vue'

const router = useRouter()
const route = useRoute()
const loading = ref(false)
const commentLoading = ref(false)
const isAuthenticated = ref(false)
const isAdmin = ref(false)
const postNotFound = ref(false)
const showImageModal = ref(false)
const showEditModal = ref(false)
const showDeletePostModal = ref(false)
const showEditCommentModal = ref(false)
const showDeleteCommentModal = ref(false)
const showTokenModal = ref(false)
const showCommentTokenModal = ref(false)
const showFolderModal = ref(false)
const selectedImage = ref('')
const editFileInput = ref(null)
const editCommentFileInput = ref(null)

const post = ref(null)
const comments = ref([])
const commentFileInput = ref(null)
const folders = ref([])
const selectedFolderId = ref('')
const loadingFolders = ref(false)

const newComment = ref({
  content: '',
  file: null,
  guest_name: ''
})

const editPostForm = ref({
  title: '',
  content: '',
  accessToken: '',
  files: [],
  deleteFiles: []
})

const deletePostForm = ref({
  accessToken: ''
})

const editCommentForm = ref({
  commentId: null,
  content: '',
  accessToken: '',
  currentFile: '',
  removeFile: false,
  newFile: null
})

const deleteCommentForm = ref({
  commentId: null,
  accessToken: '',
  needsToken: false
})

const newTokenData = ref({
  token: '',
  lifePeriod: 0
})

const commentTokenData = ref({
  token: '',
  lifePeriod: 0
})

onMounted(async () => {
  isAuthenticated.value = !!getToken()
  isAdmin.value = getIsAdmin()

  if (isAuthenticated.value) {
    if (!getUsername() || !localStorage.getItem('profile_id')) {
      try {
        const profile = await getMyProfile()
        if (profile.login) {
          setUsername(profile.login)
          console.log('[PostView] Username synchronized:', profile.login)
        }
        if (profile.id) {
          localStorage.setItem('profile_id', profile.id.toString())
          console.log('[PostView] Profile ID synchronized:', profile.id)
        }
      } catch (error) {
        console.error('[PostView] Failed to sync profile data:', error)
      }
    }
  }
  
  await loadPost()
  await loadComments()
})

const hasImages = computed(() => {
  if (!post.value) return false
  return isImage(post.value.photo1_link) || isImage(post.value.photo2_link) || isImage(post.value.photo3_link)
})

const hasFiles = computed(() => {
  if (!post.value) return false
  return isFile(post.value.photo1_link) || isFile(post.value.photo2_link) || isFile(post.value.photo3_link)
})

const isOthersPost = computed(() => {
  if (!post.value) return 

  const currentUsername = getUsername()
  
  console.log('[isOthersPost] Debug:', {
    postUsername: post.value.username,
    currentUsername: currentUsername,
    isPrivate: post.value.is_private,
    routeUsername: route.params.username
  })
  
  const isOtherPost = false

  console.log(`currentUsername = ${currentUsername}`)
  console.log(`postUsername = ${post.value.username}`)
  console.log(`isOtherPost = ${isOtherPost}`)
  return {
    isOtherPost,
    currentUsername
  }
})

async function loadPost() {
  try {
    loading.value = true
    postNotFound.value = false
    const username = route.params.username
    const link = route.params.link
    
    let data
    if (username) {
      data = await getPostByUsernameAndLink(username, link)
    } else {
      data = await getPostByLink(link)
    }
    
    post.value = data.post || data
    console.log('Loaded post:', post.value)
  } catch (error) {
    console.error('Ошибка загрузки поста:', error)
    postNotFound.value = true
  } finally {
    loading.value = false
  }
}

async function loadComments() {
  try {
    const link = route.params.link
    const data = await getComments(link)
    comments.value = Array.isArray(data) ? data : (data.comments || [])
    console.log('Loaded comments:', comments.value)
  } catch (error) {
    console.error('Ошибка загрузки комментариев:', error)
    comments.value = []
  }
}

function getFileUrl(path) {
  if (!path) return ''
  return `/${path}`
}

function getFileName(path) {
  if (!path) return ''
  const parts = path.split('/')
  return parts[parts.length - 1]
}

function isImage(path) {
  if (!path) return false
  const ext = path.toLowerCase().split('.').pop()
  return ['jpg', 'jpeg', 'png', 'gif', 'webp'].includes(ext)
}

function isFile(path) {
  if (!path) return false
  return !isImage(path)
}

function isPDF(path) {
  if (!path) return false
  const ext = path.toLowerCase().split('.').pop()
  return ext === 'pdf'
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

function copyPostLink() {
  let link
  if (post.value && !post.value.is_private && post.value.username) {
    
    link = `${window.location.origin}/p/${post.value.username}/${route.params.link}`
  } else {
    
    link = `${window.location.origin}/posts/${route.params.link}`
  }
  navigator.clipboard.writeText(link).catch(err => {
    console.error('Ошибка копирования:', err)
    alert('Не удалось скопировать ссылку')
  })
}

function openImageModal(imageUrl) {
  selectedImage.value = imageUrl
  showImageModal.value = true
}

function closeImageModal() {
  showImageModal.value = false
  selectedImage.value = ''
}


function handleEdit() {

  editPostForm.value = {
    title: post.value.title || '',
    content: post.value.content || '',
    accessToken: '',
    files: [],
    deleteFiles: []
  }
  showEditModal.value = true
}

function toggleDeleteFile(fileNumber) {
  const index = editPostForm.value.deleteFiles.indexOf(fileNumber)
  if (index > -1) {
    editPostForm.value.deleteFiles.splice(index, 1)
  } else {
    editPostForm.value.deleteFiles.push(fileNumber)
  }
}

function handleEditFileSelect(event) {
  const files = Array.from(event.target.files)

  const availableSlots = 3 - editPostForm.value.deleteFiles.length
  if (editPostForm.value.files.length + files.length > availableSlots) {
    alert(`Можно выбрать максимум ${availableSlots} файлов`)
    return
  }

  for (const file of files) {
    if (file.size > 20 * 1024 * 1024) {
      alert(`Файл "${file.name}" превышает максимальный размер 20 МБ`)
      return
    }
  }
  
  editPostForm.value.files.push(...files)
  event.target.value = ''
}

function removeEditFile(index) {
  editPostForm.value.files.splice(index, 1)
}

async function handleEditPost() {
  try {
    loading.value = true
    
    const formData = new FormData()
    formData.append('title', editPostForm.value.title || '')
    formData.append('content', editPostForm.value.content || '')
    
    
    editPostForm.value.deleteFiles.forEach(fileNum => {
      formData.append(`delete_file${fileNum}`, 'true')
    })
    
    editPostForm.value.files.forEach((file, index) => {
      formData.append(`file${index + 1}`, file)
    })
    
    const link = route.params.link
    const accessToken =  editPostForm.value.accessToken
    
    await updatePost(link, formData, accessToken)
    alert('Пост успешно обновлен!')
    showEditModal.value = false
    await loadPost()
  } catch (error) {
    console.log(isAuthenticated.value)
    console.error('Ошибка обновления поста:', error)
    alert(error.response?.data?.error || 'Ошибка обновления поста')
  } finally {
    loading.value = false
  }
}

async function handleArchive() {
  if (!confirm('Архивировать пост?')) return
  
  try {
    const link = route.params.link
    await archivePost(link)
    alert('Пост архивирован!')
    router.push('/posts')
  } catch (error) {
    console.error('Ошибка архивации:', error)
    alert(error.response?.data?.error || 'Ошибка архивации поста')
  }
}

async function handleRegenerateToken() {
  if (!confirm('Перегенерировать токен доступа? Старый токен перестанет работать.')) return
  
  try {
    const link = route.params.link
    const data = await regeneratePostToken(link)
    
    newTokenData.value = {
      token: data.new_token,
      lifePeriod: data.token_expires_in_hours
    }
    showTokenModal.value = true
  } catch (error) {
    console.error('Ошибка перегенерации токена:', error)
    alert(error.response?.data?.error || 'Ошибка перегенерации токена')
  }
}

function selectToken(event) {
  event.target.select()
}

function copyToken() {
  navigator.clipboard.writeText(newTokenData.value.token).then(() => {
    alert('Токен скопирован в буфер обмена!')
  }).catch(err => {
    console.error('Ошибка копирования:', err)
    alert('Не удалось скопировать токен')
  })
}

function copyCommentToken() {
  navigator.clipboard.writeText(commentTokenData.value.token).then(() => {
    alert('Токен комментария скопирован в буфер обмена!')
  }).catch(err => {
    console.error('Ошибка копирования:', err)
    alert('Не удалось скопировать токен')
  })
}

function showAddToFolderModal() {
  if (!isAuthenticated.value) {
    alert('Для добавления поста в папку необходимо авторизоваться')
    router.push('/auth')
    return
  }
  
  selectedFolderId.value = ''
  showFolderModal.value = true
  loadFolders()
}

async function loadFolders() {
  loadingFolders.value = true
  try {
    const data = await getFolders()
    folders.value = data.folders || []
  } catch (error) {
    console.error('Ошибка загрузки папок:', error)
    alert('Ошибка загрузки папок')
  } finally {
    loadingFolders.value = false
  }
}

async function addToFolder() {
  if (!selectedFolderId.value || !post.value) {
    alert('Выберите папку')
    return
  }
  
  try {
    await addPostToFolder(selectedFolderId.value, post.value.id)
    alert('Пост добавлен в папку')
    showFolderModal.value = false
    selectedFolderId.value = ''
  } catch (error) {
    console.error('Ошибка добавления в папку:', error)
    alert(error.response?.data?.error || 'Ошибка добавления в папку')
  }
}

function goToFolders() {
  showFolderModal.value = false
  router.push('/folders')
}

async function handleDelete() {
  deletePostForm.value = {
    accessToken: ''
  }
  showDeletePostModal.value = true
}

async function confirmDeletePost() {
  try {
    loading.value = true
    const link = route.params.link
    
    const accessToken = deletePostForm.value.accessToken

    await deletePost(link, accessToken)
    alert('Пост удален!')
    showDeletePostModal.value = false
    
   
    if (isAuthenticated.value) {
      router.push('/posts')
    } else {
      router.push('/')
    }
  } catch (error) {
    console.error('Ошибка удаления:', error)
    alert(error.response?.data?.error || 'Ошибка удаления поста')
  } finally {
    loading.value = false
  }
}


function canEditComment(comment) {

  if (isAuthenticated.value && comment.profile_id) {
    return true
  }

  return !comment.profile_id
}

function canDeleteComment(comment) {
  if (isAuthenticated.value) {
    
    const currentProfileId = localStorage.getItem('profile_id')
    
    console.log('[canDeleteComment] Debug:', {
      currentProfileId,
      commentProfileId: comment.profile_id,
      postProfileId: post.value?.profile_id,
      postUserId: post.value?.user_id,
      commentId: comment.id
    })
    
    if (currentProfileId && comment.profile_id) {
      if (parseInt(currentProfileId) === comment.profile_id) {
        console.log('[canDeleteComment] Own comment - showing delete button')
        return true 
      }
    }
    
   
    const postOwnerId = post.value?.profile_id || post.value?.user_id
    if (currentProfileId && postOwnerId) {
      if (parseInt(currentProfileId) === postOwnerId) {
        console.log('[canDeleteComment] Post owner - showing delete button')
        return true 
      }
    }
    
    console.log('[canDeleteComment] Not owner - hiding delete button')

    return false
  }

  return true
}

function editComment(comment) {
  editCommentForm.value = {
    commentId: comment.id,
    content: comment.content || '',
    accessToken: '',
    currentFile: comment.photo_link || '',
    removeFile: false,
    newFile: null
  }
  showEditCommentModal.value = true
}

function closeEditCommentModal() {
  showEditCommentModal.value = false
  editCommentForm.value = {
    commentId: null,
    content: '',
    accessToken: '',
    currentFile: '',
    removeFile: false,
    newFile: null
  }
}

function handleEditCommentFileSelect(event) {
  const file = event.target.files[0]
  if (file) {
    if (file.size > 20 * 1024 * 1024) {
      alert('Файл превышает максимальный размер 20 МБ')
      return
    }
    editCommentForm.value.newFile = file
  }
  event.target.value = ''
}

async function confirmEditComment() {
  try {
    commentLoading.value = true
    
    const formData = new FormData()
    formData.append('content', editCommentForm.value.content)

    if (editCommentForm.value.removeFile) {
      formData.append('remove_file', 'true')
    }

    if (editCommentForm.value.newFile) {
      formData.append('file', editCommentForm.value.newFile)
    }
    
    const accessToken = isAuthenticated.value ? null : editCommentForm.value.accessToken
    
    await updateComment(editCommentForm.value.commentId, formData, accessToken)
    alert('Комментарий обновлен!')
    closeEditCommentModal()
    await loadComments()
  } catch (error) {
    console.error('Ошибка обновления комментария:', error)
    alert(error.response?.data?.error || 'Ошибка обновления комментария')
  } finally {
    commentLoading.value = false
  }
}

function deleteCommentAction(comment) {
  const needsToken = !isAuthenticated.value
  
  deleteCommentForm.value = {
    commentId: comment.id,
    accessToken: '',
    needsToken: needsToken
  }
  showDeleteCommentModal.value = true
}

async function confirmDeleteComment() {
  try {
    commentLoading.value = true
    
    const accessToken = deleteCommentForm.value.needsToken ? deleteCommentForm.value.accessToken : null
    
    await deleteCommentAPI(deleteCommentForm.value.commentId, accessToken)
    alert('Комментарий удален!')
    showDeleteCommentModal.value = false
    await loadComments()
  } catch (error) {
    console.error('Ошибка удаления комментария:', error)
    alert(error.response?.data?.error || 'Ошибка удаления комментария')
  } finally {
    commentLoading.value = false
  }
}

async function adminDeleteCommentAction(commentId) {
  if (!confirm('Удалить этот комментарий? (Админ)')) {
    return
  }
  
  try {
    commentLoading.value = true
    await adminDeleteComment(commentId)
    alert('Комментарий удален администратором')
    await loadComments()
  } catch (error) {
    console.error('Ошибка удаления комментария админом:', error)
    alert(error.response?.data?.error || 'Ошибка удаления комментария')
  } finally {
    commentLoading.value = false
  }
}

function handleCommentFileSelect(event) {
  const file = event.target.files[0]
  if (file) {
    if (file.size > 20 * 1024 * 1024) {
      alert('Файл превышает максимальный размер 20 МБ')
      return
    }
    newComment.value.file = file
  }
}

async function handleAddComment() {
  try {
    commentLoading.value = true
    
    const formData = new FormData()
    formData.append('content', newComment.value.content)

    if (!isAuthenticated.value && newComment.value.guest_name) {
      formData.append('guest_name', newComment.value.guest_name)
    }
    
    if (newComment.value.file) {
      formData.append('file', newComment.value.file)
    }
    
    const link = route.params.link
    const response = await createComment(link, formData)
    
    
    if (!isAuthenticated.value && response.access_token) {
      commentTokenData.value = {
        token: response.access_token,
        lifePeriod: response.token_expires_in_hours || 0
      }
      showCommentTokenModal.value = true
    } else {
      alert('Комментарий добавлен!')
    }

    newComment.value = {
      content: '',
      file: null,
      guest_name: ''
    }
    
    await loadComments()
  } catch (error) {
    console.error('Ошибка добавления комментария:', error)
    alert(error.response?.data?.error || 'Ошибка добавления комментария')
  } finally {
    commentLoading.value = false
  }
}
</script>


<style scoped lang="scss">
@import "@/assets/styles/_variables.scss";
@import "@/assets/styles/_mixins.scss";

.post-view-page {
  min-height: 100vh;
  background-color: $bg-primary;
}

.post-container {
  max-width: 915px;
  margin: 0 auto;
  padding: 33px 60px 40px;
}

.post-content {
  width: 100%;
}

.post-header {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 27px;
  gap: 20px;
}

.post-title-group {
  display: flex;
  align-items: center;
  gap: 12px;
  flex: 1;
}

.post-title {
  font-family: $font-family-base;
  font-size: 34px;
  font-weight: $font-weight-bold;
  color: #000000;
  margin: 0;
}

.btn-copy-link {
  background: none;
  border: none;
  cursor: pointer;
  padding: 0;
  display: flex;
  align-items: center;
  transition: opacity $transition-fast;
  flex-shrink: 0;
  
  &:hover {
    opacity: 0.7;
  }
}

.icon-copy {
  width: 24px;
  height: 20px;
}

.post-actions {
  display: flex;
  gap: 12px;
  flex-shrink: 0;
}

.btn-edit {
  padding: 8px 20px 8px 0px;
  background: none;
  color: #5B5B5B;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  border: none;
  cursor: pointer;
  transition: all $transition-fast;
  
  &:hover {
    opacity: 0.7;
  }
}

.btn-regenerate {
  padding: 8px 20px;
  background-color: #27AE60;
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  
  &:hover {
    background-color: darken(#27AE60, 10%);
  }
}

.btn-archive {
  padding: 8px 20px;
  background-color: #FF9500;
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  
  &:hover {
    background-color: darken(#FF9500, 10%);
  }
}

.btn-delete {
  padding: 8px 20px;
  background-color: #6A00FF;
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  
  &:hover {
    background-color: darken(#6A00FF, 10%);
  }
}

.btn-add-to-folder {
  padding: 8px 20px;
  background-color: #6A00FF;
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  
  &:hover {
    background-color: darken(#6A00FF, 10%);
  }
}

.info-guest-message {
  font-family: $font-family-base;
  font-size: 14px;
  color: #5B5B5B;
  margin: 0;
  font-style: italic;
}

.post-text {
  font-family: $font-family-base;
  font-size: 22px;
  font-weight: bold;
  font-weight: $font-weight-normal;
  color: #5B5B5B;
  margin: 0 0 18px 0;
  white-space: pre-wrap;
}

.post-images {
  display: flex;
  gap: 20px;
  flex-wrap: wrap;
  margin-bottom: 18px;
}

.image-wrapper {
  width: 225px;
  height: 169px;
  border-radius: 12px;
  overflow: hidden;
  cursor: pointer;
  position: relative;
  transition: transform $transition-base;
  
  &:hover {
    transform: scale(1.05);
    
    .image-overlay {
      opacity: 1;
    }
  }
}

.post-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.image-overlay {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background-color: rgba(0, 0, 0, 0.3);
  opacity: 0;
  transition: opacity $transition-base;
}

.post-files {
  margin-bottom: 12px;
}

.files-title {
  font-family: $font-family-base;
  font-size: 18px;
  font-weight: $font-weight-bold;
  color: #5B5B5B;
  margin: 0 0 15px 0;
}

.files-list {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.file-item {
  display: flex;
  gap: 12px;
  padding-bottom: 11px;
  border-bottom: 1px solid $border-color;
  width: 80%;

  &:last-child {
    border-bottom: none;
  }
}

.in-comment {
  width: 100%;
}

.file-icon {
  width: 31px;
  height: 31px;
  flex-shrink: 0;
}

.file-details {
  flex: 1;
}

.file-name {
  font-family: $font-family-base;
  font-size: 14px;
  color: #0084FF; 
  margin: 0;
  text-decoration: none;
  transition: all $transition-fast;
  cursor: pointer;

  &:hover {
    color: darken(#0084FF, 15%);
    text-decoration: underline;
  }
}

.btn-download {
  padding: 6px 0px 6px 16px;
  background: none;
  color: #5B5B5B;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  border: none;
  cursor: pointer;
  text-decoration: none;
  transition: all $transition-fast;
  
  &:hover {
    text-decoration: underline;
  }
}

.post-info {
  display: flex;
  gap: 20px;
  margin-bottom: 20px;
}

.info-text {
  font-family: $font-family-base;
  font-size: 14px;
  color: #5B5B5B;
}

.author-link {
  color: #0084FF;
  text-decoration: none;
  transition: color $transition-fast;
  
  &:hover {
    color: darken(#0084FF, 10%);
    text-decoration: underline;
  }
}

.info-private {
  font-family: $font-family-base;
  font-size: 14px;
  color: #0084FF;
}

.info-archive {
  font-family: $font-family-base;
  font-size: 14px;
  color: #27AE60;
}

.comments-section {
  margin-top: 30px;
  display: flex;
  flex-direction: column;
}

.comments-title {
  font-family: $font-family-base;
  font-size: 34px;
  font-weight: $font-weight-bold;
  color: #000000;
}

.no-comments {
  font-family: $font-family-base;
  font-size: 14px;
  color: #A1A1A1;
  padding: 20px 0;
}

.comments-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
  margin-bottom: 15px;
}

.comment-item {
  padding: 11px;
  border-bottom: 1px solid $border-color;
  background-color: $bg-tertiary;
  border-radius: 12px;
  width: 80%;
}

.comment-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.comment-content-wrap {
  display: flex;
  flex-direction: column;
  padding-top: 7px;
  margin-left: 17px;
}

.comment-author {
  font-family: $font-family-base;
  font-size: 14px;
  color: #A1A1A1;
  font-weight: $font-weight-bold;
  margin: 0;
}

.comment-text {
  font-family: $font-family-base;
  font-size: 18px;
  font-weight: $font-weight-normal;
  color: #000000;
  margin: 0 0 11px 0;
  white-space: pre-wrap;
}

.file-item-link {
  display: flex;
  align-items: center;
  gap: 12px;
  text-decoration: none;
  cursor: pointer;
  padding: 10px 0;
  transition: opacity $transition-fast;
  
  &:hover {
    opacity: 0.7;
  }
}

.comment-btn-wrap {
  flex-shrink: 0;
}

.comment-actions {
  display: flex;
  gap: 15px;
  align-items: center;
}

.btn-comment-edit {
  background-color: #FF9500;
  border: none;
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  cursor: pointer;
  padding: 0;
  transition: all $transition-fast;
  white-space: nowrap;
  padding: 5px 16px;
  border-radius: 7px;

  &:hover {
    opacity: 0.7;
  }
}

.btn-comment-delete {
  background-color: #6A00FF;
  color: #FFFFFF;
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 14px;
  font-weight: 400;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all 300ms ease-in-out;
  white-space: nowrap;
  padding: 5px 16px;
  font-weight: $font-weight-bold;
  
  &:hover {
    background-color: darken(#6A00FF, 10%);
  }
}

.btn-admin-delete {
  width: auto;
  height: 25px;
  padding: 0 12px;
  background-color: #FF2C41; 
  color: #FFFFFF;
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 14px;
  font-weight: 400;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all 300ms ease-in-out;
  white-space: nowrap;
  
  &:hover {
    background-color: darken(#FF2C41, 10%);
  }
}

.comment-date {
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-bold;
  color: #A1A1A1;
  margin: 0;
}

.add-comment {
  border-top: 2px solid $border-color;
  width: 80%;
}

.add-comment-title {
  font-family: $font-family-base;
  font-size: 20px;
  font-weight: $font-weight-bold;
  color: #000000;
  margin: 15px 0;
}

.comment-form {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.comment-input {
  width: 100%;
  padding: 12px;
  background-color: $bg-tertiary;
  border: 2px solid $bg-tertiary;
  border-radius: 7px;
  font-family: $font-family-base;
  font-size: 14px;
  font-weight: $font-weight-normal;
  color: $text-primary;
  transition: all $transition-fast;
  margin-bottom: 15px;
  
  &::placeholder {
    color: $text-muted;
    font-weight: $font-weight-normal;
  }
  
  &:focus {
    outline: none;
    border-color: $primary-color;
    background-color: $bg-primary;
  }
}

.comment-textarea {
  width: 100%;
  padding: 12px;
  background-color: $bg-tertiary;
  border: 2px solid $bg-tertiary;
  border-radius: 7px;
  font-family: $font-family-base;
  font-size: 14px;
  color: $text-primary;
  resize: vertical;
  min-height: 100px;
  transition: all $transition-fast;
  
  &::placeholder {
    color: $text-muted;
    font-weight: $font-weight-normal;
  }
  
  &:focus {
    outline: none;
    border-color: $primary-color;
    background-color: $bg-primary;
  }
}

.comment-form-actions {
  display: flex;
  gap: 12px;
  align-items: center;
}

.btn-submit-comment {
  padding: 10px 24px;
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

.btn-attach-file {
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

.selected-file {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px;
  background-color: $bg-tertiary;
  border-radius: 7px;
  
  span {
    flex: 1;
    font-family: $font-family-base;
    font-size: 14px;
    color: $text-secondary;
  }
}

.btn-remove-file {
  background: none;
  border: none;
  color: $error-color;
  font-size: 20px;
  cursor: pointer;
  padding: 0;
  width: 24px;
  height: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  
  &:hover {
    opacity: 0.7;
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

.modal-image-backdrop {
  background-color: rgba(0, 0, 0, 0.9);
  z-index: 9999;
}

.modal-image-content {
  position: relative;
  max-width: 90vw;
  max-height: 90vh;
}

.modal-image {
  max-width: 100%;
  max-height: 90vh;
  object-fit: contain;
}

.btn-close-image {
  position: absolute;
  top: -40px;
  right: 0;
  background: none;
  border: none;
  color: $bg-primary;
  font-size: 40px;
  cursor: pointer;
  padding: 0;
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  
  &:hover {
    opacity: 0.7;
  }
}


.post-not-found {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 80px 20px;
  text-align: center;
}

.not-found-title {
  font-family: $font-family-base;
  font-size: 34px;
  font-weight: $font-weight-bold;
  color: #FF2C41; 
  margin: 0 0 16px 0;
}

.not-found-message {
  font-family: $font-family-base;
  font-size: 16px;
  color: $text-secondary;
  margin: 0 0 32px 0;
  max-width: 400px;
}

.btn-go-home {
  padding: 12px 32px;
  background-color: $primary-color; 
  color: $bg-primary;
  font-family: $font-family-base;
  font-size: 16px;
  font-weight: $font-weight-bold;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all $transition-base;
  
  &:hover {
    background-color: darken($primary-color, 10%);
  }
}

@media (max-width: 1100px) {
  .post-container {
    padding: 33px 60px 40px;
  }

  .file-name {
    word-wrap: break-word;
    overflow-wrap: break-word;
    word-break: break-all;
  }
}

@media (max-width: 768px) {
  .post-images {
    flex-wrap: nowrap;
  }

  .post-title {
    font-size: 24px;
    
  }
  
  .image-wrapper {
    aspect-ratio: 225 / 169;
  }

  .comments-section {
    margin-top: 20px;
  }

  .comments-title {
    margin-bottom: 10px;
  }
}

@media (max-width: 560px) {
  .post-actions {
    display: grid;
    grid-template-columns: 1fr 1fr;

    justify-items: center;
    flex-direction: column;
    align-items: center;
  }

  .post-container {
    padding: 13px 20px 20px;
  }

  .file-item, .comment-file, .comment-item,
  .comment-item .file-item, .btn-edit, 
  .btn-regenerate, .btn-archive, .btn-delete,
  .add-comment {
    width: 100%;
  }
}

@media (max-width: 470px) {
  .post-header {
    align-items: normal;
  }
  .post-actions {
    flex-direction: column;
  }

  .file-item {
    align-items: flex-start;
    flex-direction: column;
  }

  .comment-header {
    flex-direction: column;
    align-items: flex-start;
  }

  .btn-download {
    color: $primary-color;
    padding: 6px 0px;
  }

  .comment-author {
    margin-bottom: 7px;
  }
}


.modal-edit-post {
  min-width: 520px;
  background-color: #FFFFFF;
  border-radius: 12px;
  padding: 22px 26px 22px 26px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
  overflow-y: auto;
  position: relative;
}

.modal-title {
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 34px;
  font-weight: 700;
  color: #000000;
  margin: 0 0 12px 0;
}

.form-group {
  margin-bottom: 0px;
}

.form-label {
  display: block;
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 14px;
  font-weight: 400;
  color: #5B5B5B;
  margin-bottom: 5px;
}

.form-input {
  width: 468px;
  height: 32px;
  padding: 0 12px;
  background-color: #D9D9D9;
  border: 2px solid transparent;
  border-radius: 7px;
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 14px;
  font-weight: 700;
  color: #5B5B5B;
  transition: all 300ms ease-in-out;
  box-sizing: border-box;
  
  &::placeholder {
    color: #A1A1A1;
    font-weight: 700;
  }
  
  &:focus {
    outline: none;
    border-color: #0084FF;
    background-color: #FFFFFF;
  }
}

.form-textarea {
  width: 468px;
  min-height: 200px;
  padding: 12px;
  background-color: #D9D9D9;
  border: 2px solid transparent;
  border-radius: 7px;
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 14px;
  font-weight: 700;
  color: #5B5B5B;
  resize: vertical;
  transition: all 300ms ease-in-out;
  box-sizing: border-box;
  
  &::placeholder {
    color: #A1A1A1;
    font-weight: 700;
  }
  
  &:focus {
    outline: none;
    border-color: #0084FF;
    background-color: #FFFFFF;
  }
}

.existing-files {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-top: 10px;
}

.file-item-edit {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 0;
  border-bottom: 1px solid #D9D9D9;
  
  &:last-child {
    border-bottom: none;
  }
}

.file-info-edit {
  margin-right: 30px;
  display: flex;
  align-items: center;
  gap: 10px;
  flex: 1;
}

.file-icon-small {
  width: 20px;
  height: 20px;
  flex-shrink: 0;
}

.file-details-edit {
  flex: 1;
}

.file-name-small {
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 13px;
  color: #5B5B5B;
  margin: 0;
}

.btn-delete-file {
  padding: 8px 16px;
  background-color: #6A00FF;
  color: #FFFFFF;
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 13px;
  font-weight: 400;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all 300ms ease-in-out;
  
  &:hover {
    background-color: #5500CC;
  }
  
  &.active {
    background-color: #27AE60;
  }
}

.btn-select-files {
  padding: 10px 24px;
  background-color: #6A00FF;
  color: #FFFFFF;
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 14px;
  font-weight: 400;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all 300ms ease-in-out;
  margin-top: 5px;
  
  &:hover {
    background-color: #5500CC;
  }
}

.file-hint {
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 12px;
  color: #5B5B5B;
  margin: 5px 0 0 0;
}

.selected-files-list {
  margin-top: 10px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.btn-remove-file-x {
  background: none;
  border: none;
  color: #FF2C41;
  font-size: 20px;
  cursor: pointer;
  padding: 0;
  width: 24px;
  height: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  
  &:hover {
    opacity: 0.7;
  }
}

.btn-save-post {
  width: 100%;
  padding: 12px;
  background-color: #FF9500;
  color: #FFFFFF;
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 16px;
  font-weight: 700;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all 300ms ease-in-out;
  margin-top: 10px;
  
  &:hover:not(:disabled) {
    background-color: #CC7700;
  }
  
  &:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
}

.modal-delete-post {
  width: 520px;
  background-color: #FFFFFF;
  border-radius: 12px;
  padding: 22px 26px 41px 26px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
  position: relative;
}

.modal-edit-comment {
  width: 520px;
  background-color: #FFFFFF;
  border-radius: 12px;
  padding: 22px 26px 22px 26px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
  overflow-y: auto;
  position: relative;
}

.selected-file-edit {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px;
  background-color: #D9D9D9;
  border-radius: 7px;
  margin-top: 10px;
  
  span {
    flex: 1;
    font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
    font-size: 14px;
    color: #5B5B5B;
  }
}

.modal-delete-comment {
  width: 520px;
  background-color: #FFFFFF;
  border-radius: 12px;
  padding: 22px 26px 41px 26px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
  position: relative;
}

.btn-confirm-delete {
  width: 100%;
  padding: 12px;
  background-color: #6A00FF;
  color: #FFFFFF;
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 16px;
  font-weight: 700;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all 300ms ease-in-out;
  margin-top: 20px;
  
  &:hover:not(:disabled) {
    background-color: #5500CC;
  }
  
  &:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
}

.modal-new-token {
  width: 520px;
  background-color: #FFFFFF;
  border-radius: 12px;
  padding: 22px 26px 41px 26px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
  position: relative;
}

.warning-text {
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 14px;
  color: #FF9500;
  margin: 15px 0;
  padding: 10px;
  background-color: #FFF3E0;
  border-radius: 7px;
  border-left: 4px solid #FF9500;
}

.token-input {
  font-family: 'Courier New', monospace;
  font-size: 13px;
  background-color: #F5F5F5;
  cursor: pointer;
  user-select: all;
}

.btn-copy-token {
  width: 100%;
  padding: 10px;
  background-color: #0084FF;
  color: #FFFFFF;
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 14px;
  font-weight: 700;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all 300ms ease-in-out;
  margin-top: 10px;
  
  &:hover {
    background-color: #0066CC;
  }
}

.token-info {
  margin: 20px 0;
  padding: 15px;
  background-color: #F5F5F5;
  border-radius: 7px;
  
  p {
    font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
    font-size: 14px;
    color: #5B5B5B;
    margin: 8px 0;
    
    strong {
      color: #000000;
    }
  }
}

.btn-close-token {
  width: 100%;
  padding: 12px;
  background-color: #5B5B5B;
  color: #FFFFFF;
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 16px;
  font-weight: 700;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all 300ms ease-in-out;
  
  &:hover {
    background-color: #404040;
  }
}

.modal-add-to-folder {
  width: 520px;
  background-color: #FFFFFF;
  border-radius: 12px;
  padding: 22px 26px 41px 26px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
  position: relative;
}

.loading-state {
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 14px;
  color: #5B5B5B;
  text-align: center;
  padding: 20px;
}

.empty-state {
  text-align: center;
  padding: 20px 0;
  
  p {
    font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
    font-size: 14px;
    color: #5B5B5B;
    margin: 0 0 15px 0;
  }
}

.btn-go-to-folders {
  padding: 10px 24px;
  background-color: #0084FF;
  color: #FFFFFF;
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 14px;
  font-weight: 700;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all 300ms ease-in-out;
  
  &:hover {
    background-color: #0066CC;
  }
}

.modal-form {
  margin-top: 15px;
}

.form-select {
  width: 468px;
  height: 36px;
  padding: 0 12px;
  background-color: #D9D9D9;
  border: 2px solid transparent;
  border-radius: 7px;
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 14px;
  font-weight: 700;
  color: #5B5B5B;
  transition: all 300ms ease-in-out;
  box-sizing: border-box;
  cursor: pointer;
  
  &:focus {
    outline: none;
    border-color: #0084FF;
    background-color: #FFFFFF;
  }
  
  option {
    font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
    font-size: 14px;
    color: #5B5B5B;
  }
}

.modal-buttons {
  display: flex;
  gap: 12px;
  margin-top: 20px;
}

.btn-modal-save {
  flex: 1;
  padding: 12px;
  background-color: #27AE60;
  color: #FFFFFF;
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 16px;
  font-weight: 700;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all 300ms ease-in-out;
  
  &:hover:not(:disabled) {
    background-color: darken(#27AE60, 10%);
  }
  
  &:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
}

.btn-modal-cancel {
  flex: 1;
  padding: 12px;
  background-color: #5B5B5B;
  color: #FFFFFF;
  font-family: Arial, "Helvetica Neue", Helvetica, sans-serif;
  font-size: 16px;
  font-weight: 700;
  border: none;
  border-radius: 7px;
  cursor: pointer;
  transition: all 300ms ease-in-out;
  
  &:hover {
    background-color: #404040;
  }
}
</style>