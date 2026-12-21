import { apiClient } from './client'

export interface ReliefConfig {
  enabled: boolean
  threshold_cents: number
  principal_cents: number
  interest_bps: number
  term_days: number
  cooldown_days: number
  min_account_days: number
  daily_cap_cents: number
  reserve_cents: number
}

export interface ReliefLoan {
  id: number
  user_id: number
  principal_cents: number
  interest_bps: number
  interest_cents: number
  paid_cents: number
  remaining_cents: number
  reserve_cents: number
  created_at: string
  due_at: string
  closed_at: string | null
  overdue: boolean
}

export interface ReliefTransaction {
  id: number
  loan_id: number
  kind: 'borrow' | 'repay' | 'auto'
  amount_cents: number
  balance_after: number
  created_at: string
}

export type ReliefIneligibleReason =
  | ''
  | 'disabled'
  | 'active'
  | 'balance'
  | 'age'
  | 'cooldown'
  | 'daily_cap'

export interface ReliefStatus {
  balance: number
  config: ReliefConfig
  eligible: boolean
  reason: ReliefIneligibleReason
  next_eligible_at: string | null
  interest_cents: number
  total_cents: number
  terms_key: string
  active: ReliefLoan | null
  loans: ReliefLoan[]
  transactions: ReliefTransaction[]
}

export interface ReliefBorrowRequest {
  request_id: string
  terms_key: string
  accepted: true
}

export interface ReliefRepayRequest {
  request_id: string
  loan_id: number
  amount_cents: number
}

export interface ReliefAdminStats {
  active_count: number
  overdue_count: number
  issued_cents: number
  today_issued_cents: number
  repaid_cents: number
  interest_received_cents: number
  outstanding_cents: number
}

export type ReliefAdminStatus = 'all' | 'active' | 'overdue' | 'closed'

export interface ReliefAdminLoan extends ReliefLoan {
  username: string
  email: string
}

export interface ReliefAdminResponse {
  config: ReliefConfig
  stats: ReliefAdminStats
  items: ReliefAdminLoan[]
  total: number
}

export interface ReliefAdminQuery {
  page: number
  page_size: number
  status: ReliefAdminStatus
}

export const reliefAPI = {
  async status() {
    return (await apiClient.get<ReliefStatus>('/relief/status')).data
  },
  async borrow(request: ReliefBorrowRequest) {
    return (await apiClient.post<ReliefTransaction>('/relief/borrow', request)).data
  },
  async repay(request: ReliefRepayRequest) {
    return (await apiClient.post<ReliefTransaction>('/relief/repay', request)).data
  },
  async adminList(query: ReliefAdminQuery) {
    return (
      await apiClient.get<ReliefAdminResponse>('/admin/relief', {
        params: {
          page: query.page,
          page_size: query.page_size,
          status: query.status
        }
      })
    ).data
  },
  async adminSaveConfig(config: ReliefConfig) {
    return (await apiClient.put<ReliefConfig>('/admin/relief/settings', config)).data
  }
}
