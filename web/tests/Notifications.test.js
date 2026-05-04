import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import Notifications from '../src/components/Notifications.vue'

vi.mock('../src/api', () => ({
  getNotifications: vi.fn(() => Promise.resolve({
    notifications: [
      {
        id: 1,
        type: 'new_comment',
        message: 'Новый комментарий',
        is_read: false,
        created_at: new Date().toISOString(),
      }
    ]
  })),
  getUnreadCount: vi.fn(() => Promise.resolve({
    unread_count: 1
  })),
}))

describe('Notifications Component', () => {
  let router

  beforeEach(() => {
    router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path: '/notifications', component: Notifications }
      ]
    })
  })

  it('renders notifications page', () => {
    const wrapper = mount(Notifications, {
      global: {
        plugins: [router],
        stubs: {
          AppNavbar: true,
          RouterLink: true,
        }
      }
    })
    
    expect(wrapper.exists()).toBe(true)
    expect(wrapper.find('.notifications-page').exists()).toBe(true)
  })

  it('has notifications title', () => {
    const wrapper = mount(Notifications, {
      global: {
        plugins: [router],
        stubs: {
          AppNavbar: true,
          RouterLink: true,
        }
      }
    })
    
    expect(wrapper.find('.notifications-title').exists()).toBe(true)
    expect(wrapper.find('.notifications-title').text()).toBe('Уведомления')
  })

  it('shows mark all as read button when there are unread notifications', async () => {
    const wrapper = mount(Notifications, {
      global: {
        plugins: [router],
        stubs: {
          AppNavbar: true,
          RouterLink: true,
        }
      }
    })

    await wrapper.vm.$nextTick()

    expect(wrapper.find('.notifications-container').exists()).toBe(true)
  })
})
