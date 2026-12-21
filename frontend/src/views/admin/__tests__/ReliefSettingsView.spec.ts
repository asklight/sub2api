import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import ReliefSettingsView from '../ReliefSettingsView.vue'
import enRelief from '@/i18n/locales/en/relief'
import type { ReliefAdminResponse, ReliefConfig } from '@/api/relief'

const api = vi.hoisted(() => ({
  adminList: vi.fn(),
  adminSaveConfig: vi.fn()
}))
vi.mock('@/api/relief', () => ({ reliefAPI: api }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/components/common/Toggle.vue', () => ({
  default: {
    props: ['modelValue'],
    emits: ['update:modelValue'],
    template: '<input type="checkbox" :checked="modelValue" @change="$emit(\'update:modelValue\', !modelValue)" />'
  }
}))

let wrapper: VueWrapper | undefined
let config: ReliefConfig
let response: ReliefAdminResponse

const button = (name: string) => wrapper!.findAll('button').find((item) => item.text() === name)
const input = (name: string) => {
  const byName = wrapper!.find(`[name="${name}"]`)
  return byName.exists() ? byName : wrapper!.find(`#relief-${name}`)
}

async function render() {
  wrapper = mount(ReliefSettingsView, {
    global: {
      plugins: [
        createI18n({
          legacy: false,
          locale: 'en',
          messages: { en: { relief: enRelief } }
        })
      ]
    }
  })
  await flushPromises()
}

beforeEach(() => {
  vi.clearAllMocks()
  config = {
    enabled: true,
    threshold_cents: 500,
    principal_cents: 1000,
    interest_bps: 500,
    term_days: 7,
    cooldown_days: 7,
    min_account_days: 7,
    daily_cap_cents: 10000,
    reserve_cents: 100
  }
  response = {
    config,
    stats: {
      active_count: 3,
      overdue_count: 1,
      issued_cents: 45000,
      today_issued_cents: 2000,
      repaid_cents: 13200,
      interest_received_cents: 600,
      outstanding_cents: 3000
    },
    items: [
      {
        id: 5,
        user_id: 7,
        username: 'alice',
        email: 'alice@example.com',
        principal_cents: 1000,
        interest_bps: 500,
        interest_cents: 50,
        paid_cents: 250,
        remaining_cents: 800,
        reserve_cents: 100,
        created_at: '2026-12-10T00:00:00Z',
        due_at: '2026-12-17T00:00:00Z',
        closed_at: null,
        overdue: false
      }
    ],
    total: 41
  }
  api.adminList.mockImplementation(async () => structuredClone(response))
  api.adminSaveConfig.mockImplementation(async (next: ReliefConfig) => {
    config = structuredClone(next)
    response.config = config
    return structuredClone(config)
  })
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = undefined
})

describe('ReliefSettingsView', () => {
  it('renders live interest and total previews from USD and percentage inputs', async () => {
    await render()
    expect(input('principal_cents').attributes('value')).toBe('10.00')
    expect(input('interest_bps').attributes('value')).toBe('5')
    expect(wrapper!.text()).toContain('$10.00')
    expect(wrapper!.text()).toContain('$0.50')
    expect(wrapper!.text()).toContain('$10.50')
    expect(wrapper!.text()).toContain('One-time rate')
    expect(wrapper!.text()).toContain('Outstanding principal and interest')
    expect(wrapper!.text()).not.toContain('Annualized')

    await input('principal_cents').setValue('12.34')
    await input('interest_bps').setValue('1.25')
    expect(wrapper!.text()).toContain('$12.34')
    expect(wrapper!.text()).toContain('$0.15')
    expect(wrapper!.text()).toContain('$12.49')
  })

  it('validates ranges and converts decimal inputs to integer cents and basis points before saving', async () => {
    await render()
    await input('threshold_cents').setValue('0')
    await button('Save settings')!.trigger('click')
    expect(api.adminSaveConfig).not.toHaveBeenCalled()
    expect(wrapper!.text()).toContain('Threshold must be 0.01–1,000.00 USD')

    await input('threshold_cents').setValue('5.01')
    await input('principal_cents').setValue('11.11')
    await input('interest_bps').setValue('1.25')
    await input('daily_cap_cents').setValue('11.11')
    await button('Save settings')!.trigger('click')
    await flushPromises()

    expect(api.adminSaveConfig).toHaveBeenCalledWith({
      enabled: true,
      threshold_cents: 501,
      principal_cents: 1111,
      interest_bps: 125,
      term_days: 7,
      cooldown_days: 7,
      min_account_days: 7,
      daily_cap_cents: 1111,
      reserve_cents: 100
    })
  })

  it('keeps unsaved edits when filtering or changing pages', async () => {
    response.total = 41
    await render()
    await input('principal_cents').setValue('20.00')
    expect((input('principal_cents').element as HTMLInputElement).value).toBe('20.00')

    const select = wrapper!.find('select')
    await select.setValue('overdue')
    await flushPromises()
    expect(api.adminList).toHaveBeenLastCalledWith({ page: 1, page_size: 20, status: 'overdue' })
    expect((input('principal_cents').element as HTMLInputElement).value).toBe('20.00')

    await button('Next')!.trigger('click')
    await flushPromises()
    expect(api.adminList).toHaveBeenLastCalledWith({ page: 2, page_size: 20, status: 'overdue' })
    expect((input('principal_cents').element as HTMLInputElement).value).toBe('20.00')
  })

  it('handles null or empty arrays from the admin list without throwing', async () => {
    response.items = null as unknown as ReliefAdminResponse['items']
    await render()
    expect(wrapper!.text()).toContain('No loans match the current filter')
  })
})
