import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import SlotsView from '../SlotsView.vue'
import slots from '@/i18n/locales/en/slots'
import type { SlotRound, SlotStatus } from '@/api/slots'

const api = vi.hoisted(() => ({ status: vi.fn(), spin: vi.fn(), settle: vi.fn() }))
vi.mock('@/api/slots', () => ({ slotsAPI: api }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showSuccess: vi.fn(), showWarning: vi.fn() }) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ user: { id: 42 }, refreshUser: vi.fn().mockResolvedValue({}) }) }))
vi.mock('vue-router', () => ({ onBeforeRouteLeave: vi.fn() }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/components/common/BaseDialog.vue', () => ({ default: { props: ['show', 'title'], emits: ['close'], template: '<div v-if="show" role="dialog"><h2>{{ title }}</h2><button aria-label="Close" @click="$emit(\'close\')">Close</button><slot /><slot name="footer" /></div>' } }))

let wrapper: VueWrapper | undefined
let state: SlotStatus
const pending = (id = 1): SlotRound => ({ id, request_id: crypto.randomUUID(), date: '2026-12-07', tier: 'free', outcome: 'small', cost: 0, principal: 0, reward: .5, streak_bonus: 0, bomb: 0, streak: 1, status: 'pending', awarded: 0, balance_after: 100, created_at: new Date().toISOString(), expires_at: new Date(Date.now() + 60000).toISOString(), settled_at: null })
const button = (name: string) => wrapper!.findAll('button').find(b => b.text() === name)!
async function render() { wrapper = mount(SlotsView, { global: { plugins: [createI18n({ legacy: false, locale: 'en', messages: { en: { slots } } })] } }); await flushPromises() }
beforeEach(() => {
  vi.clearAllMocks(); sessionStorage.clear()
  state = { enabled: true, today: '2026-12-07', timezone: 'Asia/Shanghai', server_time: new Date().toISOString(), balance: 100, today_net: 0, pending: null, records: [], tiers: [{ id: 'free', cost: 0, daily_limit: 20, bomb_rate: .02, base_bomb_probability: 300, first_reward: .5, streak_bonuses: [1, 2.5, 10], outcomes: [
    { id: 'miss', kind: 'miss', probability: 4700, reward: 0 },
    { id: 'small', kind: 'win', probability: 5000, reward: .5 },
    { id: 'bomb', kind: 'bomb', probability: 300, reward: 0 }
  ], remaining: 20, streak: 0, bomb_used: 0, max_bomb: 2 }] }
  api.status.mockImplementation(async () => structuredClone({ ...state, server_time: new Date().toISOString() }))
  api.spin.mockImplementation(async (_tier: string, key: string) => { const r = pending(api.spin.mock.calls.length); r.request_id = key; state.pending = r; state.records.unshift(r); return structuredClone(r) })
  api.settle.mockImplementation(async (id: number, action: string) => { const r = state.records.find(r => r.id === id)!; r.status = action === 'double' ? 'double_lost' : 'collected'; r.awarded = action === 'double' ? 0 : .5; state.pending = null; return structuredClone(r) })
})
afterEach(() => { wrapper?.unmount(); wrapper = undefined; vi.useRealTimers() })

describe('Lucky Slots reward flow', () => {
  it('shows the guarantee and stops a batch when collecting a prize raises the bomb chance', async () => {
    state.high_balance_threshold = 200
    state.balance = 200
    const tier = state.tiers[0]
    tier.high_balance_bomb_probability = 825
    await render()
    expect(wrapper!.text()).toContain('first free spin today has a 0% bomb chance')
    expect(wrapper!.text()).toContain('8.25% above $200.00 and 3% otherwise')
    await button('5 free spins').trigger('click')
    await flushPromises()
    expect(api.spin.mock.calls[0][2]).toBe(300)
    tier.remaining--
    state.balance = 200.5
    tier.outcomes[0].probability = 4175
    tier.outcomes[2].probability = 825
    await button('Collect $0.50').trigger('click')
    await flushPromises()
    expect(api.spin).toHaveBeenCalledTimes(1)
    expect(wrapper!.text()).toContain('Current bomb chance is 8.25%')
    expect(wrapper!.text()).toContain(slots.oddsChanged)
    await button('Spin').trigger('click')
    expect(api.spin.mock.calls[1][2]).toBe(825)
  })
  it('refreshes changed odds and clears the rejected request without automatically retrying', async () => {
    api.spin.mockRejectedValueOnce({ status: 409, reason: 'SLOT_ODDS_CHANGED' })
    await render()
    await button('Spin').trigger('click')
    await flushPromises()
    expect(api.status).toHaveBeenCalledTimes(2)
    expect(api.spin).toHaveBeenCalledTimes(1)
    expect(wrapper!.text()).toContain(slots.oddsChanged)
    expect(sessionStorage.getItem('slots-round-42')).toBeNull()
  })
  it('pauses a five-spin batch at each reward and resumes only after settlement', async () => {
    await render(); await button('5 free spins').trigger('click'); await flushPromises()
    expect(api.spin).toHaveBeenCalledTimes(1)
    expect(wrapper!.find('[role="dialog"]').exists()).toBe(true)
    await button('Collect $0.50').trigger('click'); await flushPromises()
    expect(api.settle).toHaveBeenCalledWith(1, 'collect')
    expect(api.spin).toHaveBeenCalledTimes(2)
    expect(wrapper!.find('[role="dialog"]').exists()).toBe(true)
  })
  it('closes the reward dialog by collecting and never redraws a settled failed double', async () => {
    await render(); await button('Spin').trigger('click'); await flushPromises()
    await button('Double to $1.00').trigger('click'); await flushPromises()
    expect(api.settle).toHaveBeenCalledTimes(1)
    expect(api.settle).toHaveBeenCalledWith(1, 'double')
    expect(wrapper!.find('[role="dialog"]').exists()).toBe(false)
    await button('Spin').trigger('click'); await flushPromises()
    await wrapper!.find('[aria-label="Close"]').trigger('click'); await flushPromises()
    expect(api.settle).toHaveBeenLastCalledWith(2, 'collect')
  })
  it('restores a pending reward after reload and automatically collects it on timeout', async () => {
    vi.useFakeTimers(); state.pending = pending(); state.records = [state.pending]
    await render(); expect(wrapper!.find('[role="dialog"]').exists()).toBe(true)
    await vi.advanceTimersByTimeAsync(61000); await flushPromises()
    expect(api.settle).toHaveBeenCalledTimes(1)
    expect(api.settle).toHaveBeenCalledWith(1, 'collect')
  })
  it('retries an uncertain request with the same ID, including after remount', async () => {
    api.spin.mockRejectedValueOnce(new Error('connection lost'))
    await render(); await button('Spin').trigger('click'); await flushPromises()
    const key = api.spin.mock.calls[0][1]
    wrapper!.unmount(); wrapper = undefined
    await render(); await button('Retry this round').trigger('click'); await flushPromises()
    expect(api.spin.mock.calls[1]).toEqual(['free', key, 300])
    expect(sessionStorage.getItem('slots-round-42')).toBeNull()
  })
})
