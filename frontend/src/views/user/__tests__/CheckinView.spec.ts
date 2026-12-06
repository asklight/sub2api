import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import CheckinView from '../CheckinView.vue'
import en from '@/i18n/locales/en/checkin'

const api = vi.hoisted(() => ({ status: vi.fn(), calendar: vi.fn(), claim: vi.fn() }))
vi.mock('@/api/checkin', () => ({ checkinAPI: api }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showSuccess: vi.fn(), showWarning: vi.fn() }) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ refreshUser: vi.fn().mockResolvedValue({}) }) }))
const status = () => ({ enabled: true, luck_enabled: true, min_reward: .01, max_reward: .5, min_multiplier: .1, max_multiplier: 1.7, today: '2026-12-07', timezone: 'Asia/Shanghai', can_checkin: true, streak_days: 0, balance: 10, concurrency: 2, today_record: null })
function render() {
  return mount(CheckinView, { global: {
    plugins: [createI18n({ legacy: false, locale: 'en', messages: { en: { checkin: en } } })],
    stubs: { AppLayout: { template: '<main><slot /></main>' }, BaseDialog: { props: ['show'], template: '<section v-if="show"><slot /><slot name="footer" /></section>' } }
  } })
}
describe('Check-in user flow', () => {
  beforeEach(() => { vi.clearAllMocks(); api.status.mockResolvedValue(status()); api.calendar.mockResolvedValue({ records: [] }) })
  it('uses the server day and removes both claim choices after a successful claim', async () => {
    const w = render(); await flushPromises()
    expect(w.find('[aria-current="date"]').attributes('title')).toBe('2026-12-07')
    await w.findAll('button').find(b => b.text() === 'Normal check-in')!.trigger('click')
    const record = { date: '2026-12-07', checkin_type: 'normal', reward_amount: .2, balance_after: 10.2, streak_days: 1 }
    api.claim.mockResolvedValue(record)
    api.status.mockResolvedValue({ ...status(), today_record: record, can_checkin: false })
    await w.findAll('button').find(b => b.text() === 'Confirm check-in')!.trigger('click'); await flushPromises()
    expect(api.claim).toHaveBeenCalledTimes(1)
    expect(w.text()).toContain('Checked in today')
    expect(w.findAll('button').some(b => ['Normal check-in', 'Luck check-in'].includes(b.text()))).toBe(false)
  })
  it('explains luck losses and blocks an unaffordable stake before calling the API', async () => {
    const w = render(); await flushPromises()
    await w.findAll('button').find(b => b.text() === 'Luck check-in')!.trigger('click')
    expect(w.text()).toContain('A multiplier below 1 reduces your balance')
    await w.find('input[type="number"]').setValue('11')
    const confirm = w.findAll('button').find(b => b.text() === 'Confirm check-in')!
    expect(confirm.attributes('disabled')).toBeDefined()
    expect(api.claim).not.toHaveBeenCalled()
  })
  it('recovers from an initial network failure with the retry control', async () => {
    api.status.mockRejectedValueOnce(new Error('offline'))
    const w = render(); await flushPromises(); expect(w.find('[role="alert"]').exists()).toBe(true)
    await w.find('button').trigger('click'); await flushPromises()
    expect(w.text()).toContain('Daily check-in')
    expect(w.find('[role="alert"]').exists()).toBe(false)
  })
})
