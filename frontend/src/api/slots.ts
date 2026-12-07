import { apiClient } from './client'

export interface SlotOutcome { id: string; kind: 'miss' | 'win' | 'refund' | 'bomb'; probability: number; reward: number }
export interface SlotTier {
  id: 'free' | 'normal' | 'premium'
  cost: number
  daily_limit: number
  bomb_rate: number
  bomb_cap: number
  bomb_daily_cap: number
  first_reward: number
  streak_bonuses: number[]
  outcomes: SlotOutcome[]
}
export interface SlotConfig { enabled: boolean; tiers: SlotTier[] }
export interface SlotRound {
  id: number; request_id: string; date: string; tier: SlotTier['id']; outcome: string
  cost: number; principal: number; reward: number; streak_bonus: number; bomb: number; streak: number
  status: 'pending' | 'settled' | 'collected' | 'doubled' | 'double_lost' | 'expired'
  awarded: number; balance_after: number; created_at: string; expires_at: string; settled_at: string | null
}
export interface SlotTierStatus extends SlotTier { remaining: number; streak: number; bomb_used: number; max_bomb: number }
export interface SlotStatus {
  enabled: boolean; today: string; timezone: string; server_time: string; balance: number; today_net: number
  tiers: SlotTierStatus[]; pending: SlotRound | null; records: SlotRound[]
}
export interface SlotStats {
  today: string; rounds: number; players: number; free_awarded: number; paid_cost: number
  principal_returned: number; paid_awarded: number; bomb_deducted: number; streak_awarded: number; pending_rewards: number
}
export const slotsAPI = {
  async status() { return (await apiClient.get<SlotStatus>('/slots/status')).data },
  async spin(tier: string, request_id: string) { return (await apiClient.post<SlotRound>('/slots/spin', { tier, request_id })).data },
  async settle(id: number, action: 'collect' | 'double') { return (await apiClient.post<SlotRound>(`/slots/${id}/settle`, { action })).data },
  async config() { return (await apiClient.get<SlotConfig>('/admin/slots/settings')).data },
  async saveConfig(config: SlotConfig) { return (await apiClient.put<SlotConfig>('/admin/slots/settings', config)).data },
  async stats() { return (await apiClient.get<SlotStats>('/admin/slots/stats')).data }
}
