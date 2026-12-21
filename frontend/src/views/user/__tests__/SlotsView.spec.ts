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
    tier.base_bomb_rate = 0.02
    await render()
    expect(wrapper!.text()).toContain('This round: First-play guarantee · Bomb chance 0% · Extra deduction 0% · Multiplier ×1')
    expect(wrapper!.text()).not.toContain('This round: Base · Bomb chance 8.25%')
    expect(wrapper!.text()).not.toContain('Current effective bomb chance is 0%')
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
    expect(wrapper!.text()).toContain('This round: High balance · Bomb chance 8.25% · Extra deduction 2% · Multiplier ×1')
    expect(wrapper!.text()).toContain(slots.oddsChanged)
    await button('Spin').trigger('click')
    expect(api.spin.mock.calls[1][2]).toBe(825)
  })
  it('shows effective balance rules and forces a free-spin guarantee to zero bomb chance', async () => {
    state.high_balance_threshold = 200
    const tier = state.tiers[0]
    tier.balance_rule = 'base'
    tier.reward_multiplier = 1
    tier.rules_key = 'rules-base'
    tier.balance_rules = [
      { id: 'low', threshold: 50, bomb_probability: 100, bomb_rate: 0.01, reward_multiplier: 1.2 },
      { id: 'high', threshold: 200, bomb_probability: 425, bomb_rate: 0.04, reward_multiplier: 1 },
      { id: 'super', threshold: 500, bomb_probability: 425, bomb_rate: 0.04, reward_multiplier: 1 }
    ]
    await render()
    expect(wrapper!.text()).toContain('Current applicable tier: Base')
    expect(wrapper!.text()).toContain('This round: First-play guarantee · Bomb chance 0% · Extra deduction 0% · Multiplier ×1')
    expect(wrapper!.text()).toContain('Standard-round rules')
    expect(wrapper!.text()).toContain('balance < $50.00')
    expect(wrapper!.text()).toContain('balance > $200.00 and ≤ $500.00')
    expect(wrapper!.text()).toContain('deduction 4%')
    expect(wrapper!.text()).toContain('multiplier ×1')
    expect(wrapper!.text()).toContain('first free-spin guarantee by ×1.2')
    expect(wrapper!.text()).toContain(slots.guaranteed)
    expect(wrapper!.text()).not.toContain('Balance percentage penalty')
    await button('Spin').trigger('click')
    await flushPromises()
    expect(api.spin.mock.calls[0][3]).toBe('rules-base')
  })
  it('stops a batch when only the effective deduction rate changes', async () => {
    state.tiers[0].balance_rule = 'base'
    state.tiers[0].reward_multiplier = 1
    state.tiers[0].rules_key = 'rules-rate-a'
    await render()
    await button('5 free spins').trigger('click')
    await flushPromises()
    expect(api.spin.mock.calls[0][3]).toBe('rules-rate-a')
    const tier = state.tiers[0]
    tier.remaining--
    tier.rules_key = 'rules-rate-b'
    tier.bomb_rate = 0.03
    tier.outcomes[0].probability = 4400
    tier.outcomes[2].probability = 600
    await button('Collect $0.50').trigger('click')
    await flushPromises()
    expect(api.spin).toHaveBeenCalledTimes(1)
    expect(wrapper!.text()).toContain(slots.oddsChanged)
    expect(wrapper!.text()).toContain('Extra deduction 3%')
  })
  it('keeps the sent expected_bomb_probability at the server pool probability during the first free play', async () => {
    const tier = state.tiers[0]
    tier.base_bomb_rate = 0.02
    await render()
    expect(wrapper!.text()).toContain('This round: First-play guarantee · Bomb chance 0% · Extra deduction 0% · Multiplier ×1')
    expect(wrapper!.text()).toContain('No low-, high- or super-balance rules are enabled')
    expect(wrapper!.text()).toContain('First-play guarantee50%$0.50')
    await button('Spin').trigger('click')
    await flushPromises()
    expect(api.spin.mock.calls[0][2]).toBe(300)
  })
  it('reports an unreachable exact base rate instead of the effective rate', async () => {
    const tier = state.tiers[0]
    tier.remaining = 0
    tier.bomb_rate = 0.15
    tier.base_bomb_rate = 0.04
    tier.balance_rules = [{ id: 'high', threshold: 200, bomb_probability: 1000, bomb_rate: 0.15, reward_multiplier: 1 }]
    await render()
    expect(wrapper!.text()).toContain('Standard-round base: bomb chance 3%, extra deduction 4%, multiplier ×1.')
    expect(wrapper!.text()).not.toContain('extra deduction 15%')
  })
  it('shows the low/high/super ranges without duplicating high-tier priority', async () => {
    const tier = state.tiers[0]
    tier.balance_rules = [
      { id: 'low', threshold: 50, bomb_probability: 100, bomb_rate: 0.01, reward_multiplier: 1.2 },
      { id: 'high', threshold: 200, bomb_probability: 425, bomb_rate: 0.04, reward_multiplier: 1 },
      { id: 'super', threshold: 500, bomb_probability: 425, bomb_rate: 0.04, reward_multiplier: 1 }
    ]
    await render()
    expect(wrapper!.text()).toContain('balance > $200.00 and ≤ $500.00')
    expect(wrapper!.text()).not.toContain('super takes priority')
  })
  it('keeps a zero bomb chance out of max loss and does not duplicate first-play summary', async () => {
    const tier = state.tiers[0]
    tier.remaining = 0
    tier.outcomes[0].probability = 9700
    tier.outcomes[2].probability = 0
    tier.max_bomb = 99
    await render()
    expect(wrapper!.text()).toContain('Maximum loss this round: $0.00 (including fee)')
    expect(wrapper!.text()).toContain('This round: Base · Bomb chance 0% · Extra deduction 2% · Multiplier ×1')
    expect(wrapper!.text()).not.toContain('Current effective bomb chance is 0%')
    tier.outcomes[0].probability = 10000
    await wrapper!.unmount()
    wrapper = undefined
    await render()
    expect(wrapper!.text()).toContain('Maximum loss this round: $0.00 (including fee)')
  })
  it('does not add max_bomb when the actual pool bomb chance is zero and keeps paid fees', async () => {
    state.tiers.push({
      id: 'normal', cost: 5, daily_limit: 5, bomb_rate: 0.03, base_bomb_probability: 0, base_bomb_rate: 0.03,
      first_reward: 0, streak_bonuses: [5, 15, 50], outcomes: [
        { id: 'miss', kind: 'miss', probability: 9700, reward: 0 },
        { id: 'refund', kind: 'refund', probability: 300, reward: 0 },
        { id: 'bomb', kind: 'bomb', probability: 0, reward: 0 }
      ], remaining: 5, streak: 0, bomb_used: 0, max_bomb: 99
    })
    await render()
    await wrapper!.findAll('button').find(button => button.text().startsWith('Standard'))!.trigger('click')
    await flushPromises()
    expect(wrapper!.text()).toContain('Maximum loss this round: $5.00 (including fee)')
    const tier = state.tiers[1]
    tier.outcomes[0].probability = 0
    tier.outcomes[1].probability = 10000
    tier.outcomes[2].probability = 0
    await wrapper!.unmount()
    wrapper = undefined
    await render()
    await wrapper!.findAll('button').find(button => button.text().startsWith('Standard'))!.trigger('click')
    await flushPromises()
    expect(wrapper!.text()).toContain('Maximum loss this round: $0.00 (including fee)')
    tier.outcomes[0].probability = 9200
    tier.outcomes[1].probability = 300
    tier.outcomes[2].probability = 500
    await wrapper!.unmount()
    wrapper = undefined
    await render()
    await wrapper!.findAll('button').find(button => button.text().startsWith('Standard'))!.trigger('click')
    await flushPromises()
    expect(wrapper!.text()).toContain('Maximum loss this round: $104.00 (including fee)')
  })
  it('keeps the first-play guarantee pool and sends the raw server pool probability', async () => {
    const tier = state.tiers[0]
    tier.outcomes[0].probability = 9700
    tier.outcomes[1].probability = 300
    tier.outcomes[2].probability = 0
    tier.base_bomb_rate = 0.03
    await render()
    expect(wrapper!.text()).toContain('This round: First-play guarantee · Bomb chance 0% · Extra deduction 0% · Multiplier ×1')
    expect(wrapper!.text()).toContain('First-play guarantee97%$0.50')
    expect(wrapper!.text()).toContain('Small prize3%$0.50')
    await button('Spin').trigger('click')
    await flushPromises()
    expect(api.spin.mock.calls[0][2]).toBe(0)
  })
  it('uses base_bomb_rate for the base rule line and omits it when unavailable', async () => {
    const tier = state.tiers[0]
    tier.remaining = 0
    tier.bomb_rate = 0.15
    tier.base_bomb_rate = 0.04
    tier.balance_rules = [{ id: 'high', threshold: 200, bomb_probability: 1000, bomb_rate: 0.15, reward_multiplier: 1 }]
    await render()
    expect(wrapper!.text()).toContain('Standard-round base: bomb chance 3%, extra deduction 4%, multiplier ×1.')
    expect(wrapper!.text()).not.toContain('extra deduction 15%')
    delete tier.base_bomb_rate
    await wrapper!.unmount()
    wrapper = undefined
    await render()
    expect(wrapper!.text()).not.toContain('Standard-round base:')
  })
  it('uses the base rule line in the collapsed details without inventing a legacy base rate', async () => {
    const tier = state.tiers[0]
    tier.base_bomb_rate = 0.03
    tier.balance_rules = [{ id: 'high', threshold: 200, bomb_probability: 1000, bomb_rate: 0.15, reward_multiplier: 1 }]
    await render()
    const details = wrapper!.find('details')
    expect(details.text()).toContain('Standard-round base: bomb chance 3%, extra deduction 3%, multiplier ×1.')
    await details.find('summary').trigger('click')
    expect(wrapper!.text()).toContain('Standard-round base:')
  })
  it('shows the base rule line in the game details even before any balance rule is enabled', async () => {
    const tier = state.tiers[0]
    tier.base_bomb_rate = 0.04
    tier.remaining = 0
    await render()
    expect(wrapper!.text()).toContain('Standard-round base: bomb chance 3%, extra deduction 4%, multiplier ×1.')
  })
  it('uses a fallback base rate only for legacy status without claiming a server base rate', async () => {
    const tier = state.tiers[0]
    tier.remaining = 0
    tier.bomb_rate = 0.04
    delete tier.base_bomb_rate
    await render()
    expect(wrapper!.text()).not.toContain('Standard-round base:')
    expect(wrapper!.text()).toContain('This round: Base · Bomb chance 3% · Extra deduction 4% · Multiplier ×1')
  })
  it('stops a batch when the post-spin status refresh fails', async () => {
    let statusCalls = 0
    api.status.mockImplementation(async () => {
      statusCalls++
      if (statusCalls === 2) throw new Error('refresh failed')
      return structuredClone({ ...state, server_time: new Date().toISOString() })
    })
    await render()
    await button('5 free spins').trigger('click')
    await flushPromises()
    expect(api.spin).toHaveBeenCalledTimes(1)
    expect(wrapper!.text()).toContain('refresh failed')
    state.pending = null
    state.records = []
    await button('Collect $0.50').trigger('click')
    await flushPromises()
    expect(api.settle).toHaveBeenCalledTimes(1)
    expect(api.spin).toHaveBeenCalledTimes(1)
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
    expect(api.spin.mock.calls[1]).toEqual(['free', key, 300, expect.any(String)])
    expect(sessionStorage.getItem('slots-round-42')).toBeNull()
  })
})
