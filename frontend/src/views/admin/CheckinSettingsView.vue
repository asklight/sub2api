<template>
  <AppLayout>
    <div class="mb-5 flex w-fit gap-1 rounded-xl bg-gray-100 p-1 dark:bg-dark-800">
      <button v-for="item in tabs" :key="item" type="button" class="rounded-lg px-4 py-2 text-sm font-medium transition-colors"
        :class="tab === item ? 'bg-white text-primary-700 shadow-sm dark:bg-dark-700 dark:text-primary-300' : 'text-gray-500 hover:text-gray-900 dark:text-dark-300 dark:hover:text-white'"
        :aria-pressed="tab === item" @click="tab = item">{{ t('checkin.admin.' + item) }}</button>
    </div>
    <CheckinOverviewPanel v-show="tab === 'overview'" />
    <div v-show="tab === 'settings'" class="card max-w-3xl p-6">
      <p v-if="loading" role="status" class="text-sm text-gray-500">{{ t('checkin.loading') }}</p>
      <p v-if="error" role="alert" class="mb-4 text-sm text-red-600">{{ error }} <button v-if="!config" class="btn btn-secondary btn-sm" @click="load">{{ t('checkin.retry') }}</button></p>
      <form v-if="config" class="space-y-6" @submit.prevent="save">
        <label class="flex items-center justify-between gap-4 font-medium">{{ t('checkin.enableNormal') }}<Toggle v-model="config.enabled" /></label>
        <div class="grid gap-4 sm:grid-cols-2"><label v-for="field in rewardFields" :key="field.key" class="block text-sm text-gray-600 dark:text-dark-300">{{ t(field.label) }}<input v-model.number="config[field.key]" type="number" min="0" max="100" step="0.01" required class="input mt-2 w-full" /></label></div>
        <div class="border-t border-gray-100 pt-6 dark:border-dark-700"><label class="flex items-center justify-between gap-4 font-medium">{{ t('checkin.enableLuck') }}<Toggle v-model="config.luck_enabled" /></label></div>
        <div class="grid gap-4 sm:grid-cols-2"><label v-for="field in multiplierFields" :key="field.key" class="block text-sm text-gray-600 dark:text-dark-300">{{ t(field.label) }}<input v-model.number="config[field.key]" type="number" min="0" max="10" step="0.01" required class="input mt-2 w-full" /></label></div>
        <p class="text-sm text-gray-500 dark:text-dark-400">{{ t('checkin.luckHint') }}</p>
        <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('checkin.configHint') }}</p>
        <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('checkin.reset') }}</p>
        <button type="submit" class="btn btn-primary" :disabled="saving">{{ saving ? t('checkin.loading') : t('checkin.save') }}</button>
      </form>
    </div>
  </AppLayout>
</template>
<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Toggle from '@/components/common/Toggle.vue'
import CheckinOverviewPanel from './CheckinOverviewPanel.vue'
import { checkinAPI, type CheckinConfig } from '@/api/checkin'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
const { t } = useI18n(), app = useAppStore()
const tabs = ['overview', 'settings'] as const
const tab = ref<(typeof tabs)[number]>('overview')
const config = ref<CheckinConfig | null>(null), loading = ref(true), saving = ref(false), error = ref('')
const rewardFields = [{ key: 'min_reward', label: 'checkin.minReward' }, { key: 'max_reward', label: 'checkin.maxReward' }] as const
const multiplierFields = [{ key: 'min_multiplier', label: 'checkin.minMultiplier' }, { key: 'max_multiplier', label: 'checkin.maxMultiplier' }] as const
async function load() { loading.value = true; error.value = ''; try { config.value = await checkinAPI.config() } catch (e) { error.value = extractApiErrorMessage(e, t('checkin.loadFailed')) } finally { loading.value = false } }
async function save() {
  if (!config.value || saving.value) return
  const c = config.value, values = [c.min_reward, c.max_reward, c.min_multiplier, c.max_multiplier]
  if (values.some(v => !Number.isFinite(v) || v < 0 || Math.abs(v * 100 - Math.round(v * 100)) > 0.000001) || c.max_reward > 100 || c.max_multiplier > 10 || c.min_reward > c.max_reward || c.min_multiplier > c.max_multiplier) { error.value = t('checkin.invalidConfig'); return }
  saving.value = true; error.value = ''
  try { config.value = await checkinAPI.saveConfig(c); app.showSuccess(t('checkin.saved')) } catch (e) { error.value = extractApiErrorMessage(e, t('checkin.saveFailed')) } finally { saving.value = false }
}
onMounted(load)
</script>
