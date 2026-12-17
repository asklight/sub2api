import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import SlotSettingsView from '../SlotSettingsView.vue'
import zhSlots from '@/i18n/locales/zh/slots'
import type { SlotConfig, SlotStats, SlotStatsRange } from '@/api/slots'

const api = vi.hoisted(() => ({ config: vi.fn(), saveConfig: vi.fn(), stats: vi.fn() }))
vi.mock('@/api/slots', () => ({ slotsAPI: api }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showSuccess: vi.fn() }) }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/components/common/Toggle.vue', () => ({
  default: { props: ['modelValue', 'disabled'], emits: ['update:modelValue'], template: '<input type="checkbox" :checked="modelValue" :disabled="disabled" @change="$emit(\'update:modelValue\', !modelValue)" />' }
}))

let wrapper: VueWrapper | undefined
const sampleConfig: SlotConfig = {
  enabled: true,
  high_balance_enabled: false,
  high_balance_threshold: 200,
  tiers: [
    { id: 'free', cost: 0, daily_limit: 20, bomb_rate: 0.06, first_reward: 1, streak_bonuses: [1, 2, 3], outcomes: [{ id: 'miss', kind: 'miss', probability: 10000, reward: 0 }] },
    { id: 'normal', cost: 5, daily_limit: 5, bomb_rate: 0.09, first_reward: 0, streak_bonuses: [5, 10, 15], outcomes: [
      { id: 'miss', kind: 'miss', probability: 4500, reward: 0 },
      { id: 'small', kind: 'win', probability: 5000, reward: 5 },
      { id: 'bomb', kind: 'bomb', probability: 500, reward: 0 }
    ] },
    { id: 'premium', cost: 20, daily_limit: 20, bomb_rate: 0.15, first_reward: 0, streak_bonuses: [20, 40, 60], outcomes: [{ id: 'miss', kind: 'miss', probability: 10000, reward: 0 }] }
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
    api.saveConfig.mockImplementation(async (value: SlotConfig) => value)
    await render()
    expect(wrapper!.find('[name="high_balance_threshold"]').exists()).toBe(false)
    await wrapper!.get('[aria-label="高余额炸弹概率"]').setValue(true)
    const threshold = wrapper!.get<HTMLInputElement>('[name="high_balance_threshold"]')
    expect(threshold.element.value).toBe('200')
    await threshold.setValue('250.25')
    const target = wrapper!.get('[name="high_bomb_normal"]')
    expect(target.attributes('placeholder')).toBe('沿用 5%')
    expect(target.attributes('max')).toBe('50')
    for (const invalid of ['4.99', '50.01']) {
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
    expect(saved.tiers[0].high_balance_bomb_probability).toBeUndefined()
    await target.setValue('')
    await wrapper!.get('form').trigger('submit')
    await flushPromises()
    expect(api.saveConfig.mock.calls[1][0].tiers[1].high_balance_bomb_probability).toBeUndefined()
    await threshold.setValue('')
    await wrapper!.get('form').trigger('submit')
    expect(api.saveConfig).toHaveBeenCalledTimes(2)
    await wrapper!.get('[aria-label="高余额炸弹概率"]').setValue(false)
    await wrapper!.get('form').trigger('submit')
    expect(api.saveConfig.mock.calls[2][0]).toMatchObject({ high_balance_enabled: false, high_balance_threshold: 200 })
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
