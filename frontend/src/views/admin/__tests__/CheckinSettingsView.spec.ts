import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import CheckinSettingsView from '../CheckinSettingsView.vue'
import zh from '@/i18n/locales/zh/checkin'
import type { CheckinHistory, CheckinOverview } from '@/api/checkin'

const api = vi.hoisted(() => ({ config: vi.fn(), saveConfig: vi.fn(), overview: vi.fn(), history: vi.fn() }))
vi.mock('@/api/checkin', () => ({ checkinAPI: api }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showSuccess: vi.fn() }) }))

const config = { enabled: true, luck_enabled: true, min_reward: 0.01, max_reward: 1, min_multiplier: 0.1, max_multiplier: 1.9 }
const record = { date: '2026-12-21', created_at: '2026-12-20T16:03:00Z', checkin_type: 'luck' as const, bet_amount: 1, multiplier: 0.75, reward_amount: -0.25, streak_days: 3, balance_after: 9.75123456 }
function overview(): CheckinOverview {
  return {
    date: record.date, today: record.date, total: 3,
    summary: { users: 3, normal: 1, luck: 1, normal_amount: 0.05, luck_amount: -0.25, net_amount: -0.2 },
    items: [
      { user_id: 5, username: 'Alex', email: 'a@example.invalid', role: 'user', last_date: record.date, total_amount: -0.1, total_days: 3, streak_days: 3, record },
      { user_id: 6, username: '', email: 'b@example.invalid', role: 'user', last_date: record.date, total_amount: 0.05, total_days: 1, streak_days: 1, record: { ...record, checkin_type: 'normal', reward_amount: 0.05 } },
      { user_id: 7, username: 'Owner', email: 'c@example.invalid', role: 'admin', last_date: '', total_amount: 0, total_days: 0, streak_days: 0, record: null }
    ]
  }
}
function render() {
  return mount(CheckinSettingsView, { global: {
    plugins: [createI18n({ legacy: false, locale: 'zh', messages: { zh: { checkin: zh } } })],
    stubs: {
      AppLayout: { template: '<main><slot /></main>' }, Toggle: true,
      BaseDialog: { props: ['show'], emits: ['close'], template: '<section v-if="show" role="dialog"><button @click="$emit(\'close\')">close</button><slot /></section>' },
      Pagination: { emits: ['update:page'], template: '<button class="next" @click="$emit(\'update:page\', 2)">next</button>' }
    }
  } })
}
let w: ReturnType<typeof render>
const click = (prefix: string) => w.findAll('button').find(b => b.text().startsWith(prefix))!.trigger('click')
beforeEach(() => {
  vi.resetAllMocks()
  api.config.mockResolvedValue({ ...config })
  api.overview.mockResolvedValue(overview())
  api.history.mockResolvedValue({ total: 1, records: [record] })
  api.saveConfig.mockImplementation(async v => v)
})
afterEach(() => { w.unmount(); vi.useRealTimers() })

describe('check-in management', () => {
  it('shows Shanghai times, both modes, net loss and users who never checked in', async () => {
    w = render()
    await flushPromises()
    expect(api.overview).toHaveBeenCalledWith({ page: 1, page_size: 20, date: undefined, filter: 'all', search: '' })
    expect(w.text()).toContain('66.7%')
    expect(w.text()).toContain('-$0.20')
    expect(w.text()).toContain('00:03')
    expect(w.text()).toContain('从未签到')
    const rows = w.findAll('tbody tr')
    expect(rows).toHaveLength(3)
    expect(rows[0].text()).toContain('$1.00 × 0.75')
    expect(rows[1].text()).toContain('+$0.05')
    expect(rows[2].text()).toContain('管理员')
    expect(rows[2].text()).not.toContain('$0.00')
    await click('明细')
    await flushPromises()
    expect(api.history).toHaveBeenCalledWith(5, { date: record.date, page: 1, page_size: 10 })
    expect(w.find('[role="dialog"]').text()).toContain('$9.75123456')
  })
  it('keeps server-wide totals while filtering, resets page, and ignores stale requests', async () => {
    api.overview.mockResolvedValueOnce({ ...overview(), total: 33 })
    w = render()
    await flushPromises()
    let delayed!: (v: CheckinOverview) => void
    api.overview.mockReturnValueOnce(new Promise(resolve => { delayed = resolve }))
    await w.get('.next').trigger('click')
    expect(api.overview).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 }))
    await click('昨天')
    await flushPromises()
    expect(api.overview).toHaveBeenLastCalledWith(expect.objectContaining({ page: 1, date: '2026-12-20' }))
    await click('未签到')
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    api.overview.mockResolvedValueOnce({ ...overview(), total: 0, items: [] })
    await w.get('input[placeholder]').setValue('  Nobody  ')
    await vi.advanceTimersByTimeAsync(300)
    expect(api.overview).toHaveBeenLastCalledWith(expect.objectContaining({ page: 1, search: 'Nobody', filter: 'unchecked', date: '2026-12-20' }))
    delayed(overview())
    await flushPromises()
    expect(w.text()).toContain('没有符合条件的账户')
    expect(w.text()).toContain('66.7%')
    expect(w.text()).not.toContain('Alex')
  })
  it('does not replace the active history with a late response from another account', async () => {
    let delayed!: (v: CheckinHistory) => void
    api.history.mockReturnValueOnce(new Promise(resolve => { delayed = resolve })).mockResolvedValueOnce({ total: 0, records: [] })
    w = render()
    await flushPromises()
    await click('明细')
    await click('close')
    await w.get('[aria-label="明细 #7"]').trigger('click')
    delayed({ total: 1, records: [record] })
    await flushPromises()
    expect(w.get('[role="dialog"]').text()).toContain('Owner')
    expect(w.get('[role="dialog"]').text()).toContain('还没有签到记录')
    expect(w.get('[role="dialog"]').text()).not.toContain('9.75123456')
  })
  it('isolates failed list loads and refreshes from unsaved settings', async () => {
    api.overview.mockRejectedValueOnce(new Error('offline'))
    w = render()
    await flushPromises()
    expect(w.find('[role="alert"]').exists()).toBe(true)
    await click('奖励设置')
    await w.findAll('input[type=number]')[0].setValue('0.15')
    await click('签到概览')
    await click('重新加载')
    await flushPromises()
    expect(w.find('[role="alert"]').exists()).toBe(false)
    await click('奖励设置')
    await w.get('form').trigger('submit')
    expect(api.config).toHaveBeenCalledTimes(1)
    expect(api.saveConfig).toHaveBeenCalledWith({ ...config, min_reward: 0.15 })
  })
})
