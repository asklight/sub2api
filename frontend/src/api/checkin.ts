import { apiClient } from './client'

export interface CheckinConfig {
  enabled: boolean
  luck_enabled: boolean
  min_reward: number
  max_reward: number
  min_multiplier: number
  max_multiplier: number
}
export interface CheckinRecord {
  date: string
  checkin_type: 'normal' | 'luck'
  reward_amount: number
  bet_amount: number
  multiplier: number
  balance_after: number
  streak_days: number
  created_at: string
}
export interface CheckinStatus extends CheckinConfig {
  today: string
  timezone: string
  can_checkin: boolean
  streak_days: number
  balance: number
  concurrency: number
  today_record: CheckinRecord | null
}
export type CheckinFilter = 'all' | 'checked' | 'unchecked' | 'normal' | 'luck'
export interface CheckinAdminUser {
  user_id: number
  username: string
  email: string
  role: string
  record: CheckinRecord | null
  last_date: string
  streak_days: number
  total_days: number
  total_amount: number
}
export interface CheckinOverview {
  date: string
  today: string
  summary: {
    users: number
    normal: number
    luck: number
    normal_amount: number
    luck_amount: number
    net_amount: number
  }
  total: number
  items: CheckinAdminUser[]
}
export interface CheckinHistory {
  total: number
  records: CheckinRecord[]
}
export interface CheckinPage {
  date?: string
  page: number
  page_size: number
}
export const checkinAPI = {
  async overview(params: CheckinPage & { filter: CheckinFilter; search: string }) {
    return (await apiClient.get<CheckinOverview>('/admin/checkin/overview', { params })).data
  },
  async history(userID: number, params: CheckinPage) {
    return (await apiClient.get<CheckinHistory>(`/admin/checkin/users/${userID}/records`, { params })).data
  },
  async status() { return (await apiClient.get<CheckinStatus>('/checkin/status')).data },
  async calendar() { return (await apiClient.get<{ records: CheckinRecord[] }>('/checkin/calendar')).data },
  async claim(mode: 'normal' | 'luck', amount = 0) {
    return (await apiClient.post<CheckinRecord>(mode === 'luck' ? '/checkin/luck' : '/checkin', { bet_amount: amount })).data
  },
  async config() { return (await apiClient.get<CheckinConfig>('/admin/checkin/settings')).data },
  async saveConfig(config: CheckinConfig) { return (await apiClient.put<CheckinConfig>('/admin/checkin/settings', config)).data }
}
