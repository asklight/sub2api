<template>
  <AppLayout>
    <div class="max-w-5xl space-y-6">
      <div v-if="error" role="alert" class="card flex flex-wrap items-center justify-between gap-3 p-5 text-red-600"><p>{{ error }}</p><button class="btn btn-secondary btn-sm" :disabled="loading" @click="load">{{ t('slots.retry') }}</button></div>
      <p v-if="loading && !config" role="status" class="text-sm text-gray-500">{{ t('slots.loading') }}</p>
      <div v-if="stats" class="card p-5 sm:p-6">
        <div class="mb-5 flex items-center justify-between gap-3"><h2 class="font-semibold text-gray-900 dark:text-white">{{ t('slots.stats') }} <span class="ml-2 text-xs font-normal text-gray-400">{{ stats.today }} · UTC+8</span></h2><button class="btn btn-secondary btn-sm" :disabled="loading" @click="load">{{ t('slots.refresh') }}</button></div>
        <dl class="grid grid-cols-2 gap-5 sm:grid-cols-3 lg:grid-cols-5"><div v-for="item in statFields" :key="item.key"><dt class="text-xs text-gray-500 dark:text-dark-400">{{ t(`slots.${item.label}`) }}</dt><dd class="mt-2 text-lg font-semibold text-gray-900 dark:text-white">{{ item.key === 'rounds' || item.key === 'players' ? stats[item.key] : money(stats[item.key]) }}</dd></div></dl>
      </div>
      <form v-if="config" class="space-y-6" @submit.prevent="save">
        <div class="card space-y-4 p-5 sm:p-6"><label class="flex items-center justify-between gap-4 font-medium">{{ t('slots.enable') }}<Toggle v-model="config.enabled" :disabled="saving" /></label><p class="text-sm leading-relaxed text-gray-500 dark:text-dark-400">{{ t('slots.configHint') }}</p></div>
        <div v-for="tier in config.tiers" :key="tier.id" class="card space-y-5 p-5 sm:p-6">
          <h2 class="font-semibold text-gray-900 dark:text-white">{{ t(`slots.${tier.id}`) }}</h2>
          <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            <label class="text-sm text-gray-600 dark:text-dark-300">{{ t('slots.dailyLimit') }}<input v-model.number="tier.daily_limit" type="number" min="1" max="100" step="1" required :disabled="saving" class="input mt-2 w-full" /></label>
            <label v-if="tier.id !== 'free'" class="text-sm text-gray-600 dark:text-dark-300">{{ t('slots.entryFee') }}<input v-model.number="tier.cost" type="number" min="0.01" max="10000" step="0.01" required :disabled="saving" class="input mt-2 w-full" /></label>
            <label class="text-sm text-gray-600 dark:text-dark-300">{{ t('slots.bombRate') }}<input :value="rate(tier.bomb_rate)" type="number" min="0" max="100" step="0.01" required :disabled="saving" class="input mt-2 w-full" @input="tier.bomb_rate = inputNumber($event) / 100" /></label>
            <label v-for="field in moneyFields" :key="field.key" class="text-sm text-gray-600 dark:text-dark-300">{{ t(`slots.${field.label}`) }}<input v-model.number="tier[field.key]" type="number" min="0" max="10000" step="0.01" required :disabled="saving" class="input mt-2 w-full" /></label>
            <label v-if="tier.id === 'free'" class="text-sm text-gray-600 dark:text-dark-300">{{ t('slots.firstReward') }}<input v-model.number="tier.first_reward" type="number" min="0.01" max="10000" step="0.01" required :disabled="saving" class="input mt-2 w-full" /></label>
          </div>
          <div class="grid gap-4 sm:grid-cols-3"><label v-for="(_, i) in tier.streak_bonuses" :key="i" class="text-sm text-gray-600 dark:text-dark-300">{{ t('slots.streakBonus', { count: [3,5,7][i], amount: '' }) }}<input v-model.number="tier.streak_bonuses[i]" type="number" min="0" max="10000" step="0.01" required :disabled="saving" class="input mt-2 w-full" /></label></div>
          <div class="overflow-x-auto"><table class="w-full text-left text-sm"><thead class="text-xs text-gray-500"><tr><th class="px-2 py-3">{{ t('slots.outcome') }}</th><th class="px-2 py-3">{{ t('slots.probabilityInput') }}</th><th class="px-2 py-3">{{ t('slots.rewardInput') }}</th></tr></thead><tbody><tr v-for="outcome in tier.outcomes" :key="outcome.id" class="border-t border-gray-100 dark:border-dark-700"><td class="px-2 py-3">{{ t(`slots.${outcome.id}`) }}</td><td class="px-2 py-3"><input :value="outcome.probability / 100" :aria-label="`${t(`slots.${outcome.id}`)} ${t('slots.probabilityInput')}`" type="number" min="0" max="100" step="0.01" required :disabled="saving" class="input w-full min-w-24" @input="outcome.probability = Math.round(inputNumber($event) * 100)" /></td><td class="px-2 py-3"><input v-if="outcome.kind === 'win'" v-model.number="outcome.reward" :aria-label="`${t(`slots.${outcome.id}`)} ${t('slots.rewardInput')}`" type="number" min="0.01" max="10000" step="0.01" required :disabled="saving" class="input w-full min-w-24" /><span v-else class="text-xs text-gray-400">{{ outcome.kind === 'bomb' ? t('slots.bombPrize') : outcome.kind === 'refund' ? t('slots.refundPrize') : '—' }}</span></td></tr></tbody></table></div>
          <p class="text-sm font-medium" :class="total(tier) === 10000 ? 'text-primary-600 dark:text-primary-400' : 'text-red-600'">{{ t('slots.totalProbability', { value: (total(tier) / 100).toFixed(2) }) }}</p>
        </div>
        <p class="text-xs leading-relaxed text-gray-500 dark:text-dark-400">{{ t('slots.resetRule') }} {{ t('slots.streakRule') }}</p>
        <button type="submit" class="btn btn-primary" :disabled="saving">{{ saving ? t('slots.loading') : t('slots.save') }}</button>
      </form>
    </div>
  </AppLayout>
</template>
<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Toggle from '@/components/common/Toggle.vue'
import { slotsAPI, type SlotConfig, type SlotStats, type SlotTier } from '@/api/slots'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t, locale } = useI18n(), app = useAppStore()
const config = ref<SlotConfig | null>(null), stats = ref<SlotStats | null>(null)
const loading = ref(false), saving = ref(false), error = ref('')
const moneyFields = [{ key: 'bomb_cap', label: 'bombCap' }, { key: 'bomb_daily_cap', label: 'bombDailyCap' }] as const
const statFields = [
  { key: 'rounds', label: 'rounds' }, { key: 'players', label: 'players' }, { key: 'free_awarded', label: 'freeAwarded' },
  { key: 'paid_cost', label: 'paidCost' }, { key: 'principal_returned', label: 'principalReturned' }, { key: 'paid_awarded', label: 'paidAwarded' },
  { key: 'bomb_deducted', label: 'bombDeducted' }, { key: 'streak_awarded', label: 'streakAwarded' }, { key: 'pending_rewards', label: 'pendingRewards' }
] as const
const money = (v: number) => new Intl.NumberFormat(locale.value, { style: 'currency', currency: 'USD', maximumFractionDigits: 4 }).format(v)
const inputNumber = (event: Event) => Number((event.target as HTMLInputElement).value)
const rate = (v: number) => Number((v * 100).toFixed(4))
const total = (tier: SlotTier) => tier.outcomes.reduce((sum, o) => sum + o.probability, 0)
const validMoney = (v: number) => Number.isFinite(v) && v >= 0 && v <= 10000 && Math.abs(v * 100 - Math.round(v * 100)) < 0.000001
async function load() {
  if (saving.value) return
  loading.value = true; error.value = ''
  try { const [c, s] = await Promise.all([slotsAPI.config(), slotsAPI.stats()]); config.value = c; stats.value = s }
  catch (e) { error.value = extractApiErrorMessage(e, t('slots.loadFailed')) }
  finally { loading.value = false }
}
async function save() {
  if (!config.value || saving.value) return
  if (config.value.tiers.some(tier => !Number.isInteger(tier.daily_limit) || tier.daily_limit < 1 || tier.daily_limit > 100 || !Number.isFinite(tier.bomb_rate) || tier.bomb_rate < 0 || tier.bomb_rate > 1 || ![tier.cost, tier.bomb_cap, tier.bomb_daily_cap, tier.first_reward, ...tier.streak_bonuses, ...tier.outcomes.map(o => o.reward)].every(validMoney) || total(tier) !== 10000 || tier.outcomes.some(o => !Number.isInteger(o.probability) || o.probability < 0 || o.probability > 10000))) { error.value = t('slots.invalidConfig'); return }
  saving.value = true; error.value = ''
  try { config.value = await slotsAPI.saveConfig(config.value); app.showSuccess(t('slots.saved')) }
  catch (e) { error.value = extractApiErrorMessage(e, t('slots.saveFailed')) }
  finally { saving.value = false }
}
onMounted(load)
</script>
