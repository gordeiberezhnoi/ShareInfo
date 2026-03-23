import { createRouter, createWebHistory } from 'vue-router'
import Home from '@/components/Home.vue'

const routes = [
  {
    path: '/',
    name: 'Home',
    component: Home
  },
  {
    path: '/auth',
    name: 'Auth',
    component: () => import('@/components/Auth.vue')
  },
  {
    path: '/profile',
    name: 'Profile',
    component: () => import('@/components/Profile.vue')
  },
  {
    path: '/posts',
    name: 'PostList',
    component: () => import('@/components/PostList.vue')
  },
  {
    path: '/posts/create',
    name: 'PostCreate',
    component: () => import('@/components/PostCreate.vue')
  },
  {
    path: '/posts/:link',
    name: 'PostView',
    component: () => import('@/components/PostView.vue')
  },
  {
    path: '/p/:username/:link',
    name: 'PublicPostView',
    component: () => import('@/components/PostView.vue')
  },
  {
    path: '/folders',
    name: 'Folders',
    component: () => import('@/components/Folders.vue')
  },
  {
    path: '/folders/p/:folder_name',
    name: 'PrivateFolderView',
    component: () => import('@/components/FolderView.vue')
  },
  {
    path: '/folders/:username/:folder_name',
    name: 'PublicFolderView',
    component: () => import('@/components/FolderView.vue')
  },
  {
    path: '/notifications',
    name: 'Notifications',
    component: () => import('@/components/Notifications.vue')
  },
  {
    path: '/my-comments',
    name: 'MyComments',
    component: () => import('@/components/MyComments.vue')
  },
  {
    path: '/admin',
    name: 'Admin',
    component: () => import('@/components/Admin.vue')
  },
  {
    path: '/admin/posts/:link',
    name: 'AdminPostView',
    component: () => import('@/components/PostView.vue')
  },
  {
    path: '/p/:username',
    name: 'PublicProfile',
    component: () => import('@/components/PublicProfile.vue')
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router
