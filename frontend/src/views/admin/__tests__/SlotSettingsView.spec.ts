import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import SlotSettingsView from '../SlotSettingsView.vue'
import zhSlots from '@/i18n/locales/zh/slots'
import type { SlotConfig, SlotStats, SlotStatsRange } from '@/api/slots'

const api = vi.hoisted(() => ({ config: vi.fn(), saveConfig: vi.fn(), stats: vi.fn() }))
vi.mock('@/api/slots', () => ({ slotsAPI: api }))
const app = vi.hoisted(() => ({ showSuccess: vi.fn() }))
vi.mock('@/stores/app', () => ({ useAppStore: () => app }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/components/common/Toggle.vue', () => ({
  default: { props: ['modelValue', 'disabled'], emits: ['update:modelValue'], template: '<input type="checkbox" :checked="modelValue" :disabled="disabled" @change="$emit(\'update:modelValue\', !modelValue)" />' }
}))

let wrapper: VueWrapper | undefined
const sampleConfig: SlotConfig = {
  enabled: true,
  low_balance_enabled: false,
  low_balance_threshold: 50,
  high_balance_enabled: false,
  high_balance_threshold: 200,
  super_balance_enabled: false,
  super_balance_threshold: 500,
  low_balance_reward_multiplier: 1.2,
  tiers: [
    { id: 'free', cost: 0, daily_limit: 20, bomb_rate: 0.06, first_reward: 1, streak_bonuses: [1, 2, 3], outcomes: [{ id: 'miss', kind: 'miss', probability: 10000, reward: 0 }] },
    { id: 'normal', cost: 5, daily_limit: 5, bomb_rate: 0.09, first_reward: 0, streak_bonuses: [5, 10, 15], outcomes: [
      { id: 'miss', kind: 'miss', probability: 4500, reward: 0 },
      { id: 'mini', kind: 'win', probability: 1000, reward: 5 },
      { id: 'small', kind: 'win', probability: 4000, reward: 8 },
      { id: 'bomb', kind: 'bomb', probability: 500, reward: 0 }
    ] },
    { id: 'premium', cost: 20, daily_limit: 20, bomb_rate: 0.15, first_reward: 0, streak_bonuses: [20, 40, 60], outcomes: [
      { id: 'miss', kind: 'miss', probability: 8000, reward: 0 },
      { id: 'mini', kind: 'win', probability: 2000, reward: 20 }
    ] }
  ]
}
function makeStats(range: SlotStatsRange): SlotStats {
  const isAll = range === 'all'
  return {
    today: '2026-12-17',
    range,
    start_date: isAll ? '2026-12-07' : '2026-12-17',
    end_date: '2026-12-17',
    rounds: isAll ? 1063 : 140,
    players: isAll ? 9 : 5,
    free_awarded: isAll ? 790 : 50,
    paid_cost: isAll ? 5085 : 500,
    principal_returned: isAll ? 2745 : 265,
    stake_kept: isAll ? 2340 : 235,
    paid_awarded: isAll ? 3707.5 : 401.5,
    bomb_deducted: isAll ? 1220.49 : 54.05,
    streak_awarded: isAll ? 200 : 10,
    pending_rewards: 0,
    platform_net: isAll ? -937.01 : -162.45,
    free_net: isAll ? -501.25 : -40,
    paid_net: isAll ? -435.76 : -122.45,
    double_wins: isAll ? 149 : 10,
    double_losses: isAll ? 154 : 12,
    double_platform_net: isAll ? 120 : 15,
    by_tier: [
      { tier: 'free', rounds: 730, players: 9, cost: 0, principal_returned: 0, stake_kept: 0, bomb_deducted: 288.75, awarded: 790, streak_awarded: 50, pending_rewards: 0, platform_net: -501.25 },
      { tier: 'normal', rounds: 105, players: 5, cost: 525, principal_returned: 285, stake_kept: 240, bomb_deducted: 152.12, awarded: 427.5, streak_awarded: 30, pending_rewards: 0, platform_net: -35.38 },
      { tier: 'premium', rounds: 228, players: 4, cost: 4560, principal_returned: 2460, stake_kept: 2100, bomb_deducted: 779.62, awarded: 3280, streak_awarded: 120, pending_rewards: 0, platform_net: -400.38 }
    ],
    daily: [
      { date: '2026-12-17', rounds: 140, players: 5, paid_cost: 500, principal_returned: 265, stake_kept: 235, bomb_deducted: 54.05, free_awarded: 50, paid_awarded: 401.5, pending_rewards: 0, platform_net: -162.45 }
    ],
    top_winners: [
      { user_id: 1, username: 'lucky', email: 'lucky@example.com', rounds: 80, paid_cost: 1000, stake_kept: 400, bomb_deducted: 20, awarded: 900, streak_awarded: 50, user_net: 480 }
    ],
    top_contributors: [
      { user_id: 2, username: 'bombed', email: 'bombed@example.com', rounds: 60, paid_cost: 1200, stake_kept: 600, bomb_deducted: 400, awarded: 100, streak_awarded: 0, user_net: -900 }
    ]
  }
}

const buttonByText = (text: string) => wrapper!.findAll('button').find(b => b.text() === text)!
async function render() {
  wrapper = mount(SlotSettingsView, { global: { plugins: [createI18n({ legacy: false, locale: 'zh', messages: { zh: { slots: zhSlots } } })] } })
  await flushPromises()
}

beforeEach(() => {
  vi.clearAllMocks()
  api.config.mockResolvedValue(structuredClone(sampleConfig))
  api.stats.mockImplementation(async (range: SlotStatsRange = 'today') => makeStats(range))
})
afterEach(() => { wrapper?.unmount(); wrapper = undefined })

describe('SlotSettingsView revenue dashboard', () => {
  it('saves an editable threshold and per-tier odds separately from the base odds and penalty', async () => {
    const payloads: SlotConfig[] = []
    api.saveConfig.mockImplementation(async (value: SlotConfig) => {
      structuredClone(value)
      payloads.push(value)
      return value
    })
    await render()
    expect(wrapper!.find('[name="high_balance_threshold"]').exists()).toBe(false)
    await wrapper!.get('[aria-label="启用高余额档规则"]').setValue(true)
    const threshold = wrapper!.get<HTMLInputElement>('[name="high_balance_threshold"]')
    expect(threshold.element.value).toBe('200')
    await threshold.setValue('250.25')
    const target = wrapper!.get('[name="high_bomb_normal"]')
    expect(target.attributes('placeholder')).toBe('继承 5%')
    expect(target.attributes('max')).toBe('50')
    for (const invalid of ['-0.01', '50.01']) {
      await target.setValue(invalid)
      await wrapper!.get('form').trigger('submit')
      expect(api.saveConfig).not.toHaveBeenCalled()
      expect(target.attributes('aria-invalid')).toBe('true')
    }
    await target.setValue('8.25')
    await wrapper!.get('form').trigger('submit')
    await flushPromises()
    const saved = api.saveConfig.mock.calls[0][0] as SlotConfig
    expect(saved.high_balance_enabled).toBe(true)
    expect(saved.high_balance_threshold).toBe(250.25)
    expect(saved.tiers[1]).toEqual({ ...sampleConfig.tiers[1], high_balance_bomb_probability: 825 })
    expect(payloads).toHaveLength(1)
    expect(() => structuredClone(payloads[0])).not.toThrow()
    expect(saved.tiers[0].high_balance_bomb_probability).toBeUndefined()
    await target.setValue('')
    await wrapper!.get('form').trigger('submit')
    await flushPromises()
    expect(api.saveConfig.mock.calls[1][0].tiers[1].high_balance_bomb_probability).toBeUndefined()
    await threshold.setValue('')
    await wrapper!.get('form').trigger('submit')
    expect(api.saveConfig).toHaveBeenCalledTimes(2)
    await wrapper!.get('[aria-label="启用高余额档规则"]').setValue(false)
    await wrapper!.get('form').trigger('submit')
    expect(api.saveConfig.mock.calls[2][0]).toMatchObject({ high_balance_enabled: false, high_balance_threshold: 200 })
  })

  it('saves low/super percentage values including zero and inherits blanks by tier', async () => {
    api.saveConfig.mockImplementation(async (value: SlotConfig) => value)
    await render()
    await wrapper!.get('[aria-label="启用低余额档规则"]').setValue(true)
    await wrapper!.get('[aria-label="启用超高余额档规则"]').setValue(true)
    const multiplier = wrapper!.get<HTMLInputElement>('[name="low_balance_reward_multiplier"]')
    expect(multiplier.element.value).toBe('1.2')
    await multiplier.setValue('1.35')
    const lowProbability = wrapper!.get<HTMLInputElement>('[name="low_bomb_normal"]')
    const lowRate = wrapper!.get<HTMLInputElement>('[name="low_bomb_rate_normal"]')
    expect(lowProbability.attributes('placeholder')).toBe('继承 5%')
    expect(lowRate.attributes('placeholder')).toBe('继承 9%')
    await lowProbability.setValue('0')
    await lowRate.setValue('0')
    await wrapper!.get('form').trigger('submit')
    await flushPromises()
    expect(api.saveConfig).toHaveBeenCalledTimes(1)
    let saved = api.saveConfig.mock.calls[0][0] as SlotConfig
    expect(saved).toMatchObject({ low_balance_enabled: true, super_balance_enabled: true, low_balance_reward_multiplier: 1.35 })
    expect(saved.tiers[1].low_balance_bomb_probability).toBe(0)
    expect(saved.tiers[1].low_balance_bomb_rate).toBe(0)
    expect(saved.tiers[1].super_balance_bomb_probability).toBeUndefined()
    expect(saved.tiers[1].super_balance_bomb_rate).toBeUndefined()
    await lowProbability.setValue('')
    await lowRate.setValue('')
    await wrapper!.get('form').trigger('submit')
    await flushPromises()
    saved = api.saveConfig.mock.calls[1][0] as SlotConfig
    expect(saved.tiers[1].low_balance_bomb_probability).toBeUndefined()
    expect(saved.tiers[1].low_balance_bomb_rate).toBeUndefined()
  })

  it('validates only enabled thresholds in low < high < super order', async () => {
    api.saveConfig.mockImplementation(async (value: SlotConfig) => value)
    await render()
    await wrapper!.get('[aria-label="启用低余额档规则"]').setValue(true)
    await wrapper!.get('[aria-label="启用超高余额档规则"]').setValue(true)
    const low = wrapper!.get<HTMLInputElement>('[name="low_balance_threshold"]')
    const superThreshold = wrapper!.get<HTMLInputElement>('[name="super_balance_threshold"]')
    expect(wrapper!.text()).toContain('适用于余额 < US$50.00')
    expect(wrapper!.text()).toContain('适用于余额 > US$500.00')
    await low.setValue('600')
    await wrapper!.get('form').trigger('submit')
    expect(api.saveConfig).not.toHaveBeenCalled()
    expect(wrapper!.text()).toContain(zhSlots.invalidThresholdOrder)
    await low.setValue('75.5')
    await superThreshold.setValue('0.01')
    await wrapper!.get('form').trigger('submit')
    expect(api.saveConfig).not.toHaveBeenCalled()
    await superThreshold.setValue('300.25')
    await wrapper!.get('form').trigger('submit')
    await flushPromises()
    expect(api.saveConfig.mock.calls[0][0]).toMatchObject({ low_balance_threshold: 75.5, super_balance_threshold: 300.25 })
  })

  it('uses a compact aligned matrix, shows inline errors, and saves again after a successful save', async () => {
    api.saveConfig.mockImplementation(async (value: SlotConfig) => value)
    await render()
    expect(wrapper!.text()).toContain('余额分档规则')
    expect(wrapper!.text()).not.toContain('高余额炸弹规则')
    await wrapper!.get('[aria-label="启用低余额档规则"]').setValue(true)
    await wrapper!.get('[aria-label="启用高余额档规则"]').setValue(true)
    await wrapper!.get('[aria-label="启用超高余额档规则"]').setValue(true)
    const highThreshold = wrapper!.get<HTMLInputElement>('[name="high_balance_threshold"]')
    await highThreshold.setValue('600')
    expect(highThreshold.attributes('aria-invalid')).toBe('true')
    expect(wrapper!.text()).toContain(zhSlots.invalidThresholdOrder)
    await highThreshold.setValue('250')
    const probability = wrapper!.get<HTMLInputElement>('[name="high_bomb_normal"]')
    await probability.setValue('60')
    expect(probability.attributes('aria-invalid')).toBe('true')
    expect(wrapper!.text()).toContain('0%–50%，只与空奖互换')
    await probability.setValue('8.25')
    await wrapper!.get('form').trigger('submit')
    await flushPromises()
    expect(api.saveConfig).toHaveBeenCalledTimes(1)
    expect(app.showSuccess).toHaveBeenCalledWith(zhSlots.saved)
    expect(wrapper!.text()).not.toContain(zhSlots.saveFailed)
    expect(wrapper!.get<HTMLInputElement>('[name="high_bomb_normal"]').element.disabled).toBe(false)
    const rate = wrapper!.get<HTMLInputElement>('[name="high_bomb_rate_normal"]')
    await rate.setValue('20')
    await wrapper!.get('form').trigger('submit')
    await flushPromises()
    expect(api.saveConfig).toHaveBeenCalledTimes(2)
    expect(api.saveConfig.mock.calls[1][0].tiers[1].high_balance_bomb_rate).toBe(0.2)
  })

  it('restores a legal low-tier multiplier when disabling an invalid draft', async () => {
    api.saveConfig.mockImplementation(async (value: SlotConfig) => value)
    await render()
    await wrapper!.get('[aria-label="启用低余额档规则"]').setValue(true)
    const multiplier = wrapper!.get<HTMLInputElement>('[name="low_balance_reward_multiplier"]')
    await multiplier.setValue('0')
    await wrapper!.get('[aria-label="启用低余额档规则"]').setValue(false)
    await wrapper!.get('form').trigger('submit')
    await flushPromises()
    expect(api.saveConfig).toHaveBeenCalledTimes(1)
    expect(api.saveConfig.mock.calls[0][0].low_balance_reward_multiplier).toBe(1.2)
  })
  it('restores a valid multiplier before loading a legacy disabled low-balance rule', async () => {
    const legacy = structuredClone(sampleConfig)
    legacy.low_balance_enabled = false
    legacy.low_balance_reward_multiplier = 0
    api.config.mockResolvedValue(legacy)
    api.saveConfig.mockImplementation(async (value: SlotConfig) => value)
    await render()
    await wrapper!.get('[aria-label="启用低余额档规则"]').setValue(true)
    expect(wrapper!.get<HTMLInputElement>('[name="low_balance_reward_multiplier"]').element.value).toBe('1.2')
    await wrapper!.get('form').trigger('submit')
    await flushPromises()
    expect(api.saveConfig).toHaveBeenCalledTimes(1)
    expect((api.saveConfig.mock.calls[0][0] as SlotConfig).low_balance_reward_multiplier).toBe(1.2)
  })
  it('keeps the compact matrix names, independent toggles, and tier order', async () => {
    await render()
    await wrapper!.get('[aria-label="启用低余额档规则"]').setValue(true)
    await wrapper!.get('[aria-label="启用超高余额档规则"]').setValue(true)
    expect(wrapper!.findAll('[aria-label="启用低余额档规则"]')).toHaveLength(1)
    expect(wrapper!.findAll('[aria-label="启用高余额档规则"]')).toHaveLength(1)
    expect(wrapper!.findAll('[aria-label="启用超高余额档规则"]')).toHaveLength(1)
    expect(wrapper!.get<HTMLInputElement>('[aria-label="启用低余额档规则"]').element.checked).toBe(true)
    expect(wrapper!.get<HTMLInputElement>('[aria-label="启用高余额档规则"]').element.checked).toBe(false)
    expect(wrapper!.get<HTMLInputElement>('[aria-label="启用超高余额档规则"]').element.checked).toBe(true)
    expect(wrapper!.findAll('input[name$="_balance_threshold"]').map(input => input.attributes('name'))).toEqual([
      'low_balance_threshold',
      'super_balance_threshold'
    ])
    expect(wrapper!.findAll('input[name$="_bomb_free"]').map(input => input.attributes('name'))).toEqual([
      'low_bomb_free',
      'super_bomb_free'
    ])
  })

  it('edits the paid-tier mini prize probability and gross reward like other win outcomes', async () => {
    api.saveConfig.mockImplementation(async (value: SlotConfig) => value)
    await render()
    expect(wrapper!.text()).not.toContain(zhSlots.refund)
    const miniRewards = wrapper!.findAll<HTMLInputElement>('[aria-label="幸运奖 奖金（美元）"]')
    const miniProbabilities = wrapper!.findAll<HTMLInputElement>('[aria-label="幸运奖 概率（%）"]')
    expect(miniRewards).toHaveLength(2)
    expect(miniProbabilities).toHaveLength(2)
    expect(miniRewards.map(input => input.element.value)).toEqual(['5', '20'])
    expect(miniProbabilities.map(input => input.element.value)).toEqual(['10', '20'])
    const normalMiss = wrapper!.findAll<HTMLInputElement>('[aria-label="空奖 概率（%）"]')[1]
    await miniRewards[0].setValue('6.5')
    await miniProbabilities[0].setValue('15')
    await wrapper!.get('form').trigger('submit')
    expect(api.saveConfig).not.toHaveBeenCalled()
    expect(wrapper!.text()).toContain(zhSlots.invalidConfig)
    await normalMiss.setValue('40')
    await miniRewards[1].setValue('25')
    await wrapper!.get('form').trigger('submit')
    await flushPromises()
    expect(api.saveConfig).toHaveBeenCalledTimes(1)
    const saved = api.saveConfig.mock.calls[0][0] as SlotConfig
    expect(saved.tiers[1].outcomes).toEqual([
      { id: 'miss', kind: 'miss', probability: 4000, reward: 0 },
      { id: 'mini', kind: 'win', probability: 1500, reward: 6.5 },
      { id: 'small', kind: 'win', probability: 4000, reward: 8 },
      { id: 'bomb', kind: 'bomb', probability: 500, reward: 0 }
    ])
    expect(saved.tiers[2].outcomes).toEqual([
      { id: 'miss', kind: 'miss', probability: 8000, reward: 0 },
      { id: 'mini', kind: 'win', probability: 2000, reward: 25 }
    ])
    expect(saved.tiers.flatMap(tier => tier.outcomes).some(outcome => (outcome.kind as string) === 'refund')).toBe(false)
  })

  it('switches date ranges and displays platform net, daily trend, and user leaderboard', async () => {
    await render()
    expect(api.stats).toHaveBeenCalledWith('today')
    expect(wrapper!.text()).toContain('-US$162.45')

    await buttonByText('累计全部').trigger('click')
    await flushPromises()
    expect(api.stats).toHaveBeenCalledWith('all')
    expect(wrapper!.text()).toContain('-US$937.01')
    expect(wrapper!.text()).toContain('2026-12-07 ~ 2026-12-17')

    await buttonByText('每日明细').trigger('click')
    expect(wrapper!.text()).toContain('2026-12-17')

    await buttonByText('玩家盈亏排行').trigger('click')
    expect(wrapper!.text()).toContain('lucky')
    expect(wrapper!.text()).toContain('+US$480.00')

    await buttonByText('玩家净亏榜（平台贡献）').trigger('click')
    expect(wrapper!.text()).toContain('bombed')
    expect(wrapper!.text()).toContain('-US$900.00')
  })
})
