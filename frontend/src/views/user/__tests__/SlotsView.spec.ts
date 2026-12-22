import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import SlotsView from '../SlotsView.vue'
import slots from '@/i18n/locales/en/slots'
import type { SlotRound, SlotStatus } from '@/api/slots'

const api = vi.hoisted(() => ({ status: vi.fn(), spin: vi.fn(), settle: vi.fn() }))
const appStore = vi.hoisted(() => ({ showSuccess: vi.fn(), showWarning: vi.fn() }))
vi.mock('@/api/slots', () => ({ slotsAPI: api }))
vi.mock('@/stores/app', () => ({ useAppStore: () => appStore }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ user: { id: 42 }, refreshUser: vi.fn().mockResolvedValue({}) }) }))
vi.mock('vue-router', () => ({ onBeforeRouteLeave: vi.fn() }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/components/common/BaseDialog.vue', () => ({ default: { props: ['show', 'title'], emits: ['close'], template: '<div v-if="show" role="dialog"><h2>{{ title }}</h2><button aria-label="Close" @click="$emit(\'close\')">Close</button><slot /><slot name="footer" /></div>' } }))

let wrapper: VueWrapper | undefined
let state: SlotStatus
const pending = (id = 1, outcome = 'small'): SlotRound => ({ id, request_id: crypto.randomUUID(), date: '2026-12-07', tier: 'free', outcome, cost: 0, principal: 0, reward: .5, streak_bonus: 0, bomb: 0, streak: 1, status: 'pending', awarded: 0, balance_after: 100, created_at: new Date().toISOString(), expires_at: new Date(Date.now() + 60000).toISOString(), settled_at: null })
const button = (name: string) => wrapper!.findAll('button').find(b => b.text() === name)!
async function render() { wrapper = mount(SlotsView, { global: { plugins: [createI18n({ legacy: false, locale: 'en', messages: { en: { slots } } })] } }); await flushPromises() }
async function spinAndComplete(name = 'Spin', advanceMs = 4000) {
  await button(name).trigger('click')
  await flushPromises()
  await vi.advanceTimersByTimeAsync(advanceMs)
  await flushPromises()
}

beforeEach(() => {
  vi.clearAllMocks()
  vi.useFakeTimers()
  sessionStorage.clear()
  localStorage.clear()
  window.matchMedia = ((query: string) => ({
    matches: query.includes('prefers-reduced-motion') ? false : true,
    media: query,
    onchange: null,
    addListener: vi.fn(),
    removeListener: vi.fn(),
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
    dispatchEvent: vi.fn()
  })) as unknown as typeof window.matchMedia
  state = {
    enabled: true,
    today: '2026-12-07',
    timezone: 'Asia/Shanghai',
    server_time: new Date().toISOString(),
    balance: 100,
    today_net: 0,
    pending: null,
    records: [],
    tiers: [{
      id: 'free',
      cost: 0,
      daily_limit: 20,
      bomb_rate: .02,
      first_reward: .5,
      streak_bonuses: [1, 2.5, 10],
      outcomes: [
        { id: 'miss', kind: 'miss', reward: 0 },
        { id: 'small', kind: 'win', reward: .5 },
        { id: 'bomb', kind: 'bomb', reward: 0 }
      ],
      remaining: 20,
      streak: 0,
      bomb_used: 0,
      max_bomb: 2
    }]
  }
  api.status.mockImplementation(async () => structuredClone({ ...state, server_time: new Date().toISOString() }))
  api.spin.mockImplementation(async (_tier: string, key: string) => { const r = pending(api.spin.mock.calls.length); r.request_id = key; state.pending = r; state.records.unshift(r); return structuredClone(r) })
  api.settle.mockImplementation(async (id: number, action: string) => { const r = state.records.find(r => r.id === id)!; r.status = action === 'double' ? 'double_lost' : 'collected'; r.awarded = action === 'double' ? 0 : .5; state.pending = null; return structuredClone(r) })
})
afterEach(() => { wrapper?.unmount(); wrapper = undefined; vi.useRealTimers() })

describe('Lucky Slots reward flow', () => {
  it('hides all probabilities and balance-tier rules from the player page and reward dialog', async () => {
    await render()
    const text = wrapper!.text()
    expect(text).not.toContain('Bomb chance')
    expect(text).not.toContain('50%')
    expect(text).not.toContain('47%')
    expect(text).not.toContain('3%')
    expect(text).not.toContain('Show all enabled rules')
    expect(text).not.toContain('Standard-round rules')
    expect(text).not.toContain('Standard-round base')
    expect(text).not.toContain('Current applicable tier')
    expect(text).not.toContain('Low balance')
    expect(text).not.toContain('High balance')
    expect(text).not.toContain('Super balance')
    expect(text).not.toContain('Base')
    expect(wrapper!.find('details').exists()).toBe(false)

    await spinAndComplete('Spin')
    const dialog = wrapper!.find('[role="dialog"]')
    expect(dialog.exists()).toBe(true)
    expect(dialog.text()).not.toContain('50%')
    expect(dialog.text()).toContain(slots.doubleRisk)
  })

  it('delays reward dialog and balance/history updates until reel animation completes (anti-spoiler)', async () => {
    api.spin.mockImplementationOnce(async (_tier: string, key: string) => {
      const r = pending(1, 'jackpot')
      r.request_id = key
      r.reward = 25
      r.balance_after = 125
      state.pending = r
      state.balance = 125
      state.records.unshift(r)
      return structuredClone(r)
    })

    await render()
    await button('Spin').trigger('click')
    await flushPromises()

    // API resolved, but reels are still spinning/landing -> dialog & new balance must NOT appear yet.
    expect(api.spin).toHaveBeenCalledTimes(1)
    expect(api.status).toHaveBeenCalledTimes(1)
    expect(wrapper!.find('[role="dialog"]').exists()).toBe(false)
    expect(wrapper!.text()).not.toContain('$125.00')

    // Mid-tension (Reel 2 landed, Reel 3 still decelerating) -> still no spoiler dialog.
    await vi.advanceTimersByTimeAsync(2000)
    await flushPromises()
    expect(wrapper!.find('[role="dialog"]').exists()).toBe(false)

    // Complete Reel 3 landing (3250ms) + reveal beat (450ms) -> dialog & updated balance appear.
    await vi.advanceTimersByTimeAsync(1800)
    await flushPromises()
    expect(wrapper!.find('[role="dialog"]').exists()).toBe(true)
    expect(wrapper!.text()).toContain('$125.00')
    expect(api.status).toHaveBeenCalledTimes(2)
  })

  it('aborts cabinet spin cleanly when slotsAPI.spin rejects', async () => {
    api.spin.mockRejectedValueOnce(new Error('network timeout'))
    await render()
    await button('Spin').trigger('click')
    await flushPromises()

    expect(wrapper!.get('.slot-cabinet').attributes('data-phase')).toBe('idle')
    expect(wrapper!.text()).toContain('network timeout')
  })

  it('renders first-play guarantee plus win outcomes on first free play, and all outcomes on regular plays without probability labels', async () => {
    state.tiers.push({
      id: 'normal',
      cost: 5,
      daily_limit: 5,
      bomb_rate: 0.03,
      first_reward: 0,
      streak_bonuses: [5, 15, 50],
      outcomes: [
        { id: 'miss', kind: 'miss', reward: 0 },
        { id: 'mini', kind: 'win', reward: 5 },
        { id: 'small', kind: 'win', reward: 12.5 },
        { id: 'bomb', kind: 'bomb', reward: 0 }
      ],
      remaining: 5,
      streak: 0,
      bomb_used: 0,
      max_bomb: 99
    })
    await render()
    let text = wrapper!.text()
    expect(text).toContain('First-play guarantee$0.50')
    expect(text).toContain('Small prize$0.50')
    expect(text).not.toContain('No prize')
    expect(text).not.toContain('Balance percentage penalty')

    state.tiers[0].remaining = 19
    await wrapper!.unmount()
    wrapper = undefined
    await render()
    text = wrapper!.text()
    expect(text).not.toContain('First-play guarantee$0.50')
    expect(text).toContain('No prize$0.00')
    expect(text).toContain('Small prize$0.50')
    expect(text).toContain('BombBalance percentage penalty')

    await wrapper!.findAll('button').find(b => b.text().startsWith('Standard'))!.trigger('click')
    await flushPromises()
    text = wrapper!.text()
    expect(text).toContain('No prize$0.00')
    expect(text).toContain('Mini prize$5.00')
    expect(text).toContain('Small prize$12.50')
    expect(text).toContain('BombBalance percentage penalty')
  })

  it('renders the matching reel emblem on every prize-pool card without probability labels', async () => {
    state.tiers.push({
      id: 'normal',
      cost: 5,
      daily_limit: 5,
      bomb_rate: 0.03,
      first_reward: 0,
      streak_bonuses: [5, 15, 50],
      outcomes: [
        { id: 'miss', kind: 'miss', reward: 0 },
        { id: 'mini', kind: 'win', reward: 5 },
        { id: 'small', kind: 'win', reward: 12.5 },
        { id: 'jackpot', kind: 'win', reward: 50 },
        { id: 'bomb', kind: 'bomb', reward: 0 }
      ],
      remaining: 5,
      streak: 0,
      bomb_used: 0,
      max_bomb: 99
    })
    await render()
    const emblemsOf = () => wrapper!.findAll('[data-testid="slots-prize-card"]').map(card => [card.attributes('data-outcome-id'), card.get('[data-symbol]').attributes('data-symbol')])
    // First free play: guarantee card reuses the small-prize coin emblem.
    expect(emblemsOf()).toEqual([['guaranteed', 'small'], ['small', 'small']])

    await wrapper!.findAll('button').find(b => b.text().startsWith('Standard'))!.trigger('click')
    await flushPromises()
    const cards = wrapper!.findAll('[data-testid="slots-prize-card"]')
    expect(emblemsOf()).toEqual([['miss', 'miss'], ['mini', 'mini'], ['small', 'small'], ['jackpot', 'jackpot'], ['bomb', 'bomb']])
    for (const card of cards) {
      expect(card.find('svg').exists()).toBe(true)
      expect(card.text()).not.toMatch(/%/)
    }
  })

  it('displays exact bomb deduction in the cabinet status banner and merges legacy principal into credited column without a principal column', async () => {
    state.tiers.push({
      id: 'premium',
      cost: 20,
      daily_limit: 20,
      bomb_rate: 0.15,
      first_reward: 0,
      streak_bonuses: [30, 90, 300],
      outcomes: [
        { id: 'miss', kind: 'miss', reward: 0 },
        { id: 'mini', kind: 'win', reward: 20 },
        { id: 'bomb', kind: 'bomb', reward: 0 }
      ],
      remaining: 20,
      streak: 0,
      bomb_used: 0,
      max_bomb: 12
    })
    state.records = [{
      id: 99,
      request_id: 'legacy-1',
      date: '2026-12-07',
      tier: 'premium',
      outcome: 'refund',
      cost: 20,
      principal: 20,
      reward: 0,
      streak_bonus: 0,
      bomb: 0,
      streak: 1,
      status: 'settled',
      awarded: 0,
      balance_after: 100,
      created_at: new Date().toISOString(),
      expires_at: new Date().toISOString(),
      settled_at: new Date().toISOString()
    }]
    api.spin.mockImplementationOnce(async (_tier: string, key: string) => {
      const r: SlotRound = {
        id: 100,
        request_id: key,
        date: '2026-12-07',
        tier: 'premium',
        outcome: 'bomb',
        cost: 20,
        principal: 0,
        reward: 0,
        streak_bonus: 0,
        bomb: 12,
        streak: 0,
        status: 'settled',
        awarded: 0,
        balance_after: 68,
        created_at: new Date().toISOString(),
        expires_at: new Date().toISOString(),
        settled_at: new Date().toISOString()
      }
      state.records.unshift(r)
      state.balance = 68
      return structuredClone(r)
    })

    await render()
    const headers = wrapper!.findAll('table thead th').map(th => th.text())
    expect(headers).not.toContain(slots.principal)
    const legacyRow = wrapper!.find('table tbody tr')
    expect(legacyRow.text()).toContain('$20.00')
    expect(legacyRow.get('[data-symbol]').attributes('data-symbol')).toBe('mini')

    await wrapper!.findAll('button').find(b => b.text().startsWith('Premium'))!.trigger('click')
    await flushPromises()
    await spinAndComplete('Spin', 4000)
    expect(wrapper!.get('[data-testid="slots-status-banner"]').text()).toContain('Bomb penalty −$12.00 (total −$32.00)')
  })

  it('shows $0.00 maxLoss on first free play and cost + max_bomb on regular plays', async () => {
    state.tiers.push({
      id: 'normal',
      cost: 5,
      daily_limit: 5,
      bomb_rate: 0.03,
      first_reward: 0,
      streak_bonuses: [5, 15, 50],
      outcomes: [
        { id: 'miss', kind: 'miss', reward: 0 },
        { id: 'mini', kind: 'win', reward: 5 },
        { id: 'bomb', kind: 'bomb', reward: 0 }
      ],
      remaining: 5,
      streak: 0,
      bomb_used: 0,
      max_bomb: 99
    })
    await render()
    expect(wrapper!.text()).toContain('Maximum loss this round: $0.00 (including fee)')

    state.tiers[0].remaining = 19
    await wrapper!.unmount()
    wrapper = undefined
    await render()
    expect(wrapper!.text()).toContain('Maximum loss this round: $2.00 (including fee)')

    await wrapper!.findAll('button').find(b => b.text().startsWith('Standard'))!.trigger('click')
    await flushPromises()
    expect(wrapper!.text()).toContain('Maximum loss this round: $104.00 (including fee)')
  })

  it('invokes slotsAPI.spin with (tier, request_id) only', async () => {
    await render()
    await spinAndComplete('Spin')
    expect(api.spin).toHaveBeenCalledTimes(1)
    expect(api.spin.mock.calls[0]).toHaveLength(2)
    expect(api.spin.mock.calls[0][0]).toBe('free')
    expect(typeof api.spin.mock.calls[0][1]).toBe('string')
  })

  it('stops a batch when the post-spin status refresh fails', async () => {
    let statusCalls = 0
    api.status.mockImplementation(async () => {
      statusCalls++
      if (statusCalls === 2) throw new Error('refresh failed')
      return structuredClone({ ...state, server_time: new Date().toISOString() })
    })
    await render()
    await spinAndComplete('5 free spins')
    expect(api.spin).toHaveBeenCalledTimes(1)
    expect(wrapper!.text()).toContain('refresh failed')
    state.pending = null
    state.records = []
    await button('Collect $0.50').trigger('click')
    await flushPromises()
    expect(api.settle).toHaveBeenCalledTimes(1)
    expect(api.spin).toHaveBeenCalledTimes(1)
  })

  it('pauses a five-spin batch at each reward and resumes only after settlement', async () => {
    await render()
    await spinAndComplete('5 free spins')
    expect(api.spin).toHaveBeenCalledTimes(1)
    expect(wrapper!.find('[role="dialog"]').exists()).toBe(true)
    await button('Collect $0.50').trigger('click')
    await flushPromises()
    await vi.advanceTimersByTimeAsync(4000)
    await flushPromises()
    expect(api.settle).toHaveBeenCalledWith(1, 'collect')
    expect(api.spin).toHaveBeenCalledTimes(2)
    expect(wrapper!.find('[role="dialog"]').exists()).toBe(true)
  })

  it('flips in-dialog, shows a clear Double Lost result, and never redraws a settled failed double', async () => {
    await render()
    await spinAndComplete('Spin')
    const double = wrapper!.get('[data-testid="slots-reward-double"]')
    expect(double.text()).toContain('Double to $1.00')
    await double.trigger('click')
    await flushPromises()
    expect(api.settle).toHaveBeenCalledTimes(1)
    expect(api.settle).toHaveBeenCalledWith(1, 'double')
    // Flip suspense keeps the dialog open even though the server already answered.
    expect(wrapper!.find('[data-testid="slots-doubling"]').exists()).toBe(true)
    expect(wrapper!.text()).toContain(slots.doublingTitle)
    expect(wrapper!.find('[data-testid="slots-double-result"]').exists()).toBe(false)

    await vi.advanceTimersByTimeAsync(480)
    await flushPromises()
    const dialog = wrapper!.get('[role="dialog"]')
    expect(dialog.text()).toContain(slots.doubleLoseTitle)
    expect(dialog.get('[data-testid="slots-double-result"]').attributes('data-result')).toBe('double_lost')
    expect(dialog.get('[data-testid="slots-double-before"]').text()).toBe('$0.50')
    expect(dialog.get('[data-testid="slots-double-after"]').text()).toBe('$0.00')
    expect(dialog.text()).not.toMatch(/%/)
    expect(appStore.showWarning).toHaveBeenCalledWith(slots.doubleLost)
    expect(appStore.showSuccess).not.toHaveBeenCalled()
    // The main controls stay locked while the result is on screen.
    expect(button('Spin').attributes('disabled')).toBeDefined()

    await button('Done').trigger('click')
    await flushPromises()
    expect(wrapper!.find('[role="dialog"]').exists()).toBe(false)
    expect(api.settle).toHaveBeenCalledTimes(1)
    expect(api.spin).toHaveBeenCalledTimes(1)

    await spinAndComplete('Spin')
    await wrapper!.find('[aria-label="Close"]').trigger('click')
    await flushPromises()
    expect(api.settle).toHaveBeenLastCalledWith(2, 'collect')
    expect(api.settle).toHaveBeenCalledTimes(2)
  })

  it('shows a clear Double Succeeded! result with the doubled amount and updated balance', async () => {
    api.settle.mockImplementationOnce(async (id: number) => {
      const r = state.records.find(r => r.id === id)!
      r.status = 'doubled'; r.awarded = 1; r.balance_after = 101
      state.pending = null; state.balance = 101
      return structuredClone(r)
    })
    await render()
    await spinAndComplete('Spin')
    await wrapper!.get('[data-testid="slots-reward-double"]').trigger('click')
    await flushPromises()
    await vi.advanceTimersByTimeAsync(480)
    await flushPromises()

    const dialog = wrapper!.get('[role="dialog"]')
    expect(dialog.text()).toContain(slots.doubleWinTitle)
    expect(dialog.get('[data-testid="slots-double-before"]').text()).toBe('$0.50')
    expect(dialog.get('[data-testid="slots-double-after"]').text()).toBe('+$1.00')
    expect(dialog.get('[data-testid="slots-balance-after"]').text()).toBe('$101.00')
    expect(appStore.showSuccess).toHaveBeenCalledWith('Double succeeded: $1.00')
    expect(appStore.showWarning).not.toHaveBeenCalled()

    // Closing the result dialog only dismisses it; it never settles again.
    await wrapper!.find('[aria-label="Close"]').trigger('click')
    await flushPromises()
    expect(wrapper!.find('[role="dialog"]').exists()).toBe(false)
    expect(api.settle).toHaveBeenCalledTimes(1)
  })

  it('waits on a double result during a five-spin batch and continues only after Next spin', async () => {
    await render()
    await spinAndComplete('5 free spins')
    await wrapper!.get('[data-testid="slots-reward-double"]').trigger('click')
    await flushPromises()
    await vi.advanceTimersByTimeAsync(4000)
    await flushPromises()
    // Result stays visible; the batch does not auto-advance behind it.
    expect(wrapper!.text()).toContain(slots.doubleLoseTitle)
    expect(api.spin).toHaveBeenCalledTimes(1)

    await button('Next spin (4 left)').trigger('click')
    await flushPromises()
    await vi.advanceTimersByTimeAsync(4000)
    await flushPromises()
    expect(api.spin).toHaveBeenCalledTimes(2)
    expect(api.settle).toHaveBeenCalledTimes(1)
    expect(wrapper!.find('[data-testid="slots-reward-choice"]').exists()).toBe(true)
  })

  it('keeps the choice open with an error when doubling fails, and treats an expired race as auto-collected', async () => {
    api.settle.mockRejectedValueOnce(new Error('double failed upstream'))
    await render()
    await spinAndComplete('Spin')
    await wrapper!.get('[data-testid="slots-reward-double"]').trigger('click')
    await flushPromises()
    await vi.advanceTimersByTimeAsync(480)
    await flushPromises()
    expect(wrapper!.find('[data-testid="slots-reward-choice"]').exists()).toBe(true)
    expect(wrapper!.get('[role="alert"]').text()).toContain('double failed upstream')

    api.settle.mockImplementationOnce(async (id: number) => {
      const r = state.records.find(r => r.id === id)!
      r.status = 'expired'; r.awarded = .5; state.pending = null
      return structuredClone(r)
    })
    await wrapper!.get('[data-testid="slots-reward-double"]').trigger('click')
    await flushPromises()
    await vi.advanceTimersByTimeAsync(480)
    await flushPromises()
    expect(wrapper!.find('[data-testid="slots-double-result"]').exists()).toBe(false)
    expect(wrapper!.find('[role="dialog"]').exists()).toBe(false)
    expect(appStore.showSuccess).toHaveBeenCalledWith('Collected $0.50')
  })

  it('restores a pending reward after reload and automatically collects it on timeout', async () => {
    state.pending = pending()
    state.records = [state.pending]
    await render()
    expect(wrapper!.find('[role="dialog"]').exists()).toBe(true)
    await vi.advanceTimersByTimeAsync(61000)
    await flushPromises()
    expect(api.settle).toHaveBeenCalledTimes(1)
    expect(api.settle).toHaveBeenCalledWith(1, 'collect')
  })

  it('retries an uncertain request with the same ID, including after remount and legacy storage entries', async () => {
    api.spin.mockRejectedValueOnce(new Error('connection lost'))
    await render()
    await button('Spin').trigger('click')
    await flushPromises()
    const key = api.spin.mock.calls[0][1]
    wrapper!.unmount()
    wrapper = undefined
    // Simulate legacy sessionStorage entry with extra old fields.
    sessionStorage.setItem('slots-round-42', JSON.stringify({ tier: 'free', key, bomb: 300, rulesKey: 'old-key' }))
    await render()
    await spinAndComplete('Retry this round')
    expect(api.spin.mock.calls[1]).toEqual(['free', key])
    expect(sessionStorage.getItem('slots-round-42')).toBeNull()
  })
})
