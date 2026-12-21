import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import ReliefView from '../ReliefView.vue'
import enRelief from '@/i18n/locales/en/relief'
import type { ReliefStatus } from '@/api/relief'

const api = vi.hoisted(() => ({
  status: vi.fn(),
  borrow: vi.fn(),
  repay: vi.fn()
}))
const app = vi.hoisted(() => ({
  showSuccess: vi.fn(),
  showError: vi.fn(),
  showWarning: vi.fn()
}))
const auth = vi.hoisted(() => ({
  user: { id: 7 },
  refreshUser: vi.fn()
}))

vi.mock('@/api/relief', () => ({ reliefAPI: api }))
vi.mock('@/stores/app', () => ({ useAppStore: () => app }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/components/common/BaseDialog.vue', () => ({
  default: {
    props: ['show', 'title'],
    emits: ['close'],
    template:
      '<div v-if="show" role="dialog"><h2>{{ title }}</h2><button type="button" aria-label="Close" @click="$emit(\'close\')">Close</button><slot /><slot name="footer" /></div>'
  }
}))

let wrapper: VueWrapper | undefined
let state: ReliefStatus

function baseStatus(overrides: Partial<ReliefStatus> = {}): ReliefStatus {
  return {
    balance: 2.5,
    config: {
      enabled: true,
      threshold_cents: 500,
      principal_cents: 1000,
      interest_bps: 500,
      term_days: 7,
      cooldown_days: 7,
      min_account_days: 7,
      daily_cap_cents: 10000,
      reserve_cents: 100
    },
    eligible: true,
    reason: '',
    next_eligible_at: null,
    interest_cents: 50,
    total_cents: 1050,
    terms_key: 'terms-v1',
    active: null,
    loans: [],
    transactions: [],
    ...overrides
  }
}

const button = (name: string) => wrapper!.findAll('button').find((item) => item.text() === name)
const dialog = () => wrapper!.find('[role="dialog"]')

async function render() {
  wrapper = mount(ReliefView, {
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
  sessionStorage.clear()
  state = baseStatus()
  api.status.mockImplementation(async () => structuredClone(state))
  api.borrow.mockImplementation(async (request) => {
    state.eligible = false
    state.reason = 'active'
    state.active = {
      id: 9,
      user_id: 7,
      principal_cents: 1000,
      interest_bps: 500,
      interest_cents: 50,
      paid_cents: 0,
      remaining_cents: 1050,
      reserve_cents: 100,
      created_at: new Date().toISOString(),
      due_at: new Date(Date.now() + 7 * 86400000).toISOString(),
      closed_at: null,
      overdue: false
    }
    return { id: 1, loan_id: 9, kind: 'borrow', amount_cents: 1000, balance_after: 12.5, created_at: new Date().toISOString(), ...request }
  })
  api.repay.mockResolvedValue({ id: 2, loan_id: 9, kind: 'repay', amount_cents: 250, balance_after: 3, created_at: new Date().toISOString() })
  auth.refreshUser.mockResolvedValue({})
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = undefined
})

describe('ReliefView', () => {
  it('shows the exact quote and requires the unchecked consent box before borrowing', async () => {
    await render()
    expect(wrapper!.text()).toContain('$2.50')
    expect(wrapper!.text()).toContain('$10.00')
    expect(wrapper!.text()).toContain('$0.50')
    expect(wrapper!.text()).toContain('$10.50')
    expect(wrapper!.text()).toContain('every 5 minutes')

    await button('Review terms and apply')!.trigger('click')
    expect(dialog().exists()).toBe(true)
    const checkbox = dialog().find('input[type="checkbox"]')
    expect((checkbox.element as HTMLInputElement).checked).toBe(false)
    expect((dialog().findAll('button').find((item) => item.text() === 'Confirm request')!.element as HTMLButtonElement).disabled).toBe(true)

    await checkbox.setValue(true)
    expect((button('Confirm request')!.element as HTMLButtonElement).disabled).toBe(false)
    await button('Confirm request')!.trigger('click')
    await flushPromises()

    expect(api.borrow).toHaveBeenCalledTimes(1)
    expect(api.borrow.mock.calls[0][0]).toMatchObject({
      terms_key: 'terms-v1',
      accepted: true
    })
    expect(api.borrow.mock.calls[0][0].request_id).toMatch(/^[0-9a-f-]{36}$/)
    expect(auth.refreshUser).toHaveBeenCalledTimes(1)
  })

  it.each([-0.01, 5])('explains the allowed range for an ineligible balance of %s', async (balance) => {
    state = baseStatus({ balance, eligible: false, reason: 'balance' })
    await render()
    expect(wrapper!.text()).toContain('balance must be at least zero and below $5.00')
    expect(button('Review terms and apply')).toBeUndefined()
    expect(wrapper!.find('[role="dialog"]').exists()).toBe(false)
  })

  it('does not create or persist a retryable request when the dialog is merely opened or cancelled', async () => {
    await render()
    await button('Review terms and apply')!.trigger('click')
    expect(sessionStorage.length).toBe(0)
    await dialog().find('input[type="checkbox"]').setValue(true)
    await button('Cancel')!.trigger('click')
    await flushPromises()

    expect(api.borrow).not.toHaveBeenCalled()
    expect(sessionStorage.length).toBe(0)
    expect(wrapper!.text()).not.toContain('uncertain')
    expect(button('Review and retry last request')).toBeUndefined()
  })

  it('replays the same UUID only after refreshing and explicitly accepting the terms again', async () => {
    api.borrow.mockRejectedValueOnce({ status: 0, code: 'ERR_NETWORK' })
    await render()
    await button('Review terms and apply')!.trigger('click')
    await dialog().find('input[type="checkbox"]').setValue(true)
    await button('Confirm request')!.trigger('click')
    await flushPromises()

    expect(wrapper!.text()).toContain('previous request is still uncertain')
    const firstRequestId = api.borrow.mock.calls[0][0].request_id
    const firstTermsKey = api.borrow.mock.calls[0][0].terms_key
    expect((button('Confirm request')!.element as HTMLButtonElement).disabled).toBe(true)

    await dialog().findAll('button').find((item) => item.text() === 'Refresh and verify')!.trigger('click')
    await flushPromises()
    const checkbox = dialog().find('input[type="checkbox"]')
    expect((checkbox.element as HTMLInputElement).checked).toBe(false)
    expect((button('Confirm request')!.element as HTMLButtonElement).disabled).toBe(true)
    await checkbox.setValue(true)
    await button('Confirm request')!.trigger('click')
    await flushPromises()
    expect(api.borrow).toHaveBeenCalledTimes(2)
    expect(api.borrow.mock.calls[1][0]).toMatchObject({
      request_id: firstRequestId,
      terms_key: firstTermsKey
    })
  })

  it('requires a new quote and consent when an uncertain request has changed terms', async () => {
    api.borrow.mockRejectedValueOnce({ status: 0, code: 'ERR_NETWORK' })
    await render()
    await button('Review terms and apply')!.trigger('click')
    await dialog().find('input[type="checkbox"]').setValue(true)
    await button('Confirm request')!.trigger('click')
    await flushPromises()
    const oldRequest = api.borrow.mock.calls[0][0]

    state = baseStatus({
      terms_key: 'terms-v2',
      config: { ...state.config, principal_cents: 2000, reserve_cents: 300 },
      interest_cents: 100,
      total_cents: 2100
    })
    await dialog().findAll('button').find((item) => item.text() === 'Refresh and verify')!.trigger('click')
    await flushPromises()

    expect(dialog().text()).toContain('$20.00')
    expect(dialog().text()).toContain('$3.00')
    expect((dialog().find('input[type="checkbox"]').element as HTMLInputElement).checked).toBe(false)
    expect(button('Confirm request')!.attributes('disabled')).toBeDefined()
    await dialog().find('input[type="checkbox"]').setValue(true)
    await button('Confirm request')!.trigger('click')
    await flushPromises()

    expect(api.borrow).toHaveBeenCalledTimes(2)
    expect(api.borrow.mock.calls[1][0].request_id).not.toBe(oldRequest.request_id)
    expect(api.borrow.mock.calls[1][0].terms_key).toBe('terms-v2')
    expect(api.borrow.mock.calls[1][0].accepted).toBe(true)
  })

  it('revokes consent without creating a pending request when the open dialog quote changes', async () => {
    await render()
    await button('Review terms and apply')!.trigger('click')
    await dialog().find('input[type="checkbox"]').setValue(true)
    expect((dialog().find('input[type="checkbox"]').element as HTMLInputElement).checked).toBe(true)

    state = baseStatus({ terms_key: 'terms-v2', config: { ...state.config, reserve_cents: 300 } })
    await button('Refresh')!.trigger('click')
    await flushPromises()

    expect(wrapper!.text()).toContain('quote or terms changed')
    expect((dialog().find('input[type="checkbox"]').element as HTMLInputElement).checked).toBe(false)
    expect(button('Confirm request')!.attributes('disabled')).toBeDefined()
    expect(sessionStorage.length).toBe(0)
    await dialog().find('input[type="checkbox"]').setValue(true)
    await button('Confirm request')!.trigger('click')
    await flushPromises()
    expect(api.borrow).toHaveBeenCalledTimes(1)
    expect(api.borrow.mock.calls[0][0].terms_key).toBe('terms-v2')
  })

  it('rejects malformed or stale pending session data instead of enabling retry', async () => {
    sessionStorage.setItem(
      'relief-pending-7',
      JSON.stringify({
        borrow: { requestId: 'not-a-uuid', termsKey: 'terms-v1' },
        repay: { requestId: 'x', loanId: -1, amountCents: 0, remainingBefore: -1 }
      })
    )
    await render()
    expect(sessionStorage.length).toBe(0)
    expect(button('Review and retry last request')).toBeUndefined()
    expect(wrapper!.text()).not.toContain('submission uncertain')
  })

  it('clears an uncertain borrow request when verification finds it already succeeded', async () => {
    api.borrow.mockRejectedValueOnce({ status: 0, code: 'ERR_NETWORK' })
    await render()
    await button('Review terms and apply')!.trigger('click')
    await dialog().find('input[type="checkbox"]').setValue(true)
    await button('Confirm request')!.trigger('click')
    await flushPromises()

    state = baseStatus({ eligible: false, reason: 'disabled' })
    await button('Refresh and verify')!.trigger('click')
    await flushPromises()
    expect(wrapper!.text()).not.toContain('submission uncertain')
  })

  it('supports a partial repayment, keeps the current snapshot, and refreshes auth afterward', async () => {
    state = baseStatus({
      eligible: false,
      reason: 'active',
      active: {
        id: 9,
        user_id: 7,
        principal_cents: 1000,
        interest_bps: 500,
        interest_cents: 50,
        paid_cents: 300,
        remaining_cents: 750,
        reserve_cents: 100,
        created_at: '2026-12-01T00:00:00Z',
        due_at: '2026-12-08T00:00:00Z',
        closed_at: null,
        overdue: true
      }
    })
    await render()
    expect(wrapper!.text()).toContain('Overdue')
    expect(wrapper!.text()).toContain('stay the same if the rules change')
    expect(wrapper!.text()).toContain('Payments cover principal first, then interest')
    await wrapper!.find('#relief-repay-amount').setValue('2.50')
    await wrapper!.find('form').trigger('submit')
    expect(dialog().exists()).toBe(true)
    expect(dialog().text()).toContain('$2.50')
    expect(dialog().text()).toContain('$5.00')
    const confirmButton = dialog().findAll('button').find((item) => item.text() === 'Confirm repayment')
    await confirmButton!.trigger('click')
    await flushPromises()

    expect(api.repay).toHaveBeenCalledTimes(1)
    expect(api.repay.mock.calls[0][0]).toMatchObject({ loan_id: 9, amount_cents: 250 })
    expect(auth.refreshUser).toHaveBeenCalledTimes(1)
  })

  it('keeps repayment available for an open loan after the feature is disabled', async () => {
    state = baseStatus({
      eligible: false,
      reason: 'disabled',
      config: {
        enabled: false,
        threshold_cents: 500,
        principal_cents: 1000,
        interest_bps: 500,
        term_days: 7,
        cooldown_days: 7,
        min_account_days: 7,
        daily_cap_cents: 10000,
        reserve_cents: 100
      },
      active: {
        id: 9,
        user_id: 7,
        principal_cents: 1000,
        interest_bps: 500,
        interest_cents: 50,
        paid_cents: 0,
        remaining_cents: 1050,
        reserve_cents: 100,
        created_at: '2026-12-01T00:00:00Z',
        due_at: '2026-12-08T00:00:00Z',
        closed_at: null,
        overdue: false
      }
    })
    await render()
    expect(wrapper!.find('[data-testid="active-loan"]').exists()).toBe(true)
    expect(button('Review terms and apply')).toBeUndefined()
    await wrapper!.find('#relief-repay-amount').setValue('1.00')
    await wrapper!.find('form').trigger('submit')
    await dialog().findAll('button').find((item) => item.text() === 'Confirm repayment')!.trigger('click')
    await flushPromises()
    expect(api.repay).toHaveBeenCalledTimes(1)
    expect(api.repay.mock.calls[0][0]).toMatchObject({ loan_id: 9, amount_cents: 100 })
  })

  it('requires a fresh confirmation when the terms key changes', async () => {
    api.borrow.mockRejectedValueOnce({ reason: 'RELIEF_TERMS_CHANGED' })
    await render()
    await button('Review terms and apply')!.trigger('click')
    await dialog().find('input[type="checkbox"]').setValue(true)
    expect((dialog().find('input[type="checkbox"]').element as HTMLInputElement).checked).toBe(true)

    state = baseStatus({ terms_key: 'terms-v2' })
    await dialog().findAll('button').find((item) => item.text() === 'Confirm request')!.trigger('click')
    await flushPromises()

    expect(wrapper!.text()).toContain('quote or terms changed')
    expect((dialog().find('input[type="checkbox"]').element as HTMLInputElement).checked).toBe(false)
    expect((dialog().findAll('button').find((item) => item.text() === 'Confirm request')!.element as HTMLButtonElement).disabled).toBe(true)
    expect(api.borrow).toHaveBeenCalledTimes(1)
  })

  it('rejects an invalid repayment amount before opening the dialog', async () => {
    state = baseStatus({
      eligible: false,
      reason: 'active',
      active: {
        id: 9,
        user_id: 7,
        principal_cents: 1000,
        interest_bps: 500,
        interest_cents: 50,
        paid_cents: 0,
        remaining_cents: 1050,
        reserve_cents: 100,
        created_at: '2026-12-01T00:00:00Z',
        due_at: '2026-12-08T00:00:00Z',
        closed_at: null,
        overdue: false
      }
    })
    await render()
    await wrapper!.find('#relief-repay-amount').setValue('100.00')
    await wrapper!.find('form').trigger('submit')
    expect(wrapper!.text()).toContain('no more than the remaining balance')
    expect(dialog().exists()).toBe(false)
  })

  it('limits repayment to whole cents in general balance and supports manual partial repayment', async () => {
    state = baseStatus({
      balance: 1.239,
      eligible: false,
      reason: 'active',
      active: {
        id: 9,
        user_id: 7,
        principal_cents: 1000,
        interest_bps: 500,
        interest_cents: 50,
        paid_cents: 0,
        remaining_cents: 1050,
        reserve_cents: 100,
        created_at: '2026-12-01T00:00:00Z',
        due_at: '2026-12-08T00:00:00Z',
        closed_at: null,
        overdue: false
      }
    })
    await render()
    expect(wrapper!.text()).toContain('at most $1.23')

    await button('Repay in full')!.trigger('click')
    expect((wrapper!.find('#relief-repay-amount').element as HTMLInputElement).value).toBe('10.50')
    expect(wrapper!.text()).toContain('You can repay up to $1.23')

    await wrapper!.find('#relief-repay-amount').setValue('1.24')
    await wrapper!.find('form').trigger('submit')
    expect(dialog().exists()).toBe(false)
    expect(wrapper!.text()).toContain('You can repay up to $1.23')

    await wrapper!.find('#relief-repay-amount').setValue('1.23')
    await wrapper!.find('form').trigger('submit')
    await dialog().findAll('button').find((item) => item.text() === 'Confirm repayment')!.trigger('click')
    await flushPromises()
    expect(api.repay).toHaveBeenCalledWith(expect.objectContaining({ loan_id: 9, amount_cents: 123 }))
  })

  it('blocks repayment retry when the first post-error refresh fails and keeps the original summary', async () => {
    state = baseStatus({
      eligible: false,
      reason: 'active',
      active: {
        id: 9,
        user_id: 7,
        principal_cents: 1000,
        interest_bps: 500,
        interest_cents: 50,
        paid_cents: 0,
        remaining_cents: 1050,
        reserve_cents: 100,
        created_at: '2026-12-01T00:00:00Z',
        due_at: '2026-12-08T00:00:00Z',
        closed_at: null,
        overdue: false
      }
    })
    api.repay.mockRejectedValueOnce({ status: 0, code: 'ERR_NETWORK' })
    await render()
    await wrapper!.find('#relief-repay-amount').setValue('2.50')
    await wrapper!.find('form').trigger('submit')
    await dialog().findAll('button').find((item) => item.text() === 'Confirm repayment')!.trigger('click')
    await flushPromises()
    const firstRequest = api.repay.mock.calls[0][0]
    expect(wrapper!.text()).toContain('$2.50 repayment for loan #9')

    api.status.mockRejectedValueOnce({ status: 0, code: 'ERR_NETWORK' })
    await button('Retry same request')!.trigger('click')
    await flushPromises()
    expect(api.repay).toHaveBeenCalledTimes(1)

    await button('Retry same request')!.trigger('click')
    await flushPromises()
    expect(api.repay).toHaveBeenCalledTimes(2)
    expect(api.repay.mock.calls[1][0]).toEqual(firstRequest)
  })

  it('clears uncertain repayment state and shows a 4xx error outside the dialog', async () => {
    state = baseStatus({
      eligible: false,
      reason: 'active',
      active: {
        id: 9,
        user_id: 7,
        principal_cents: 1000,
        interest_bps: 500,
        interest_cents: 50,
        paid_cents: 0,
        remaining_cents: 1050,
        reserve_cents: 100,
        created_at: '2026-12-01T00:00:00Z',
        due_at: '2026-12-08T00:00:00Z',
        closed_at: null,
        overdue: false
      }
    })
    api.repay.mockRejectedValueOnce({ status: 400, reason: 'RELIEF_AMOUNT' })
    await render()
    await wrapper!.find('#relief-repay-amount').setValue('2.50')
    await wrapper!.find('form').trigger('submit')
    await dialog().findAll('button').find((item) => item.text() === 'Confirm repayment')!.trigger('click')
    await flushPromises()

    expect(sessionStorage.getItem('relief-pending-7')).toBeNull()
    expect(wrapper!.text()).not.toContain('submission uncertain')
    expect(wrapper!.find('[role="alert"]').text()).toContain('repayment amount is invalid')
  })

  it('tolerates null or empty collections from the status API', async () => {
    state = baseStatus({
      loans: null as unknown as ReliefStatus['loans'],
      transactions: null as unknown as ReliefStatus['transactions']
    })
    await render()
    expect(wrapper!.text()).toContain('No loan records yet')
    expect(wrapper!.text()).toContain('No relief activity yet')
  })

  it('keeps closed loan history and transaction kinds visible', async () => {
    state = baseStatus({
      loans: [
        {
          id: 12,
          user_id: 7,
          principal_cents: 1000,
          interest_bps: 500,
          interest_cents: 50,
          paid_cents: 1050,
          remaining_cents: 0,
          reserve_cents: 100,
          created_at: '2026-11-01T00:00:00Z',
          due_at: '2026-11-08T00:00:00Z',
          closed_at: '2026-11-06T00:00:00Z',
          overdue: false
        }
      ],
      transactions: [
        { id: 1, loan_id: 12, kind: 'borrow', amount_cents: 1000, balance_after: 12.5, created_at: '2026-11-01T00:00:00Z' },
        { id: 2, loan_id: 12, kind: 'auto', amount_cents: 50, balance_after: 8.5, created_at: '2026-11-06T00:00:00Z' },
        { id: 3, loan_id: 12, kind: 'repay', amount_cents: 1000, balance_after: 7.5, created_at: '2026-11-06T01:00:00Z' }
      ]
    })
    await render()
    expect(wrapper!.text()).toContain('Closed')
    expect(wrapper!.text()).toContain('Borrowed')
    expect(wrapper!.text()).toContain('Auto recovery')
    expect(wrapper!.text()).toContain('Manual repayment')
    expect(wrapper!.text()).toContain('+$10.00')
    expect(wrapper!.text()).toContain('-$10.00')
  })
})
