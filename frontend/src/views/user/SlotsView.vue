<template>
  <AppLayout>
    <div class="space-y-6">
      <div v-if="error" role="alert" class="card flex flex-wrap items-center justify-between gap-3 p-5 text-red-600 dark:text-red-400">
        <p>{{ error }}</p><button class="btn btn-secondary btn-sm" :disabled="loading || spinning" @click="load">{{ t('slots.retry') }}</button>
      </div>
      <p v-if="!status && loading" role="status" class="py-12 text-center text-sm text-gray-500 dark:text-dark-400">{{ t('slots.loading') }}</p>
      <template v-if="status">
        <div class="grid gap-4 sm:grid-cols-3">
          <div class="card p-5"><p class="text-sm text-gray-500 dark:text-dark-400">{{ t('slots.balance') }}</p><p class="mt-2 text-2xl font-semibold tracking-tight tabular-nums text-primary-600 dark:text-primary-400">{{ money(status.balance) }}</p></div>
          <div class="card p-5"><p class="text-sm text-gray-500 dark:text-dark-400">{{ t('slots.todayNet') }}</p><p class="mt-2 text-2xl font-semibold tracking-tight tabular-nums" :class="status.today_net < 0 ? 'text-amber-600 dark:text-amber-400' : 'text-primary-600 dark:text-primary-400'">{{ signed(status.today_net) }}</p></div>
          <div class="card p-5"><p class="text-sm text-gray-500 dark:text-dark-400">{{ t('slots.remainingTotal') }}</p><p class="mt-2 text-2xl font-semibold tracking-tight tabular-nums text-gray-900 dark:text-white">{{ status.tiers.reduce((sum, tier) => sum + tier.remaining, 0) }}<span class="ml-2 text-sm font-normal text-gray-400 dark:text-dark-500">/ {{ status.tiers.reduce((sum, tier) => sum + tier.daily_limit, 0) }}</span></p></div>
        </div>
        <div class="grid gap-6 xl:grid-cols-3">
          <div class="card p-5 sm:p-6 xl:col-span-2">
            <div class="grid grid-cols-3 gap-2 sm:gap-3">
              <button v-for="tier in status.tiers" :key="tier.id" type="button" class="min-w-0 rounded-xl border p-2.5 text-left transition-colors duration-200 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500/50 disabled:cursor-not-allowed sm:p-4" :class="selected === tier.id ? 'border-primary-300 bg-primary-50 text-primary-800 shadow-sm dark:border-primary-700 dark:bg-primary-900/20 dark:text-primary-200' : 'border-gray-200 bg-white text-gray-600 hover:border-gray-300 hover:bg-gray-50 disabled:opacity-60 disabled:hover:border-gray-200 disabled:hover:bg-white dark:border-dark-700 dark:bg-dark-800/40 dark:text-dark-300 dark:hover:border-dark-600 dark:hover:bg-dark-800 dark:disabled:hover:border-dark-700 dark:disabled:hover:bg-dark-800/40'" :disabled="locked" :aria-pressed="selected === tier.id" @click="selected = tier.id">
                <span class="block truncate text-sm font-semibold sm:text-base">{{ t(`slots.${tier.id}`) }}</span>
                <span class="mt-1 block break-words text-[11px] leading-snug tabular-nums sm:text-sm">{{ tier.cost ? t('slots.cost', { amount: money(tier.cost) }) : t('slots.freeCost') }}</span>
                <span class="mt-2 block break-words text-[11px] leading-snug tabular-nums opacity-75 sm:mt-3 sm:text-xs">{{ t('slots.remaining', { count: tier.remaining, total: tier.daily_limit }) }}</span>
              </button>
            </div>
            <div class="my-6">
              <SlotMachineCabinet
                ref="cabinetRef"
                :latest="latest"
                :spinning="spinning"
                :disabled="locked"
              />
            </div>
            <template v-if="current">
              <div class="mb-5 flex flex-wrap items-center justify-between gap-3 text-sm">
                <span class="inline-flex items-center gap-1.5 rounded-full bg-primary-50 px-3 py-1 text-xs font-medium tabular-nums text-primary-700 dark:bg-primary-900/20 dark:text-primary-300 sm:text-sm"><span class="h-1.5 w-1.5 rounded-full bg-primary-500" aria-hidden="true"></span>{{ t('slots.streak', { count: current.streak }) }}</span>
                <span class="text-xs tabular-nums text-gray-500 dark:text-dark-400">{{ t('slots.maxLoss', { amount: money(maxLoss) }) }}</span>
              </div>
              <p v-if="!status.enabled" class="mb-4 text-sm text-gray-500 dark:text-dark-400">{{ t('slots.disabled') }}</p>
              <p v-if="unresolved" class="mb-4 text-sm text-amber-600 dark:text-amber-400">{{ t('slots.uncertain') }}</p>
              <div class="flex flex-wrap gap-3">
                <button class="btn btn-primary flex-1" :disabled="!canPlay" @click="start(1)">{{ spinning ? t('slots.playing') : unresolved ? t('slots.retryRound') : current.remaining === 0 ? t('slots.exhausted') : t('slots.play') }}</button>
                <button v-if="selected === 'free'" class="btn btn-secondary" :disabled="!canPlay || !!unresolved" @click="start(5)">{{ t('slots.playFive') }}</button>
              </div>
              <p v-if="batchLeft > 0" class="mt-3 text-xs tabular-nums text-gray-500 dark:text-dark-400">{{ t('slots.batch', { count: batchLeft }) }}</p>
            </template>
          </div>
          <div v-if="current" class="card p-5 sm:p-6">
            <h2 class="mb-5 font-semibold text-gray-900 dark:text-white">{{ t('slots.rules') }}</h2>
            <div class="space-y-4 text-sm leading-relaxed text-gray-500 dark:text-dark-400">
              <p v-if="current.first_reward" class="rounded-lg bg-primary-50 p-3 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300">{{ t('slots.firstRule', { amount: money(current.first_reward) }) }}</p>
              <p>{{ t('slots.bombRule', { rate: percent(current.bomb_rate * 100), used: money(current.bomb_used) }) }}</p>
              <div class="space-y-2"><p v-for="(bonus, i) in current.streak_bonuses" :key="i" class="flex items-center gap-2 rounded-lg border border-gray-100 bg-gray-50/60 px-3 py-2 tabular-nums text-gray-700 dark:border-dark-700 dark:bg-dark-800/40 dark:text-dark-200"><span class="text-primary-500">✦</span>{{ t('slots.streakBonus', { count: [3, 5, 7][i], amount: money(bonus) }) }}</p></div>
              <p>{{ t('slots.streakRule') }}</p><p>{{ t('slots.doubleRule') }}</p>
              <p class="border-t border-gray-100 pt-4 text-xs dark:border-dark-700">{{ t('slots.resetRule') }}</p>
            </div>
          </div>
        </div>
        <div v-if="current" class="card p-5 sm:p-6">
          <h2 class="mb-4 font-semibold text-gray-900 dark:text-white">{{ t('slots.prizePool') }} · {{ t(`slots.${current.id}`) }}</h2>
          <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
            <div v-for="outcome in displayedOutcomes" :key="outcome.id" class="flex min-w-0 items-center gap-3 rounded-xl border border-gray-100 bg-white p-3.5 transition-colors duration-200 hover:border-gray-200 hover:bg-gray-50/80 dark:border-dark-700 dark:bg-dark-800/40 dark:hover:border-dark-600 dark:hover:bg-dark-800" data-testid="slots-prize-card" :data-outcome-id="outcome.id">
              <SlotSymbolIcon :symbol="outcomeSymbol(outcome.id)" size="sm" />
              <div class="min-w-0 flex-1">
                <p class="truncate text-sm font-medium text-gray-700 dark:text-dark-200">{{ t(`slots.${outcome.id}`) }}</p>
                <p class="mt-0.5 break-words text-sm font-semibold tabular-nums" :class="outcomeRewardClass(outcome)">{{ outcome.kind === 'bomb' ? t('slots.bombPrize') : outcome.kind === 'refund' ? t('slots.refundPrize') : money(outcome.reward) }}</p>
              </div>
            </div>
          </div>
          <p class="mt-4 text-xs leading-relaxed text-gray-500 dark:text-dark-400">{{ t('slots.poolHint') }}</p>
        </div>
        <div class="card overflow-hidden">
          <div class="flex items-center justify-between gap-3 p-5 sm:p-6"><h2 class="font-semibold text-gray-900 dark:text-white">{{ t('slots.history') }}</h2><button class="btn btn-secondary btn-sm" :disabled="loading || locked" @click="load">{{ t('slots.refresh') }}</button></div>
          <p v-if="!status.records.length" class="px-5 pb-6 text-sm text-gray-500 dark:text-dark-400 sm:px-6">{{ t('slots.empty') }}</p>
          <div v-else class="overflow-x-auto"><table class="w-full whitespace-nowrap text-sm">
            <thead class="bg-gray-50 text-left text-xs text-gray-500 dark:bg-dark-800/60 dark:text-dark-400"><tr><th v-for="key in ['time', 'tier', 'outcome', 'fee', 'principal', 'baseReward', 'bonus', 'bombLoss', 'credited', 'net', 'status']" :key="key" class="px-4 py-3 font-medium">{{ t(`slots.${key}`) }}</th></tr></thead>
            <tbody class="tabular-nums text-gray-700 dark:text-dark-200"><tr v-for="r in status.records" :key="r.id" class="border-t border-gray-100 transition-colors hover:bg-gray-50/60 dark:border-dark-700 dark:hover:bg-dark-800/40"><td class="px-4 py-3 text-xs text-gray-500 dark:text-dark-400">{{ dateTime(r.created_at) }}</td><td class="px-4 py-3">{{ t(`slots.${r.tier}`) }}</td><td class="px-4 py-2"><span class="inline-flex items-center gap-2"><SlotSymbolIcon :symbol="outcomeSymbol(r.outcome)" size="sm" />{{ t(`slots.${r.outcome}`) }}</span></td><td class="px-4 py-3">{{ money(r.cost) }}</td><td class="px-4 py-3">{{ money(r.principal) }}</td><td class="px-4 py-3">{{ money(r.reward) }}</td><td class="px-4 py-3">{{ money(r.streak_bonus) }}</td><td class="px-4 py-3">{{ money(r.bomb) }}</td><td class="px-4 py-3">{{ money(r.awarded) }}</td><td class="px-4 py-3 font-medium" :class="net(r) < 0 ? 'text-amber-600 dark:text-amber-400' : 'text-primary-600 dark:text-primary-400'">{{ signed(net(r)) }}</td><td class="px-4 py-3 text-xs text-gray-500 dark:text-dark-400">{{ t(`slots.statuses.${r.status}`) }}</td></tr></tbody>
          </table></div>
        </div>
      </template>
    </div>
    <SlotRewardDialog
      :pending="pending"
      :double-result="doubleResult"
      :doubling="doubling"
      :settling="settling"
      :seconds="seconds"
      :batch-left="batchLeft"
      :settle-error="settleError"
      @collect="settle('collect')"
      @double="settle('double')"
      @dismiss-result="dismissDoubleResult"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { isAxiosError } from 'axios'
import AppLayout from '@/components/layout/AppLayout.vue'
import SlotMachineCabinet from '@/components/slots/SlotMachineCabinet.vue'
import SlotSymbolIcon from '@/components/slots/SlotSymbolIcon.vue'
import SlotRewardDialog, { type SlotDoubleResult } from '@/components/slots/SlotRewardDialog.vue'
import { SLOT_SYMBOL_IDS, type SlotSymbolId } from '@/components/slots/slotReels'
import { slotsAPI, type SlotPlayerOutcome, type SlotRound, type SlotStatus, type SlotTier } from '@/api/slots'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { extractApiErrorMessage } from '@/utils/apiError'
import { slotAudio } from '@/utils/slotAudio'

const { t, locale } = useI18n(), app = useAppStore(), auth = useAuthStore()
const cabinetRef = ref<InstanceType<typeof SlotMachineCabinet> | null>(null)
const status = ref<SlotStatus | null>(null), latest = ref<SlotRound | null>(null)
const selected = ref<SlotTier['id']>('free')
const loading = ref(false), spinning = ref(false), settling = ref(false)
const error = ref(''), settleError = ref(''), batchLeft = ref(0)
// Double flow: `doubling` drives the in-dialog flip; `doubleResult` keeps the outcome on screen until dismissed.
const doubling = ref(false), doubleResult = ref<SlotDoubleResult | null>(null)
const DOUBLE_FLIP_MS = 480
let flipTimer: ReturnType<typeof setTimeout> | undefined
const clock = ref(Date.now()), offset = ref(0)
type SavedSpin = { tier: SlotTier['id']; key: string }
const unresolved = ref<SavedSpin | null>(null)
const storageKey = () => `slots-round-${auth.user?.id ?? 'current'}`
let timer: ReturnType<typeof setInterval> | undefined
let active = true
const current = computed(() => status.value?.tiers.find(tier => tier.id === selected.value))
const firstFree = computed(() => current.value?.id === 'free' && current.value.remaining === current.value.daily_limit)
const displayedOutcomes = computed<SlotPlayerOutcome[]>(() => {
  const tier = current.value
  if (!tier) return []
  if (!firstFree.value) return tier.outcomes
  return [
    { id: 'guaranteed', kind: 'win', reward: tier.first_reward },
    ...tier.outcomes.filter(outcome => outcome.kind !== 'miss' && outcome.kind !== 'bomb')
  ]
})
const maxLoss = computed(() => {
  const tier = current.value
  if (!tier || firstFree.value) return 0
  return tier.cost + tier.max_bomb
})
const pending = computed(() => status.value?.pending ?? null)
const seconds = computed(() => pending.value ? Math.max(0, Math.ceil((Date.parse(pending.value.expires_at) - clock.value - offset.value) / 1000)) : 0)
const locked = computed(() => spinning.value || settling.value || doubling.value || !!doubleResult.value || !!pending.value || batchLeft.value > 0 || !!unresolved.value)
const canPlay = computed(() => !loading.value && !spinning.value && !settling.value && !doubling.value && !doubleResult.value && !pending.value && !batchLeft.value && (unresolved.value || (status.value?.enabled && current.value && current.value.remaining > 0 && status.value.balance >= current.value.cost)))
const money = (v: number) => new Intl.NumberFormat(locale.value, { style: 'currency', currency: 'USD', maximumFractionDigits: 4 }).format(v)
const signed = (v: number) => `${v >= 0 ? '+' : '−'}${money(Math.abs(v))}`
const percent = (v: number) => new Intl.NumberFormat(locale.value, { maximumFractionDigits: 2 }).format(v)
const dateTime = (v: string) => new Intl.DateTimeFormat(locale.value, { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', timeZone: 'Asia/Shanghai' }).format(new Date(v))
const net = (r: SlotRound) => -r.cost + r.principal - r.bomb + r.awarded
// Prize-pool and history rows reuse the exact reel emblems; the first-play guarantee shows the small-prize coin.
const outcomeSymbol = (id: string): SlotSymbolId => id === 'guaranteed' ? 'small' : (SLOT_SYMBOL_IDS as readonly string[]).includes(id) ? id as SlotSymbolId : 'miss'
const outcomeRewardClass = (o: SlotPlayerOutcome) => o.kind === 'bomb' ? 'text-amber-600 dark:text-amber-400' : o.kind === 'refund' ? 'text-indigo-600 dark:text-indigo-400' : o.kind === 'miss' ? 'text-gray-500 dark:text-dark-400' : 'text-primary-600 dark:text-primary-400'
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
  batchLeft.value = unresolved.value ? 1 : Math.min(count, current.value?.remaining ?? 0)
  void nextRound()
}
async function nextRound() {
  if (!active || batchLeft.value <= 0 || pending.value || spinning.value) return
  slotAudio.unlock()
  spinning.value = true; error.value = ''; batchLeft.value--
  cabinetRef.value?.startSpin()
  const request: SavedSpin = unresolved.value ?? { tier: selected.value, key: crypto.randomUUID() }
  remember(request)
  let refreshed = true
  try {
    const r = await slotsAPI.spin(request.tier, request.key)
    remember(null)
    await cabinetRef.value?.landOnOutcome(r.outcome, {
      reward: r.reward,
      bomb: r.bomb,
      streakBonus: r.streak_bonus
    })
    if (!active) return
    latest.value = r
    if (status.value) { status.value.balance = r.balance_after; status.value.pending = r.status === 'pending' ? r : null }
    refreshed = await load()
    if (refreshed) await refreshBalance()
    else batchLeft.value = 0
  } catch (e) {
    cabinetRef.value?.abortSpin()
    error.value = extractApiErrorMessage(e, t('slots.actionFailed'))
    batchLeft.value = 0
    if (isAxiosError(e) && e.response && e.response.status >= 400 && e.response.status < 500) remember(null)
    // Keep the request ID until the server confirms the result, even after a lost response.
    await load()
    refreshed = false
  } finally { spinning.value = false }
  if (active && refreshed && !pending.value && !unresolved.value && batchLeft.value > 0) await nextRound()
}
function prefersReducedMotion() {
  try { return Boolean(window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) } catch { return false }
}
// A short, fixed beat so the flip reads clearly even when the server answers instantly.
function flipBeat() {
  const ms = prefersReducedMotion() ? 0 : DOUBLE_FLIP_MS
  if (!ms) return Promise.resolve()
  return new Promise<void>(resolve => { flipTimer = setTimeout(() => { flipTimer = undefined; resolve() }, ms) })
}
async function settle(action: 'collect' | 'double', continueBatch = true) {
  if (!pending.value || settling.value || doubling.value) return false
  const round = pending.value
  const originalTotal = round.reward + round.streak_bonus
  settling.value = true; settleError.value = ''
  if (action === 'double') { doubling.value = true; slotAudio.unlock(); slotAudio.playSpinStart() }
  let refreshed = true
  try {
    const [r] = await Promise.all([slotsAPI.settle(round.id, action), action === 'double' ? flipBeat() : Promise.resolve()])
    if (!active) return false
    latest.value = r
    if (r.status === 'doubled' || r.status === 'double_lost') {
      // Show the result inside the dialog before the pending reward disappears, so the modal never flickers closed.
      doubleResult.value = { round: r, originalTotal }
      if (r.status === 'doubled') { slotAudio.playWin('large'); app.showSuccess(t('slots.doubled', { amount: money(r.awarded) })) }
      else { slotAudio.playNearMiss(); app.showWarning(t('slots.doubleLost')) }
    } else {
      // Collected, or the server auto-collected an expired reward: no fake double result.
      app.showSuccess(t('slots.collected', { amount: money(r.awarded) }))
    }
    doubling.value = false
    if (status.value) { status.value.pending = null; status.value.balance = r.balance_after }
    refreshed = await load()
    if (refreshed) await refreshBalance()
    else batchLeft.value = 0
  } catch (e) {
    settleError.value = extractApiErrorMessage(e, t('slots.actionFailed')); batchLeft.value = 0
    return false
  } finally { settling.value = false; doubling.value = false }
  // While a double result is on screen the batch waits for dismissDoubleResult().
  if (continueBatch && active && refreshed && !doubleResult.value && !pending.value && batchLeft.value > 0) await nextRound()
  return true
}
function dismissDoubleResult() {
  if (!doubleResult.value) return
  doubleResult.value = null
  // If the post-settle refresh is still running, settle() resumes the batch when it finishes.
  if (!settling.value && active && batchLeft.value > 0 && !pending.value) void nextRound()
}
function focus() { if (!spinning.value && !settling.value) void load() }
onMounted(async () => {
  try { const saved = sessionStorage.getItem(storageKey()); if (saved) { const v = JSON.parse(saved); if (['free', 'normal', 'premium'].includes(v?.tier) && typeof v?.key === 'string') { unresolved.value = { tier: v.tier, key: v.key }; selected.value = v.tier } } } catch { /* A corrupted or unavailable browser store does not affect server records. */ }
  await load()
  timer = setInterval(() => { clock.value = Date.now(); if (pending.value && seconds.value <= 0 && !settling.value && !settleError.value) void settle('collect') }, 1000)
  window.addEventListener('focus', focus)
})
onBeforeRouteLeave(async () => {
  batchLeft.value = 0
  if (spinning.value || settling.value || doubling.value) return false
  if (doubleResult.value) { doubleResult.value = null; return true }
  if (pending.value) return await settle('collect', false)
  return true
})
onUnmounted(() => { active = false; clearInterval(timer); if (flipTimer) clearTimeout(flipTimer); window.removeEventListener('focus', focus) })
</script>
