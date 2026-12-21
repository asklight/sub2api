import { apiClient } from './client'

export interface SlotOutcome { id: string; kind: 'miss' | 'win' | 'refund' | 'bomb'; probability: number; reward: number }
export type SlotBalanceRuleId = 'base' | 'low' | 'high' | 'super'
export interface SlotTier {
  id: 'free' | 'normal' | 'premium'
  cost: number
  daily_limit: number
  bomb_rate: number
  low_balance_bomb_probability?: number
  high_balance_bomb_probability?: number
  super_balance_bomb_probability?: number
  low_balance_bomb_rate?: number
  high_balance_bomb_rate?: number
  super_balance_bomb_rate?: number
  first_reward: number
  streak_bonuses: number[]
  outcomes: SlotOutcome[]
}
export interface SlotConfig {
  enabled: boolean
  low_balance_enabled: boolean
  low_balance_threshold: number
  high_balance_enabled: boolean
  high_balance_threshold: number
  super_balance_enabled: boolean
  super_balance_threshold: number
  low_balance_reward_multiplier: number
  tiers: SlotTier[]
}
export interface SlotBalanceRule {
  id: Exclude<SlotBalanceRuleId, 'base'>
  threshold: number
  bomb_probability: number
  bomb_rate: number
  reward_multiplier: number
}
export interface SlotRound {
  id: number; request_id: string; date: string; tier: SlotTier['id']; outcome: string
  cost: number; principal: number; reward: number; streak_bonus: number; bomb: number; streak: number
  status: 'pending' | 'settled' | 'collected' | 'doubled' | 'double_lost' | 'expired'
  awarded: number; balance_after: number; created_at: string; expires_at: string; settled_at: string | null
}
export interface SlotTierStatus extends SlotTier {
  remaining: number; streak: number; bomb_used: number; max_bomb: number
  base_bomb_probability: number
  base_bomb_rate?: number
  balance_rule?: SlotBalanceRuleId
  reward_multiplier?: number
  rules_key?: string
  balance_rules?: SlotBalanceRule[]
}
export interface SlotStatus {
  enabled: boolean; today: string; timezone: string; server_time: string; balance: number; today_net: number
  high_balance_threshold?: number
  tiers: SlotTierStatus[]; pending: SlotRound | null; records: SlotRound[]
}
export type SlotStatsRange = 'today' | '7d' | '30d' | 'all'
export interface SlotTierStats {
  tier: SlotTier['id']
  rounds: number
  players: number
  cost: number
  principal_returned: number
  stake_kept: number
  bomb_deducted: number
  awarded: number
  streak_awarded: number
  pending_rewards: number
  platform_net: number
}
export interface SlotDailyStats {
  date: string
  rounds: number
  players: number
  paid_cost: number
  principal_returned: number
  stake_kept: number
  bomb_deducted: number
  free_awarded: number
  paid_awarded: number
  pending_rewards: number
  platform_net: number
}
export interface SlotUserStats {
  user_id: number
  username: string
  email: string
  rounds: number
  paid_cost: number
  stake_kept: number
  bomb_deducted: number
  awarded: number
  streak_awarded: number
  user_net: number
}
export interface SlotStats {
  today: string
  range: SlotStatsRange
  start_date: string
  end_date: string
  rounds: number
  players: number
  free_awarded: number
  paid_cost: number
  principal_returned: number
  stake_kept: number
  paid_awarded: number
  bomb_deducted: number
  streak_awarded: number
  pending_rewards: number
  platform_net: number
  free_net: number
  paid_net: number
  double_wins: number
  double_losses: number
  double_platform_net: number
  by_tier: SlotTierStats[]
  daily: SlotDailyStats[]
  top_winners: SlotUserStats[]
  top_contributors: SlotUserStats[]
}
export const slotsAPI = {
  async status() { return (await apiClient.get<SlotStatus>('/slots/status')).data },
  async spin(tier: string, request_id: string, expected_bomb_probability?: number, expected_rules_key?: string) {
    return (await apiClient.post<SlotRound>('/slots/spin', { tier, request_id, expected_bomb_probability, expected_rules_key })).data
  },
  async settle(id: number, action: 'collect' | 'double') { return (await apiClient.post<SlotRound>(`/slots/${id}/settle`, { action })).data },
  async config() { return (await apiClient.get<SlotConfig>('/admin/slots/settings')).data },
  async saveConfig(config: SlotConfig) { return (await apiClient.put<SlotConfig>('/admin/slots/settings', config)).data },
  async stats(range: SlotStatsRange = 'today') { return (await apiClient.get<SlotStats>('/admin/slots/stats', { params: { range } })).data }
}
