<template>
  <AppLayout>
    <div class="space-y-6">
      <div v-if="error" role="alert" class="card flex flex-wrap items-center justify-between gap-3 p-5 text-red-600 dark:text-red-400">
        <p>{{ error }}</p><button class="btn btn-secondary btn-sm" :disabled="loading || spinning" @click="load">{{ t('slots.retry') }}</button>
      </div>
      <p v-if="!status && loading" role="status" class="py-12 text-center text-gray-500">{{ t('slots.loading') }}</p>
      <template v-if="status">
        <div class="grid gap-4 sm:grid-cols-3">
          <div class="card p-5"><p class="text-sm text-gray-500 dark:text-dark-400">{{ t('slots.balance') }}</p><p class="mt-2 text-2xl font-semibold text-primary-600 dark:text-primary-400">{{ money(status.balance) }}</p></div>
          <div class="card p-5"><p class="text-sm text-gray-500 dark:text-dark-400">{{ t('slots.todayNet') }}</p><p class="mt-2 text-2xl font-semibold" :class="status.today_net < 0 ? 'text-amber-600' : 'text-primary-600 dark:text-primary-400'">{{ signed(status.today_net) }}</p></div>
          <div class="card p-5"><p class="text-sm text-gray-500 dark:text-dark-400">{{ t('slots.remainingTotal') }}</p><p class="mt-2 text-2xl font-semibold text-gray-900 dark:text-white">{{ status.tiers.reduce((sum, tier) => sum + tier.remaining, 0) }}<span class="ml-2 text-sm font-normal text-gray-400">/ {{ status.tiers.reduce((sum, tier) => sum + tier.daily_limit, 0) }}</span></p></div>
        </div>
        <div class="grid gap-6 xl:grid-cols-3">
          <div class="card p-5 sm:p-6 xl:col-span-2">
            <div class="grid grid-cols-3 gap-2 sm:gap-3">
              <button v-for="tier in status.tiers" :key="tier.id" class="rounded-xl border p-3 text-left transition sm:p-4" :class="selected === tier.id ? 'border-primary-400 bg-primary-50 text-primary-800 dark:border-primary-600 dark:bg-primary-900/20 dark:text-primary-200' : 'border-gray-200 text-gray-600 hover:bg-gray-50 dark:border-dark-700 dark:text-dark-300 dark:hover:bg-dark-800'" :disabled="locked" :aria-pressed="selected === tier.id" @click="selected = tier.id">
                <span class="block text-sm font-semibold sm:text-base">{{ t(`slots.${tier.id}`) }}</span>
                <span class="mt-1 block text-xs sm:text-sm">{{ tier.cost ? t('slots.cost', { amount: money(tier.cost) }) : t('slots.freeCost') }}</span>
                <span class="mt-3 block text-xs opacity-75">{{ t('slots.remaining', { count: tier.remaining, total: tier.daily_limit }) }}</span>
              </button>
            </div>
            <div class="my-6 rounded-2xl border border-gray-100 bg-gray-50/80 px-4 py-8 text-center dark:border-dark-700 dark:bg-dark-800/60 sm:py-10">
              <p class="text-xs font-medium tracking-widest text-gray-400 dark:text-dark-400">{{ t('slots.machineHint') }}</p>
              <div class="mx-auto my-6 flex max-w-sm justify-center gap-3 sm:gap-5" :aria-label="spinning ? t('slots.playing') : latest ? t(`slots.${latest.outcome}`) : t('slots.ready')">
                <div v-for="(symbol, i) in symbols" :key="i" class="flex h-20 w-20 items-center justify-center rounded-xl border border-gray-200 bg-white text-4xl font-semibold text-primary-500 shadow-sm dark:border-dark-600 dark:bg-dark-900 dark:text-primary-400 sm:h-24 sm:w-24" :class="{ 'slot-spinning': spinning }" :style="{ animationDelay: `${i * 80}ms` }" aria-hidden="true">{{ symbol }}</div>
              </div>
              <p class="min-h-6 text-sm font-medium text-gray-700 dark:text-dark-200" role="status" aria-live="polite">{{ spinning ? t('slots.playing') : latest ? `${t('slots.result')} · ${t(`slots.${latest.outcome}`)}` : t('slots.ready') }}</p>
            </div>
            <template v-if="current">
              <div class="mb-5 flex flex-wrap items-center justify-between gap-3 text-sm">
                <span class="rounded-full bg-primary-50 px-3 py-1.5 font-medium text-primary-700 dark:bg-primary-900/20 dark:text-primary-300">{{ t('slots.streak', { count: current.streak }) }}</span>
                <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('slots.maxLoss', { amount: money(maxLoss) }) }}</span>
              </div>
              <div class="mb-4 rounded-lg bg-amber-50 px-3 py-2 text-xs leading-relaxed text-amber-900 dark:bg-amber-900/20 dark:text-amber-200" aria-live="polite">
                <strong>{{ t('slots.currentRuleSummary', { rule: t(firstFree ? 'slots.guaranteed' : ruleLabelKey(currentRule)), prob: effectiveBombProbability, rate: effectiveBombRate, multiplier: effectiveMultiplier }) }}</strong>
                <details v-if="balanceRules.length || baseRuleLine" class="mt-1">
                  <summary class="cursor-pointer font-medium">{{ t(firstFree ? 'slots.standardRuleDetails' : 'slots.currentRuleDetails') }}</summary>
                  <ul v-if="balanceRules.length" class="mt-1.5 space-y-1">
                    <li v-for="rule in balanceRules" :key="rule.id">{{ balanceRuleText(rule) }}</li>
                    <li v-if="lowRule">{{ t('slots.lowMultiplierRule', { multiplier: percent(lowRule.reward_multiplier) }) }}</li>
                  </ul>
                  <p v-else class="mt-1.5">{{ t('slots.noBalanceRules') }}</p>
                  <p v-if="baseRuleLine" class="mt-1.5">{{ baseRuleLine }}</p>
                </details>
                <p v-else class="mt-1">{{ t('slots.noBalanceRules') }}</p>
              </div>
              <p v-if="!status.enabled" class="mb-4 text-sm text-gray-500">{{ t('slots.disabled') }}</p>
              <p v-if="unresolved" class="mb-4 text-sm text-amber-600 dark:text-amber-400">{{ t('slots.uncertain') }}</p>
              <div class="flex flex-wrap gap-3">
                <button class="btn btn-primary flex-1" :disabled="!canPlay" @click="start(1)">{{ spinning ? t('slots.playing') : unresolved ? t('slots.retryRound') : current.remaining === 0 ? t('slots.exhausted') : t('slots.play') }}</button>
                <button v-if="selected === 'free'" class="btn btn-secondary" :disabled="!canPlay || !!unresolved" @click="start(5)">{{ t('slots.playFive') }}</button>
              </div>
              <p v-if="batchLeft > 0" class="mt-3 text-xs text-gray-500">{{ t('slots.batch', { count: batchLeft }) }}</p>
            </template>
          </div>
          <div v-if="current" class="card p-5 sm:p-6">
            <h2 class="mb-5 font-semibold text-gray-900 dark:text-white">{{ t('slots.rules') }}</h2>
            <div class="space-y-4 text-sm leading-relaxed text-gray-500 dark:text-dark-400">
              <p v-if="current.first_reward" class="rounded-lg bg-primary-50 p-3 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300">{{ t('slots.firstRule', { amount: money(current.first_reward) }) }}</p>
              <p>{{ t('slots.bombRule', { rate: percent(current.bomb_rate * 100), used: money(current.bomb_used) }) }}</p>
              <p v-if="balanceRules.length">{{ t('slots.actualRuleLabel', { rule: t(ruleLabelKey(currentRule)) }) }}</p>
              <div class="space-y-2"><p v-for="(bonus, i) in current.streak_bonuses" :key="i" class="flex items-center gap-2 rounded-lg border border-gray-100 px-3 py-2 text-gray-700 dark:border-dark-700 dark:text-dark-200"><span class="text-primary-500">✦</span>{{ t('slots.streakBonus', { count: [3, 5, 7][i], amount: money(bonus) }) }}</p></div>
              <p>{{ t('slots.streakRule') }}</p><p>{{ t('slots.doubleRule') }}</p>
              <p class="border-t border-gray-100 pt-4 text-xs dark:border-dark-700">{{ t('slots.resetRule') }}</p>
            </div>
          </div>
        </div>
        <div v-if="current" class="card p-5 sm:p-6">
          <h2 class="mb-4 font-semibold text-gray-900 dark:text-white">{{ t('slots.prizePool') }} · {{ t(`slots.${current.id}`) }}</h2>
          <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
            <div v-for="outcome in displayedOutcomes" :key="outcome.id" class="rounded-xl border border-gray-100 p-4 dark:border-dark-700">
              <div class="flex items-center justify-between gap-2"><span class="text-sm font-medium text-gray-700 dark:text-dark-200">{{ t(`slots.${outcome.id}`) }}</span><span class="text-xs text-gray-400">{{ percent(outcome.probability / 100) }}%</span></div>
              <p class="mt-2 text-sm" :class="outcome.kind === 'bomb' ? 'text-amber-600 dark:text-amber-400' : 'text-primary-600 dark:text-primary-400'">{{ outcome.kind === 'bomb' ? t('slots.bombPrize') : outcome.kind === 'refund' ? t('slots.refundPrize') : money(outcome.reward) }}</p>
            </div>
          </div>
          <p class="mt-4 text-xs leading-relaxed text-gray-500 dark:text-dark-400">{{ t('slots.poolHint') }} {{ t('slots.prizePoolActualHint') }}</p>
        </div>
        <div class="card overflow-hidden">
          <div class="flex items-center justify-between p-5 sm:p-6"><h2 class="font-semibold text-gray-900 dark:text-white">{{ t('slots.history') }}</h2><button class="btn btn-secondary btn-sm" :disabled="loading || locked" @click="load">{{ t('slots.refresh') }}</button></div>
          <p v-if="!status.records.length" class="px-6 pb-6 text-sm text-gray-500">{{ t('slots.empty') }}</p>
          <div v-else class="overflow-x-auto"><table class="w-full whitespace-nowrap text-sm">
            <thead class="bg-gray-50 text-left text-xs text-gray-500 dark:bg-dark-800"><tr><th v-for="key in ['time', 'tier', 'outcome', 'fee', 'principal', 'baseReward', 'bonus', 'bombLoss', 'credited', 'net', 'status']" :key="key" class="px-4 py-3">{{ t(`slots.${key}`) }}</th></tr></thead>
            <tbody><tr v-for="r in status.records" :key="r.id" class="border-t border-gray-100 dark:border-dark-700"><td class="px-4 py-3 text-xs text-gray-500">{{ dateTime(r.created_at) }}</td><td class="px-4 py-3">{{ t(`slots.${r.tier}`) }}</td><td class="px-4 py-3">{{ t(`slots.${r.outcome}`) }}</td><td class="px-4 py-3">{{ money(r.cost) }}</td><td class="px-4 py-3">{{ money(r.principal) }}</td><td class="px-4 py-3">{{ money(r.reward) }}</td><td class="px-4 py-3">{{ money(r.streak_bonus) }}</td><td class="px-4 py-3">{{ money(r.bomb) }}</td><td class="px-4 py-3">{{ money(r.awarded) }}</td><td class="px-4 py-3" :class="net(r) < 0 ? 'text-amber-600' : 'text-primary-600 dark:text-primary-400'">{{ signed(net(r)) }}</td><td class="px-4 py-3 text-xs text-gray-500">{{ t(`slots.statuses.${r.status}`) }}</td></tr></tbody>
          </table></div>
        </div>
      </template>
    </div>
    <BaseDialog :show="!!pending" :title="t('slots.rewardTitle')" :show-close-button="!settling" :close-on-escape="!settling" @close="settle('collect')">
      <div v-if="pending" class="space-y-5">
        <div class="rounded-xl bg-primary-50 p-6 text-center dark:bg-primary-900/20"><p class="text-sm text-primary-700 dark:text-primary-300">{{ t('slots.rewardTotal') }}</p><p class="mt-2 text-4xl font-semibold text-primary-600 dark:text-primary-400">{{ money(pending.reward + pending.streak_bonus) }}</p></div>
        <dl class="space-y-3 text-sm"><div class="flex justify-between"><dt class="text-gray-500">{{ t('slots.baseReward') }}</dt><dd>{{ money(pending.reward) }}</dd></div><div class="flex justify-between"><dt class="text-gray-500">{{ t('slots.streakReward') }}</dt><dd>{{ money(pending.streak_bonus) }}</dd></div><div v-if="pending.principal" class="flex justify-between"><dt class="text-gray-500">{{ t('slots.principal') }}</dt><dd>{{ money(pending.principal) }}</dd></div></dl>
        <p class="rounded-lg bg-amber-50 p-3 text-sm text-amber-800 dark:bg-amber-900/20 dark:text-amber-300">{{ t('slots.doubleRisk') }}</p>
        <p class="text-xs text-gray-500">{{ t('slots.autoCollect', { seconds }) }}</p>
        <p v-if="settleError" role="alert" class="text-sm text-red-600">{{ settleError }}</p>
      </div>
      <template #footer><div v-if="pending" class="flex w-full flex-col gap-3 sm:flex-row"><button class="btn btn-secondary flex-1" :disabled="settling" @click="settle('collect')">{{ settling ? t('slots.settling') : t('slots.collect', { amount: money(pending.reward + pending.streak_bonus) }) }}</button><button class="btn btn-primary flex-1" :disabled="settling || seconds <= 0" @click="settle('double')">{{ t('slots.double', { amount: money(2 * (pending.reward + pending.streak_bonus)) }) }}</button></div></template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { isAxiosError } from 'axios'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { slotsAPI, type SlotBalanceRule, type SlotBalanceRuleId, type SlotRound, type SlotStatus, type SlotTier } from '@/api/slots'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { extractApiErrorCode, extractApiErrorMessage } from '@/utils/apiError'

const { t, locale } = useI18n(), app = useAppStore(), auth = useAuthStore()
const status = ref<SlotStatus | null>(null), latest = ref<SlotRound | null>(null)
const selected = ref<SlotTier['id']>('free')
const loading = ref(false), spinning = ref(false), settling = ref(false)
const error = ref(''), settleError = ref(''), batchLeft = ref(0)
const clock = ref(Date.now()), offset = ref(0)
type SavedSpin = { tier: SlotTier['id']; key: string; bomb?: number; rulesKey?: string }
const unresolved = ref<SavedSpin | null>(null)
let batchBomb = 0
let batchRulesKey = ''
const storageKey = () => `slots-round-${auth.user?.id ?? 'current'}`
let timer: ReturnType<typeof setInterval> | undefined
let active = true
const current = computed(() => status.value?.tiers.find(tier => tier.id === selected.value))
const firstFree = computed(() => current.value?.id === 'free' && current.value.remaining === current.value.daily_limit)
const poolBomb = computed(() => current.value?.outcomes.find(o => o.kind === 'bomb')?.probability ?? 0)
const balanceRules = computed<SlotBalanceRule[]>(() => {
  const tier = current.value
  const value = status.value
  if (!tier || !value) return []
  if (Array.isArray(tier.balance_rules)) return tier.balance_rules
  const baseRate = typeof tier.base_bomb_rate === 'number' && Number.isFinite(tier.base_bomb_rate)
    && tier.base_bomb_rate >= 0 && tier.base_bomb_rate <= 1
    ? tier.base_bomb_rate
    : tier.bomb_rate
  const highProbability = tier.high_balance_bomb_probability
  const highRate = tier.high_balance_bomb_rate
  const rules: SlotBalanceRule[] = []
  if (value.high_balance_threshold && highProbability != null) rules.push({
    id: 'high', threshold: value.high_balance_threshold,
    bomb_probability: highProbability, bomb_rate: highRate ?? baseRate, reward_multiplier: 1
  })
  return rules
})
const lowRule = computed(() => balanceRules.value.find(rule => rule.id === 'low'))
const currentRule = computed<SlotBalanceRuleId>(() => {
  const tier = current.value
  const value = status.value
  if (!tier) return 'base'
  if (tier.balance_rule) return tier.balance_rule
  if (!value) return 'base'
  const rules = balanceRules.value
  const superRule = rules.find(rule => rule.id === 'super')
  if (superRule && value.balance > superRule.threshold) return 'super'
  const highRule = rules.find(rule => rule.id === 'high')
  if (highRule && value.balance > highRule.threshold) return 'high'
  const lowRule = rules.find(rule => rule.id === 'low')
  if (lowRule && value.balance < lowRule.threshold) return 'low'
  return 'base'
})
const ruleLabelKeys: Record<SlotBalanceRuleId, string> = {
  base: 'slots.ruleBase', low: 'slots.ruleLow', high: 'slots.ruleHigh', super: 'slots.ruleSuper'
}
const ruleLabelKey = (rule: SlotBalanceRuleId | undefined) => ruleLabelKeys[rule ?? 'base']
const effectiveRulesKey = computed(() => {
  const tier = current.value
  if (!tier) return ''
  if (tier.rules_key) return tier.rules_key
  return JSON.stringify({
    rule: currentRule.value,
    outcomes: tier.outcomes.map(outcome => [outcome.id, outcome.probability, outcome.reward]),
    bomb_rate: tier.bomb_rate,
    first_reward: tier.first_reward,
    multiplier: tier.reward_multiplier ?? 1,
    rules: balanceRules.value
  })
})
const displayedOutcomes = computed(() => {
  const tier = current.value
  if (!tier) return []
  if (!firstFree.value) return tier.outcomes
  const guaranteed = tier.outcomes.filter(outcome => outcome.kind === 'miss' || outcome.kind === 'bomb')
    .reduce((sum, outcome) => sum + outcome.probability, 0)
  if (guaranteed <= 0) return tier.outcomes
  return [
    { id: 'guaranteed', kind: 'win', probability: guaranteed, reward: tier.first_reward },
    ...tier.outcomes.filter(outcome => outcome.kind !== 'miss' && outcome.kind !== 'bomb')
  ]
})
function balanceRuleText(rule: SlotBalanceRule) {
  const range = rule.id === 'low'
    ? t('slots.rangeLess', { amount: money(rule.threshold) })
    : rule.id === 'high' && superRule.value
    ? t('slots.rangeBetween', { min: money(rule.threshold), max: money(superRule.value.threshold) })
    : t('slots.rangeGreater', { amount: money(rule.threshold) })
  return t('slots.balanceRuleLine', {
    range,
    prob: percent(rule.bomb_probability / 100),
    rate: percent(rule.bomb_rate * 100),
    multiplier: percent(rule.reward_multiplier)
  })
}
const superRule = computed(() => balanceRules.value.find(rule => rule.id === 'super'))
const baseRuleLine = computed(() => {
  const tier = current.value
  const probability = tier?.base_bomb_probability
  const rate = tier?.base_bomb_rate
  if (typeof probability !== 'number' || !Number.isFinite(probability) || probability < 0 || probability > 10000) return ''
  if (typeof rate !== 'number' || !Number.isFinite(rate) || rate < 0 || rate > 1) return ''
  return t('slots.baseRuleLine', {
    prob: percent(probability / 100),
    rate: percent(rate * 100)
  })
})
const effectiveBombProbability = computed(() => firstFree.value ? 0 : poolBomb.value / 100)
const effectiveBombRate = computed(() => firstFree.value ? 0 : (current.value?.bomb_rate ?? 0) * 100)
const effectiveMultiplier = computed(() => current.value?.reward_multiplier ?? (lowRule.value && currentRule.value === 'low' ? lowRule.value.reward_multiplier : 1))
const maxLoss = computed(() => {
  const tier = current.value
  if (!tier || firstFree.value) return 0
  const miss = tier.outcomes.find(outcome => outcome.kind === 'miss')?.probability ?? 0
  if (poolBomb.value <= 0 && miss <= 0) return 0
  return tier.cost + (poolBomb.value > 0 ? tier.max_bomb : 0)
})
const pending = computed(() => status.value?.pending ?? null)
const seconds = computed(() => pending.value ? Math.max(0, Math.ceil((Date.parse(pending.value.expires_at) - clock.value - offset.value) / 1000)) : 0)
const locked = computed(() => spinning.value || settling.value || !!pending.value || batchLeft.value > 0 || !!unresolved.value)
const canPlay = computed(() => !loading.value && !spinning.value && !settling.value && !pending.value && !batchLeft.value && (unresolved.value || (status.value?.enabled && current.value && current.value.remaining > 0 && status.value.balance >= current.value.cost)))
const symbols = computed(() => latest.value?.outcome === 'bomb' ? ['●', '✕', '●'] : latest.value?.outcome === 'miss' ? ['◆', '✦', '★'] : latest.value ? ['★', '★', '★'] : ['✦', '★', '✦'])
const money = (v: number) => new Intl.NumberFormat(locale.value, { style: 'currency', currency: 'USD', maximumFractionDigits: 4 }).format(v)
const signed = (v: number) => `${v >= 0 ? '+' : '−'}${money(Math.abs(v))}`
const percent = (v: number) => new Intl.NumberFormat(locale.value, { maximumFractionDigits: 2 }).format(v)
const dateTime = (v: string) => new Intl.DateTimeFormat(locale.value, { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', timeZone: 'Asia/Shanghai' }).format(new Date(v))
const net = (r: SlotRound) => -r.cost + r.principal - r.bomb + r.awarded
function remember(value: typeof unresolved.value) {
  unresolved.value = value
  try { if (value) sessionStorage.setItem(storageKey(), JSON.stringify(value)); else sessionStorage.removeItem(storageKey()) } catch { /* In-memory retries still use the same request ID if storage is unavailable. */ }
}
async function load(): Promise<boolean> {
  if (loading.value) return false
  if (!spinning.value) error.value = ''
  loading.value = true
  try {
    const s = await slotsAPI.status()
    if (!active) return false
    status.value = s; offset.value = Date.parse(s.server_time) - Date.now(); clock.value = Date.now()
    if (unresolved.value) {
      const resolved = s.records.find(r => r.request_id === unresolved.value?.key)
      if (resolved) { latest.value = resolved; remember(null) }
    }
    return true
  } catch (e) { error.value = extractApiErrorMessage(e, t('slots.loadFailed')); return false }
  finally { loading.value = false }
}
async function refreshBalance() { try { await auth.refreshUser() } catch { app.showWarning(t('slots.refreshFailed')) } }
function start(count: number) {
  if (!canPlay.value) return
  batchBomb = poolBomb.value
  batchRulesKey = effectiveRulesKey.value
  batchLeft.value = unresolved.value ? 1 : Math.min(count, current.value?.remaining ?? 0)
  void nextRound()
}
async function nextRound() {
  if (!active || batchLeft.value <= 0 || pending.value || spinning.value) return
  if (!unresolved.value && (poolBomb.value !== batchBomb || effectiveRulesKey.value !== batchRulesKey)) {
    batchLeft.value = 0
    error.value = t('slots.oddsChanged')
    return
  }
  spinning.value = true; error.value = ''; batchLeft.value--
  const request: SavedSpin = unresolved.value ?? { tier: selected.value, key: crypto.randomUUID(), bomb: batchBomb, rulesKey: batchRulesKey }
  remember(request)
  let refreshed = true
  try {
    const r = await slotsAPI.spin(request.tier, request.key, request.bomb, request.rulesKey)
    remember(null); latest.value = r
    if (status.value) { status.value.balance = r.balance_after; status.value.pending = r.status === 'pending' ? r : null }
    refreshed = await load()
    if (refreshed) await refreshBalance()
    else batchLeft.value = 0
  } catch (e) {
    error.value = extractApiErrorMessage(e, t('slots.actionFailed'), { SLOT_ODDS_CHANGED: t('slots.oddsChanged') })
    batchLeft.value = 0
    if (extractApiErrorCode(e) === 'SLOT_ODDS_CHANGED' || (isAxiosError(e) && e.response && e.response.status >= 400 && e.response.status < 500)) remember(null)
    // Keep the request ID until the server confirms the result, even after a lost response.
    await load()
    refreshed = false
  } finally { spinning.value = false }
  if (active && refreshed && !pending.value && !unresolved.value && batchLeft.value > 0) await nextRound()
}
async function settle(action: 'collect' | 'double', continueBatch = true) {
  if (!pending.value || settling.value) return false
  settling.value = true; settleError.value = ''
  let refreshed = true
  try {
    const r = await slotsAPI.settle(pending.value.id, action)
    latest.value = r
    if (status.value) { status.value.pending = null; status.value.balance = r.balance_after }
    app.showSuccess(r.status === 'double_lost' ? t('slots.doubleLost') : t(r.status === 'doubled' ? 'slots.doubled' : 'slots.collected', { amount: money(r.awarded) }))
    refreshed = await load()
    if (refreshed) await refreshBalance()
    else batchLeft.value = 0
  } catch (e) { settleError.value = extractApiErrorMessage(e, t('slots.actionFailed')); batchLeft.value = 0; return false }
  finally { settling.value = false }
  if (continueBatch && active && refreshed && batchLeft.value > 0) await nextRound()
  return true
}
function focus() { if (!spinning.value && !settling.value) void load() }
onMounted(async () => {
  try { const saved = sessionStorage.getItem(storageKey()); if (saved) { const v = JSON.parse(saved); if (['free', 'normal', 'premium'].includes(v.tier) && typeof v.key === 'string' && (v.bomb == null || typeof v.bomb === 'number') && (v.rulesKey == null || typeof v.rulesKey === 'string')) { unresolved.value = v; selected.value = v.tier } } } catch { /* A corrupted or unavailable browser store does not affect server records. */ }
  await load()
  timer = setInterval(() => { clock.value = Date.now(); if (pending.value && seconds.value <= 0 && !settling.value && !settleError.value) void settle('collect') }, 1000)
  window.addEventListener('focus', focus)
})
onBeforeRouteLeave(async () => { batchLeft.value = 0; if (spinning.value || settling.value) return false; if (pending.value) return await settle('collect', false); return true })
onUnmounted(() => { active = false; clearInterval(timer); window.removeEventListener('focus', focus) })
</script>

<style scoped>
.slot-spinning { animation: slot-spin 0.35s ease-in-out infinite alternate; }
@keyframes slot-spin { from { transform: translateY(-5px); opacity: 0.4; } to { transform: translateY(5px); opacity: 1; } }
@media (prefers-reduced-motion: reduce) { .slot-spinning { animation: none; } }
</style>
