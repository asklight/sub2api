<template>
  <AppLayout>
    <div class="space-y-6">
      <div v-if="error" role="alert" class="card flex flex-wrap items-center justify-between gap-3 p-5 text-red-600 dark:text-red-400">
        <p>{{ error }}</p><button class="btn btn-secondary btn-sm" :disabled="loading" @click="load">{{ t('checkin.retry') }}</button>
      </div>
      <div v-if="loading && !status" role="status" class="py-12 text-center text-gray-500">{{ t('checkin.loading') }}</div>
      <template v-if="status">
        <div class="grid gap-4 sm:grid-cols-3">
          <div class="card p-5"><p class="text-sm text-gray-500 dark:text-dark-400">{{ t('checkin.balance') }}</p><p class="mt-2 text-2xl font-semibold text-primary-600 dark:text-primary-400">{{ money(status.balance) }}</p></div>
          <div class="card p-5"><p class="text-sm text-gray-500 dark:text-dark-400">{{ t('checkin.streak') }}</p><p class="mt-2 text-2xl font-semibold text-gray-900 dark:text-white">{{ t('checkin.days', { count: status.streak_days }) }}</p></div>
          <div class="card p-5"><p class="text-sm text-gray-500 dark:text-dark-400">{{ t('checkin.concurrency') }}</p><p class="mt-2 text-2xl font-semibold text-gray-900 dark:text-white">{{ status.concurrency }}</p></div>
        </div>
        <div class="card p-6">
          <div class="flex flex-col justify-between gap-5 sm:flex-row sm:items-center">
            <div class="space-y-2">
              <h2 class="text-lg font-semibold text-gray-900 dark:text-white">{{ t('checkin.daily') }}</h2>
              <p v-if="status.enabled" class="text-sm text-gray-500 dark:text-dark-400">{{ t('checkin.rewardRange', { min: money(status.min_reward), max: money(status.max_reward) }) }}</p>
              <p v-if="status.luck_enabled" class="text-sm text-gray-500 dark:text-dark-400">{{ t('checkin.multiplierRange', { min: status.min_multiplier, max: status.max_multiplier }) }}</p>
            </div>
            <div class="flex flex-wrap gap-3">
              <span v-if="status.today_record" class="rounded-lg bg-primary-50 px-4 py-2 text-sm font-medium text-primary-700 dark:bg-primary-900/20 dark:text-primary-300">{{ t('checkin.checked') }}</span>
              <template v-else-if="status.can_checkin">
                <button v-if="status.enabled" class="btn btn-primary" :disabled="busy || loading" @click="open('normal')">{{ t('checkin.normal') }}</button>
                <button v-if="status.luck_enabled" class="btn btn-secondary" :disabled="busy || loading || status.balance < 0.01" @click="open('luck')">{{ t('checkin.luck') }}</button>
              </template>
              <span v-else class="text-sm text-gray-500">{{ t('checkin.disabled') }}</span>
            </div>
          </div>
          <p class="mt-5 border-t border-gray-100 pt-4 text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">{{ t('checkin.reset') }}</p>
        </div>
        <div class="grid gap-6 lg:grid-cols-3">
          <div class="card p-5 sm:p-6 lg:col-span-2">
            <h2 class="mb-5 font-semibold text-gray-900 dark:text-white">{{ t('checkin.calendar') }}</h2>
            <div class="grid grid-cols-7 gap-1.5 sm:gap-2">
              <div v-for="i in 7" :key="`weekday-${i}`" class="pb-2 text-center text-xs text-gray-500">{{ t(`checkin.weekdays.d${i}`) }}</div>
              <div v-for="day in calendar" :key="day.date" :title="day.date" :aria-current="day.today ? 'date' : undefined" class="flex min-h-14 flex-col items-center justify-center rounded-lg border p-1 text-xs sm:min-h-16 sm:text-sm" :class="day.record ? 'border-primary-200 bg-primary-50 text-primary-800 dark:border-primary-800 dark:bg-primary-900/20 dark:text-primary-200' : day.today ? 'border-primary-500 text-primary-700 dark:text-primary-300' : 'border-gray-100 text-gray-500 dark:border-dark-700 dark:text-dark-400'">
                <span>{{ day.label }}</span><span v-if="day.record" class="mt-1 text-[10px] sm:text-xs">{{ signedMoney(day.record.reward_amount) }}</span>
              </div>
            </div>
          </div>
          <div class="card p-6">
            <h2 class="mb-5 font-semibold text-gray-900 dark:text-white">{{ t('checkin.today') }}</h2>
            <template v-if="status.today_record">
              <p class="text-3xl font-semibold" :class="status.today_record.reward_amount < 0 ? 'text-amber-600' : 'text-primary-600 dark:text-primary-400'">{{ signedMoney(status.today_record.reward_amount) }}</p>
              <p class="mt-3 text-sm text-gray-500">{{ t(`checkin.${status.today_record.checkin_type}`) }}</p>
              <p v-if="status.today_record.checkin_type === 'luck'" class="mt-2 text-sm text-gray-500">{{ t('checkin.multiplier') }} {{ status.today_record.multiplier }}x</p>
              <p class="mt-4 text-xs text-gray-400">{{ status.today }}</p>
            </template>
            <p v-else class="text-sm text-gray-500 dark:text-dark-400">{{ t('checkin.noToday') }}</p>
          </div>
        </div>
        <div class="card overflow-hidden">
          <h2 class="p-6 font-semibold text-gray-900 dark:text-white">{{ t('checkin.history') }}</h2>
          <p v-if="!records.length" class="px-6 pb-6 text-sm text-gray-500">{{ t('checkin.empty') }}</p>
          <div v-else class="overflow-x-auto"><table class="w-full text-sm">
            <thead class="bg-gray-50 text-left text-gray-500 dark:bg-dark-800"><tr><th class="px-6 py-3">{{ t('checkin.date') }}</th><th class="px-6 py-3">{{ t('checkin.mode') }}</th><th class="px-6 py-3 text-right">{{ t('checkin.reward') }}</th><th class="px-6 py-3 text-right">{{ t('checkin.streak') }}</th></tr></thead>
            <tbody><tr v-for="record in [...records].reverse()" :key="record.date" class="border-t border-gray-100 dark:border-dark-700"><td class="px-6 py-3">{{ record.date }}</td><td class="px-6 py-3">{{ t(`checkin.${record.checkin_type}`) }}</td><td class="px-6 py-3 text-right">{{ signedMoney(record.reward_amount) }}</td><td class="px-6 py-3 text-right">{{ t('checkin.days', { count: record.streak_days }) }}</td></tr></tbody>
          </table></div>
        </div>
      </template>
    </div>
    <BaseDialog :show="dialog !== null" :title="t(dialog === 'luck' ? 'checkin.confirmLuck' : 'checkin.confirmNormal')" :close-on-escape="!busy" :show-close-button="!busy" @close="close">
      <div v-if="status" class="space-y-4">
        <template v-if="dialog === 'luck'">
          <p class="text-sm text-gray-600 dark:text-dark-300">{{ t('checkin.luckHint') }}</p>
          <label class="block text-sm font-medium">{{ t('checkin.bet') }}<input v-model.number="bet" type="number" min="0.01" :max="Math.floor(status.balance * 100) / 100" step="0.01" class="input mt-2 w-full" :disabled="busy" /></label>
          <button class="btn btn-secondary btn-sm" :disabled="busy" @click="bet = Math.floor(status.balance * 100) / 100">{{ t('checkin.all') }}</button>
          <p class="rounded-lg bg-amber-50 p-4 text-sm text-amber-800 dark:bg-amber-900/20 dark:text-amber-300">{{ t('checkin.luckRisk', { loss: money(Math.max(0, numericBet * (1 - status.min_multiplier))), gain: money(Math.max(0, numericBet * (status.max_multiplier - 1))) }) }}</p>
        </template>
        <p v-else class="text-sm text-gray-600 dark:text-dark-300">{{ t('checkin.normalHint', { min: money(status.min_reward), max: money(status.max_reward) }) }}</p>
        <p v-if="actionError" role="alert" class="text-sm text-red-600">{{ actionError }}</p>
      </div>
      <template #footer><button class="btn btn-secondary" :disabled="busy" @click="close">{{ t('checkin.cancel') }}</button><button class="btn btn-primary" :disabled="busy || (dialog === 'luck' && !validBet)" @click="claim">{{ busy ? t('checkin.loading') : t('checkin.confirm') }}</button></template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { checkinAPI, type CheckinStatus, type CheckinRecord } from '@/api/checkin'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t, locale } = useI18n()
const app = useAppStore()
const auth = useAuthStore()
const status = ref<CheckinStatus | null>(null)
const records = ref<CheckinRecord[]>([])
const loading = ref(false), busy = ref(false), error = ref(''), actionError = ref('')
const dialog = ref<'normal' | 'luck' | null>(null)
const bet = ref<number | string>(0.01)
const numericBet = computed(() => Number(bet.value) || 0)
const validBet = computed(() => Number.isFinite(numericBet.value) && numericBet.value >= 0.01 && numericBet.value <= (status.value?.balance || 0) && Math.abs(numericBet.value * 100 - Math.round(numericBet.value * 100)) < 0.000001)
const money = (value: number) => new Intl.NumberFormat(locale.value, { style: 'currency', currency: 'USD', minimumFractionDigits: 2, maximumFractionDigits: 4 }).format(value)
const signedMoney = (value: number) => `${value >= 0 ? '+' : '−'}${money(Math.abs(value))}`
const calendar = computed(() => {
  if (!status.value) return []
  const end = new Date(`${status.value.today}T00:00:00Z`)
  end.setUTCDate(end.getUTCDate() + (7 - end.getUTCDay()) % 7)
  const byDate = new Map(records.value.map(r => [r.date, r]))
  return Array.from({ length: 42 }, (_, i) => {
    const d = new Date(end); d.setUTCDate(d.getUTCDate() - 41 + i)
    const date = d.toISOString().slice(0, 10)
    return { date, label: d.getUTCDate() === 1 ? `${d.getUTCMonth() + 1}/1` : String(d.getUTCDate()), today: date === status.value?.today, record: byDate.get(date) }
  })
})
async function load() {
  loading.value = true; error.value = ''
  try { const [s, c] = await Promise.all([checkinAPI.status(), checkinAPI.calendar()]); status.value = s; records.value = c.records }
  catch (e) { error.value = extractApiErrorMessage(e, t('checkin.loadFailed')) }
  finally { loading.value = false }
}
function open(mode: 'normal' | 'luck') { dialog.value = mode; actionError.value = ''; bet.value = 0.01 }
function close() { if (!busy.value) dialog.value = null }
async function claim() {
  const mode = dialog.value
  if (!mode || busy.value) return
  if (mode === 'luck' && !validBet.value) { actionError.value = t('checkin.invalidBet'); return }
  busy.value = true; actionError.value = ''
  try {
    const r = await checkinAPI.claim(mode, numericBet.value)
    dialog.value = null
    if (status.value) { status.value.can_checkin = false; status.value.today_record = r; status.value.balance = r.balance_after; status.value.streak_days = r.streak_days }
    app.showSuccess(t('checkin.success', { amount: signedMoney(r.reward_amount) }))
    await load()
    try { await auth.refreshUser() } catch { app.showWarning(t('checkin.refreshFailed')) }
  } catch (e) { actionError.value = extractApiErrorMessage(e, t('checkin.actionFailed')); await load() }
  finally { busy.value = false }
}
onMounted(load)
</script>
