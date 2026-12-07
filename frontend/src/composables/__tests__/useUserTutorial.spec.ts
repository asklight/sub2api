import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, reactive } from 'vue'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { createMemoryHistory, createRouter, RouterView } from 'vue-router'
import type { Config, Driver, DriveStep } from 'driver.js'
import { useUserTutorial } from '../useUserTutorial'
import { useUserTutorialStore } from '@/stores/userTutorial'
import { getUserLessons } from '@/components/Guide/userLessons'
import tutorialMessages from '@/i18n/locales/en/tutorial'

const mocks = vi.hoisted(() => ({ driver: vi.fn(), success: vi.fn(), warning: vi.fn() }))
const auth = reactive<{ user: { id: number; role: string } | null; isSimpleMode: boolean }>({ user: { id: 1, role: 'user' }, isSimpleMode: false })
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showSuccess: mocks.success, showWarning: mocks.warning }) }))
vi.mock('driver.js', () => ({ driver: mocks.driver }))

let wrapper: VueWrapper | undefined
let config: Config
let driverInstance: Driver
let steps: DriveStep[]
let activeIndex: number
let active: boolean
let mutations: number
const page = defineComponent({
  template: '<section><button data-tour="keys-create-btn" @click="submit">Create</button><div v-for="id in ids" :key="id" :data-user-guide="id" /></section>',
  setup: () => ({ ids: ['import', 'use-key-button'], submit: () => mutations++ }),
})
async function render(guard = false) {
  const pinia = createPinia()
  const router = createRouter({ history: createMemoryHistory(), routes: ['/guide', '/keys'].map(path => ({ path, component: page })) })
  await router.push('/guide'); await router.isReady()
  if (guard) router.beforeEach(to => to.path === '/keys' ? false : true)
  const host = defineComponent({ components: { RouterView }, setup() { useUserTutorial(); return {} }, template: '<RouterView />' })
  wrapper = mount(host, { attachTo: document.body, global: { plugins: [pinia, router, createI18n({ legacy: false, locale: 'en', messages: { en: { tutorial: tutorialMessages, common: { next: 'Next', back: 'Back' } } } })] } })
  await flushPromises()
  return { router, store: useUserTutorialStore(pinia) }
}
async function next() { config.onNextClick?.(undefined, {}, { config, state: {}, driver: driverInstance }); await flushPromises() }
beforeEach(() => {
  vi.clearAllMocks(); localStorage.clear(); auth.user = { id: 1, role: 'user' }; auth.isSimpleMode = false; mutations = 0
  active = false; activeIndex = 0; steps = []
  vi.spyOn(Element.prototype, 'getBoundingClientRect').mockReturnValue({ width: 100, height: 40 } as DOMRect)
  vi.stubGlobal('matchMedia', () => ({ matches: false }))
  mocks.driver.mockImplementation((options: Config) => {
    config = options
    driverInstance = {
      isActive: () => active, getConfig: () => config, setConfig: value => { config = value; steps = value.steps ?? [] },
      drive: (index = 0) => { active = true; activeIndex = index }, moveTo: index => { activeIndex = index },
      destroy: () => { active = false; config.onDestroyed?.(undefined, {}, { config, state: {}, driver: driverInstance }) },
    } as Driver
    return driverInstance
  })
})
afterEach(() => { wrapper?.unmount(); wrapper = undefined; document.body.innerHTML = ''; vi.restoreAllMocks(); vi.unstubAllGlobals() })

describe('User tutorials', () => {
  it('navigates across pages, completes a lesson, and replays it without triggering business actions', async () => {
    const { router, store } = await render()
    store.start('start'); await flushPromises()
    expect(active).toBe(true); expect(activeIndex).toBe(0); expect(router.currentRoute.value.path).toBe('/keys')
    await next(); expect(router.currentRoute.value.path).toBe('/keys'); expect(activeIndex).toBe(1)
    for (let i = 1; i < getUserLessons()[0].steps.length; i++) await next()
    expect(store.activeLesson).toBeNull(); expect(active).toBe(false); expect(mocks.success).toHaveBeenCalledOnce()
    expect(mutations).toBe(0)
    store.start('start'); await flushPromises()
    expect(active).toBe(true); expect(activeIndex).toBe(0)
  })
  it('exits cleanly and can be reopened immediately', async () => {
    const { store } = await render(); store.start('start'); await flushPromises()
    expect(steps.every(step => step.disableActiveInteraction)).toBe(true)
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    expect(active).toBe(false)
    expect(document.documentElement.classList.contains('user-tutorial-active')).toBe(false)
    store.start('start'); await flushPromises(); expect(active).toBe(true)
  })
  it('respects navigation guards instead of bypassing a pending operation', async () => {
    const { router, store } = await render(true); store.start('start'); await flushPromises()
    expect(router.currentRoute.value.path).toBe('/guide'); expect(active).toBe(false)
    expect(mocks.warning).toHaveBeenCalledOnce()
  })
  it('cancels an active lesson when the account changes', async () => {
    const { store } = await render(); store.start('start'); await flushPromises()
    auth.user = { id: 2, role: 'user' }; await flushPromises()
    expect(active).toBe(false); expect(store.activeLesson).toBeNull()
  })
  it('also supports simple mode without browser storage or completion flags', async () => {
    auth.isSimpleMode = true
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => { throw new Error('Storage unavailable') })
    const { store } = await render()
    expect(store.lessons.map(lesson => lesson.id)).toEqual(['start'])
    expect(store.lessons.flatMap(lesson => lesson.steps).every(step => ['/keys', '/guide'].includes(step.route))).toBe(true)
    expect(() => store.start('start')).not.toThrow(); await flushPromises(); expect(active).toBe(true)
  })
})
