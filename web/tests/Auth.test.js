import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import Auth from '../src/components/Auth.vue'

describe('Auth Component', () => {
  it('renders login form', () => {
    const wrapper = mount(Auth)

    expect(wrapper.exists()).toBe(true)
  
    expect(wrapper.find('input[type="text"]').exists()).toBe(true)
    expect(wrapper.find('input[type="password"]').exists()).toBe(true)
  })

  it('has login and register tabs', () => {
    const wrapper = mount(Auth)
   
    const tabs = wrapper.findAll('.tab-button')
    expect(tabs.length).toBeGreaterThanOrEqual(2)
  })

  it('validates required fields', async () => {
    const wrapper = mount(Auth)
 
    const form = wrapper.find('form')
    expect(form.exists()).toBe(true)
    
    const loginInput = wrapper.find('input[type="text"]')
    expect(loginInput.attributes('required')).toBeDefined()
  })
})
