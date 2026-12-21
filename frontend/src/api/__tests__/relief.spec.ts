import { beforeEach, describe, expect, it, vi } from 'vitest'
import { reliefAPI } from '@/api/relief'

const client = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  put: vi.fn()
}))
vi.mock('../client', () => ({ apiClient: client }))

describe('relief API layer', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('uses relative status, borrow, and repay endpoints', async () => {
    client.get.mockResolvedValue({ data: { eligible: true } })
    client.post.mockResolvedValue({ data: { id: 1 } })

    expect(await reliefAPI.status()).toEqual({ eligible: true })
    expect(client.get).toHaveBeenCalledWith('/relief/status')

    const borrow = { request_id: 'request-1', terms_key: 'terms-v1', accepted: true as const }
    await reliefAPI.borrow(borrow)
    expect(client.post).toHaveBeenCalledWith('/relief/borrow', borrow)

    const repay = { request_id: 'request-2', loan_id: 7, amount_cents: 125 }
    await reliefAPI.repay(repay)
    expect(client.post).toHaveBeenCalledWith('/relief/repay', repay)
  })

  it('passes admin filters and pagination without resetting or rewriting them', async () => {
    const response = { config: {}, stats: {}, items: [], total: 0 }
    client.get.mockResolvedValue({ data: response })
    expect(await reliefAPI.adminList({ page: 3, page_size: 20, status: 'overdue' })).toEqual(response)
    expect(client.get).toHaveBeenCalledWith('/admin/relief', {
      params: { page: 3, page_size: 20, status: 'overdue' }
    })
  })

  it('saves the integer config object to the admin settings endpoint', async () => {
    const config = {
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
    client.put.mockResolvedValue({ data: config })
    expect(await reliefAPI.adminSaveConfig(config)).toEqual(config)
    expect(client.put).toHaveBeenCalledWith('/admin/relief/settings', config)
  })
})
