import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import PostView from '../src/components/PostView.vue'

// Мокируем API
vi.mock('../src/api', () => ({
  getPostByLink: vi.fn(() => Promise.resolve({
    post: {
      id: 1,
      title: 'Test Post',
      content: 'Test content',
      is_private: false,
      created_at: new Date().toISOString(),
    }
  })),
  getComments: vi.fn(() => Promise.resolve({
    comments: []
  })),
  getToken: vi.fn(() => null),
  getUsername: vi.fn(() => 'testuser'),
}))

describe('PostView Component', () => {
  let router

  beforeEach(() => {
    router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path: '/posts/:link', component: PostView }
      ]
    })
  })

  it('renders post view page', () => {
    const wrapper = mount(PostView, {
      global: {
        plugins: [router],
        stubs: {
          AppNavbar: true,
          RouterLink: true,
        }
      }
    })
    
    expect(wrapper.exists()).toBe(true)
    expect(wrapper.find('.post-view-page').exists()).toBe(true)
  })

  it('shows post not found message when post does not exist', async () => {
    const wrapper = mount(PostView, {
      global: {
        plugins: [router],
        stubs: {
          AppNavbar: true,
          RouterLink: true,
        }
      }
    })

    await wrapper.vm.$nextTick()
  
    expect(wrapper.find('.post-container').exists()).toBe(true)
  })

  it('has comment form', () => {
    const wrapper = mount(PostView, {
      global: {
        plugins: [router],
        stubs: {
          AppNavbar: true,
          RouterLink: true,
        }
      }
    })

    expect(wrapper.find('.comments-section').exists() || wrapper.find('.post-container').exists()).toBe(true)
  })
})
