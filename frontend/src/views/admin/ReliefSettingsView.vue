<template>
  <AppLayout>
    <div class="max-w-6xl space-y-5">
      <div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-end">
        <div class="min-w-0 md:hidden">
          <h1 class="text-xl font-semibold text-gray-900 dark:text-white sm:text-2xl">{{ t('relief.adminTitle') }}</h1>
          <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">{{ t('relief.adminDescription') }}</p>
        </div>
        <button type="button" class="btn btn-secondary btn-sm shrink-0" :disabled="loading" @click="loadList(false)">
          {{ t('relief.admin.refreshList') }}
        </button>
      </div>

      <div v-if="error" role="alert" class="card flex flex-col gap-3 p-4 text-sm text-red-600 dark:text-red-400 sm:flex-row sm:items-center sm:justify-between">
        <p>{{ error }}</p>
        <button type="button" class="btn btn-secondary btn-sm shrink-0" :disabled="loading" @click="loadList(false)">{{ t('relief.retry') }}</button>
      </div>

      <p v-if="loading && !form" role="status" class="py-12 text-center text-sm text-gray-500 dark:text-dark-400">{{ t('relief.loading') }}</p>

      <template v-if="form">
        <section class="card space-y-4 p-4 sm:p-6">
          <div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
            <div class="flex items-start gap-3">
              <Toggle v-model="form.enabled" :disabled="saving" :aria-label="t('relief.admin.enable')" />
              <div>
                <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('relief.admin.enable') }}</h2>
                <p class="mt-0.5 text-xs leading-relaxed text-gray-500 dark:text-dark-400">{{ t('relief.admin.enableHint') }}</p>
              </div>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <button v-if="hasUnsavedChanges" type="button" class="btn btn-secondary btn-sm" :disabled="saving" @click="discardChanges">
                {{ t('relief.admin.unsavedDiscard') }}
              </button>
              <button type="button" class="btn btn-primary btn-sm" :disabled="saving" @click="saveSettings">
                {{ saving ? t('relief.admin.saving') : t('relief.admin.save') }}
              </button>
            </div>
          </div>

          <div v-if="hasUnsavedChanges" class="rounded-lg bg-amber-50 px-3 py-2 text-xs text-amber-800 dark:bg-amber-900/20 dark:text-amber-200">
            {{ t('relief.admin.unsaved') }}
          </div>

          <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            <div v-for="field in fields" :key="field.key" class="min-w-0">
              <label :for="`relief-${field.key}`" class="text-sm font-medium text-gray-800 dark:text-dark-200">{{ field.label }}</label>
              <div class="relative mt-1.5">
                <span v-if="field.prefix" class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3 text-sm text-gray-400">{{ field.prefix }}</span>
                <input
                  :id="`relief-${field.key}`"
                  :name="field.key"
                  :value="field.value"
                  @input="setField(field.key, ($event.target as HTMLInputElement).value)"
                  type="text"
                  inputmode="decimal"
                  autocomplete="off"
                  class="input text-base tabular-nums sm:text-sm"
                  :class="{ '!pl-7': field.prefix }"
                  :disabled="saving"
                  :aria-invalid="!!fieldErrors[field.key]"
                />
                <span v-if="field.suffix" class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-3 text-xs text-gray-400">{{ field.suffix }}</span>
              </div>
              <p v-if="fieldErrors[field.key]" class="mt-1 text-xs leading-relaxed text-red-600 dark:text-red-400">{{ fieldErrors[field.key] }}</p>
            </div>
          </div>

          <div class="rounded-xl border border-gray-100 bg-gray-50 p-3 dark:border-dark-700 dark:bg-dark-800 sm:p-4">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('relief.admin.previewTitle') }}</h3>
              <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('relief.admin.intervalRange') }}</span>
            </div>
            <dl class="mt-3 grid gap-3 text-sm sm:grid-cols-2 lg:grid-cols-4">
              <div class="rounded-lg bg-white px-3 py-2.5 dark:bg-dark-900">
                <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('relief.admin.previewPrincipal') }}</dt>
                <dd class="mt-1 font-semibold tabular-nums text-gray-900 dark:text-white">{{ previewPrincipal }}</dd>
              </div>
              <div class="rounded-lg bg-white px-3 py-2.5 dark:bg-dark-900">
                <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('relief.admin.previewInterest') }}</dt>
                <dd class="mt-1 font-semibold tabular-nums text-gray-900 dark:text-white">{{ previewInterest }}</dd>
              </div>
              <div class="rounded-lg bg-white px-3 py-2.5 dark:bg-dark-900">
                <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('relief.admin.previewTotal') }}</dt>
                <dd class="mt-1 font-semibold tabular-nums text-primary-600 dark:text-primary-400">{{ previewTotal }}</dd>
              </div>
              <div class="rounded-lg bg-white px-3 py-2.5 dark:bg-dark-900">
                <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('relief.admin.previewRate') }}</dt>
                <dd class="mt-1 font-semibold tabular-nums text-gray-900 dark:text-white">{{ previewRate }}</dd>
              </div>
            </dl>
          </div>

          <p class="text-xs leading-relaxed text-gray-500 dark:text-dark-400">{{ t('relief.admin.settingsHint') }}</p>
          <p v-if="saveMessage" role="status" class="rounded-lg bg-emerald-50 px-3 py-2 text-sm text-emerald-700 dark:bg-emerald-900/20 dark:text-emerald-300">{{ saveMessage }}</p>
          <p v-if="saveError" role="alert" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700 dark:bg-red-900/20 dark:text-red-300">{{ saveError }}</p>
        </section>

        <section v-if="stats" class="card p-4 sm:p-6">
          <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('relief.admin.statsTitle') }}</h2>
          <dl class="mt-3 grid grid-cols-2 gap-2 sm:gap-3 lg:grid-cols-4">
            <div class="rounded-xl border border-gray-100 p-3 dark:border-dark-700">
              <dt class="text-xs leading-tight text-gray-500 dark:text-dark-400">{{ t('relief.admin.activeCount') }}</dt>
              <dd class="mt-1 text-lg font-semibold tabular-nums text-gray-900 dark:text-white sm:text-2xl">{{ stats.active_count }}</dd>
            </div>
            <div class="rounded-xl border border-gray-100 p-3.5 dark:border-dark-700">
              <dt class="text-xs leading-tight text-gray-500 dark:text-dark-400">{{ t('relief.admin.overdueCount') }}</dt>
              <dd class="mt-1 text-lg font-semibold tabular-nums sm:text-2xl" :class="stats.overdue_count ? 'text-red-600 dark:text-red-400' : 'text-gray-900 dark:text-white'">{{ stats.overdue_count }}</dd>
            </div>
            <div class="rounded-xl border border-gray-100 p-3.5 dark:border-dark-700">
              <dt class="text-xs leading-tight text-gray-500 dark:text-dark-400">{{ t('relief.admin.issued') }}</dt>
              <dd class="mt-1.5 text-xl font-semibold tabular-nums text-gray-900 dark:text-white sm:text-2xl">{{ money(stats.issued_cents) }}</dd>
            </div>
            <div class="rounded-xl border border-gray-100 p-3.5 dark:border-dark-700">
              <dt class="text-xs leading-tight text-gray-500 dark:text-dark-400">{{ t('relief.admin.todayIssued') }}</dt>
              <dd class="mt-1.5 text-xl font-semibold tabular-nums text-gray-900 dark:text-white sm:text-2xl">{{ money(stats.today_issued_cents) }}</dd>
            </div>
            <div class="rounded-xl border border-gray-100 p-3.5 dark:border-dark-700">
              <dt class="text-xs leading-tight text-gray-500 dark:text-dark-400">{{ t('relief.admin.repaid') }}</dt>
              <dd class="mt-1.5 text-xl font-semibold tabular-nums text-gray-900 dark:text-white sm:text-2xl">{{ money(stats.repaid_cents) }}</dd>
            </div>
            <div class="rounded-xl border border-gray-100 p-3.5 dark:border-dark-700">
              <dt class="text-xs leading-tight text-gray-500 dark:text-dark-400">{{ t('relief.admin.interestReceived') }}</dt>
              <dd class="mt-1.5 text-xl font-semibold tabular-nums text-gray-900 dark:text-white sm:text-2xl">{{ money(stats.interest_received_cents) }}</dd>
            </div>
            <div class="rounded-xl border border-gray-100 p-3.5 dark:border-dark-700">
              <dt class="text-xs leading-tight text-gray-500 dark:text-dark-400">{{ t('relief.admin.outstandingPrincipalInterest') }}</dt>
              <dd class="mt-1.5 text-xl font-semibold tabular-nums text-primary-600 dark:text-primary-400 sm:text-2xl">{{ money(stats.outstanding_cents) }}</dd>
            </div>
          </dl>
        </section>

        <section class="card overflow-hidden">
          <div class="flex flex-col gap-3 border-b border-gray-100 px-5 py-4 dark:border-dark-700 sm:flex-row sm:items-center sm:justify-between sm:px-6">
            <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('relief.admin.listTitle') }}</h2>
            <label class="flex items-center gap-2 text-sm text-gray-600 dark:text-dark-300">
              <span class="shrink-0">{{ t('relief.admin.filter') }}</span>
              <select v-model="statusFilter" class="input py-1.5 text-base sm:text-sm" :disabled="loading" @change="changeFilter">
                <option value="all">{{ t('relief.admin.all') }}</option>
                <option value="active">{{ t('relief.admin.active') }}</option>
                <option value="overdue">{{ t('relief.admin.overdue') }}</option>
                <option value="closed">{{ t('relief.admin.closed') }}</option>
              </select>
            </label>
          </div>

          <p v-if="!items.length && !loading" class="px-5 py-8 text-center text-sm text-gray-500 dark:text-dark-400 sm:px-6">{{ t('relief.admin.empty') }}</p>
          <div v-else class="max-w-full overflow-x-auto">
            <table class="w-full min-w-[980px] text-left text-sm">
              <thead class="bg-gray-50 text-xs text-gray-500 dark:bg-dark-800 dark:text-dark-400">
                <tr>
                  <th class="px-3 py-3 font-medium">{{ t('relief.admin.user') }}</th>
                  <th class="px-3 py-3 font-medium">{{ t('relief.admin.loanId') }}</th>
                  <th class="px-3 py-3 font-medium">{{ t('relief.admin.principal') }}</th>
                  <th class="px-3 py-3 font-medium">{{ t('relief.admin.interestUsd') }}</th>
                  <th class="px-3 py-3 font-medium">{{ t('relief.admin.paid') }}</th>
                  <th class="px-3 py-3 font-medium">{{ t('relief.admin.remaining') }}</th>
                  <th class="px-3 py-3 font-medium">{{ t('relief.admin.createdAt') }}</th>
                  <th class="px-3 py-3 font-medium">{{ t('relief.admin.dueAt') }}</th>
                  <th class="px-3 py-3 font-medium">{{ t('relief.admin.status') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="item in items" :key="item.id" class="border-t border-gray-100 dark:border-dark-700">
                  <td class="px-3 py-3">
                    <div class="font-medium text-gray-900 dark:text-white">{{ item.username || '—' }}</div>
                    <div v-if="item.email" class="text-xs text-gray-400">{{ item.email }}</div>
                  </td>
                  <td class="px-3 py-3 font-mono text-xs text-gray-500 dark:text-dark-400">#{{ item.id }}</td>
                  <td class="px-3 py-3 tabular-nums">{{ money(item.principal_cents) }}</td>
                  <td class="px-3 py-3 tabular-nums">{{ money(item.interest_cents) }}</td>
                  <td class="px-3 py-3 tabular-nums">{{ money(item.paid_cents) }}</td>
                  <td class="px-3 py-3 font-medium tabular-nums text-primary-600 dark:text-primary-400">{{ money(item.remaining_cents) }}</td>
                  <td class="whitespace-nowrap px-3 py-3 text-xs text-gray-500 dark:text-dark-400">{{ dateTime(item.created_at) }}</td>
                  <td class="whitespace-nowrap px-3 py-3 text-xs text-gray-500 dark:text-dark-400">{{ dateTime(item.due_at) }}</td>
                  <td class="px-3 py-3">
                    <span class="inline-flex rounded-full px-2.5 py-1 text-xs font-medium" :class="loanBadgeClass(item)">
                      {{ loanStatusLabel(item) }}
                    </span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div class="flex flex-col gap-3 border-t border-gray-100 px-5 py-4 dark:border-dark-700 sm:flex-row sm:items-center sm:justify-between sm:px-6">
            <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('relief.admin.pageInfo', { page, pages: totalPages, total }) }}</p>
            <div class="flex items-center gap-2">
              <button type="button" class="btn btn-secondary btn-sm" :disabled="loading || page <= 1" @click="goPage(page - 1)">{{ t('relief.admin.prev') }}</button>
              <button type="button" class="btn btn-secondary btn-sm" :disabled="loading || page >= totalPages" @click="goPage(page + 1)">{{ t('relief.admin.next') }}</button>
            </div>
          </div>
        </section>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Toggle from '@/components/common/Toggle.vue'
import {
  reliefAPI,
  type ReliefAdminLoan,
  type ReliefAdminStats,
  type ReliefAdminStatus,
  type ReliefConfig
} from '@/api/relief'
import { extractI18nErrorMessage } from '@/utils/apiError'
import {
  calculateReliefInterestCents,
  calculateReliefTotalCents,
  formatPercentInput,
  formatReliefDateTime,
  formatReliefPercent,
  formatReliefUsd,
  formatUsdInput,
  parsePercentToBps,
  parseUsdToCents,
  validateReliefConfig
} from '@/utils/relief'

interface ReliefForm {
  enabled: boolean
  threshold: string
  principal: string
  interest: string
  term_days: string
  cooldown_days: string
  min_account_days: string
  daily_cap: string
  reserve: string
}

type FieldKey =
  | 'threshold_cents'
  | 'principal_cents'
  | 'interest_bps'
  | 'term_days'
  | 'cooldown_days'
  | 'min_account_days'
  | 'daily_cap_cents'
  | 'reserve_cents'

const { t, locale } = useI18n()
const form = ref<ReliefForm | null>(null)
const savedConfig = ref<ReliefConfig | null>(null)
const stats = ref<ReliefAdminStats | null>(null)
const items = ref<ReliefAdminLoan[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const statusFilter = ref<ReliefAdminStatus>('all')
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const saveError = ref('')
const saveMessage = ref('')

const money = (cents: number) => formatReliefUsd(cents / 100, locale.value)
const dateTime = (value: string | null | undefined) => formatReliefDateTime(value, locale.value)

function toForm(config: ReliefConfig): ReliefForm {
  return {
    enabled: config.enabled,
    threshold: formatUsdInput(config.threshold_cents),
    principal: formatUsdInput(config.principal_cents),
    interest: formatPercentInput(config.interest_bps),
    term_days: String(config.term_days),
    cooldown_days: String(config.cooldown_days),
    min_account_days: String(config.min_account_days),
    daily_cap: formatUsdInput(config.daily_cap_cents),
    reserve: formatUsdInput(config.reserve_cents)
  }
}

const fields = computed(() => {
  const current = form.value
  if (!current) return []
  return [
    {
      key: 'threshold_cents' as const,
      label: t('relief.admin.threshold'),
      prefix: '$',
      value: current.threshold
    },
    {
      key: 'principal_cents' as const,
      label: t('relief.admin.principal'),
      prefix: '$',
      value: current.principal
    },
    {
      key: 'interest_bps' as const,
      label: t('relief.admin.interest'),
      suffix: '%',
      value: current.interest
    },
    {
      key: 'term_days' as const,
      label: t('relief.admin.termDays'),
      suffix: t('relief.admin.days'),
      value: current.term_days
    },
    {
      key: 'cooldown_days' as const,
      label: t('relief.admin.cooldownDays'),
      suffix: t('relief.admin.days'),
      value: current.cooldown_days
    },
    {
      key: 'min_account_days' as const,
      label: t('relief.admin.minAccountDays'),
      suffix: t('relief.admin.days'),
      value: current.min_account_days
    },
    {
      key: 'daily_cap_cents' as const,
      label: t('relief.admin.dailyCap'),
      prefix: '$',
      value: current.daily_cap
    },
    {
      key: 'reserve_cents' as const,
      label: t('relief.admin.reserve'),
      prefix: '$',
      value: current.reserve
    }
  ]
})

function setField(key: FieldKey, value: string) {
  if (!form.value) return
  if (key === 'threshold_cents') form.value.threshold = value
  else if (key === 'principal_cents') form.value.principal = value
  else if (key === 'interest_bps') form.value.interest = value
  else if (key === 'term_days') form.value.term_days = value
  else if (key === 'cooldown_days') form.value.cooldown_days = value
  else if (key === 'min_account_days') form.value.min_account_days = value
  else if (key === 'daily_cap_cents') form.value.daily_cap = value
  else if (key === 'reserve_cents') form.value.reserve = value
}

function parseWhole(value: string): number | null {
  const trimmed = value.trim()
  if (!/^\d+$/.test(trimmed)) return null
  return Number(trimmed)
}

function parseForm(current: ReliefForm): { config: ReliefConfig | null; errors: Partial<Record<FieldKey, string>> } {
  const errors: Partial<Record<FieldKey, string>> = {}
  const thresholdCents = parseUsdToCents(current.threshold)
  const principalCents = parseUsdToCents(current.principal)
  const interestBps = parsePercentToBps(current.interest)
  const termDays = parseWhole(current.term_days)
  const cooldownDays = parseWhole(current.cooldown_days)
  const minAccountDays = parseWhole(current.min_account_days)
  const dailyCapCents = parseUsdToCents(current.daily_cap)
  const reserveCents = parseUsdToCents(current.reserve)

  if (thresholdCents === null || thresholdCents < 1 || thresholdCents > 100000) {
    errors.threshold_cents = t('relief.admin.validationThreshold')
  }
  if (principalCents === null || principalCents < 1 || principalCents > 100000) {
    errors.principal_cents = t('relief.admin.validationPrincipal')
  }
  if (interestBps === null || interestBps < 0 || interestBps > 1000) {
    errors.interest_bps = t('relief.admin.validationInterest')
  }
  if (termDays === null || termDays < 1 || termDays > 90) {
    errors.term_days = t('relief.admin.validationTerm')
  }
  if (cooldownDays === null || cooldownDays < 0 || cooldownDays > 365) {
    errors.cooldown_days = t('relief.admin.validationCooldown')
  }
  if (minAccountDays === null || minAccountDays < 0 || minAccountDays > 365) {
    errors.min_account_days = t('relief.admin.validationMinAccount')
  }
  if (
    dailyCapCents === null ||
    dailyCapCents < 0 ||
    dailyCapCents > 10000000 ||
    (principalCents !== null && dailyCapCents < principalCents)
  ) {
    errors.daily_cap_cents = t('relief.admin.validationDailyCap')
  }
  if (reserveCents === null || reserveCents < 0 || reserveCents > 100000) {
    errors.reserve_cents = t('relief.admin.validationReserve')
  }

  if (Object.keys(errors).length > 0) return { config: null, errors }

  const config: ReliefConfig = {
    enabled: current.enabled,
    threshold_cents: thresholdCents!,
    principal_cents: principalCents!,
    interest_bps: interestBps!,
    term_days: termDays!,
    cooldown_days: cooldownDays!,
    min_account_days: minAccountDays!,
    daily_cap_cents: dailyCapCents!,
    reserve_cents: reserveCents!
  }
  const invalid = validateReliefConfig(config)
  if (invalid) {
    errors[invalid as FieldKey] = t('relief.admin.validationGeneric')
    return { config: null, errors }
  }
  return { config, errors }
}

const parsedForm = computed(() => (form.value ? parseForm(form.value) : null))
const fieldErrors = computed(() => parsedForm.value?.errors ?? {})
const configSignature = (config: ReliefConfig): string =>
  JSON.stringify({
    enabled: config.enabled,
    threshold_cents: config.threshold_cents,
    principal_cents: config.principal_cents,
    interest_bps: config.interest_bps,
    term_days: config.term_days,
    cooldown_days: config.cooldown_days,
    min_account_days: config.min_account_days,
    daily_cap_cents: config.daily_cap_cents,
    reserve_cents: config.reserve_cents
  })
const hasUnsavedChanges = computed(() => {
  if (!form.value || !savedConfig.value) return false
  const parsed = parseForm(form.value)
  if (!parsed.config) return true
  return configSignature(parsed.config) !== configSignature(savedConfig.value)
})

const previewPrincipalCents = computed(() => parseUsdToCents(form.value?.principal ?? '') ?? 0)
const previewInterestBps = computed(() => parsePercentToBps(form.value?.interest ?? '') ?? 0)
const previewPrincipal = computed(() => (form.value ? formatReliefUsd(previewPrincipalCents.value / 100, locale.value) : '—'))
const previewInterest = computed(() => {
  if (!form.value) return '—'
  return formatReliefUsd(calculateReliefInterestCents(previewPrincipalCents.value, previewInterestBps.value) / 100, locale.value)
})
const previewTotal = computed(() => {
  if (!form.value) return '—'
  return formatReliefUsd(calculateReliefTotalCents(previewPrincipalCents.value, previewInterestBps.value) / 100, locale.value)
})
const previewRate = computed(() => (form.value ? formatReliefPercent(previewInterestBps.value, locale.value) : '—'))
const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

function applyConfig(config: ReliefConfig) {
  savedConfig.value = { ...config }
  form.value = toForm(config)
}

function errorMessage(err: unknown, fallbackKey: string): string {
  return extractI18nErrorMessage(err, t, 'relief.errors', t(fallbackKey))
}

async function loadList(showError = true) {
  loading.value = true
  if (showError) error.value = ''
  try {
    const response = await reliefAPI.adminList({
      page: page.value,
      page_size: pageSize,
      status: statusFilter.value
    })
    stats.value = response.stats ?? null
    items.value = Array.isArray(response.items) ? response.items : []
    total.value = typeof response.total === 'number' ? response.total : items.value.length
    if (!form.value || !hasUnsavedChanges.value) {
      applyConfig(response.config)
    }
  } catch (err: unknown) {
    error.value = errorMessage(err, 'relief.loadFailed')
  } finally {
    loading.value = false
  }
}

function changeFilter() {
  page.value = 1
  saveMessage.value = ''
  saveError.value = ''
  void loadList(false)
}

function goPage(nextPage: number) {
  if (nextPage < 1 || nextPage > totalPages.value || loading.value) return
  page.value = nextPage
  saveMessage.value = ''
  void loadList(false)
}

function discardChanges() {
  if (!savedConfig.value) return
  form.value = toForm(savedConfig.value)
  saveError.value = ''
  saveMessage.value = ''
}

async function saveSettings() {
  if (!form.value || saving.value) return
  saveError.value = ''
  saveMessage.value = ''
  const parsed = parseForm(form.value)
  if (!parsed.config) {
    saveError.value = t('relief.admin.saveFailed')
    return
  }
  saving.value = true
  try {
    const saved = await reliefAPI.adminSaveConfig(parsed.config)
    applyConfig(saved)
    saveMessage.value = t('relief.admin.saved')
    void loadList(false)
  } catch (err: unknown) {
    saveError.value = errorMessage(err, 'relief.admin.saveFailed')
  } finally {
    saving.value = false
  }
}

function loanStatusLabel(loan: ReliefAdminLoan): string {
  if (loan.overdue) return t('relief.statusOverdue')
  if (loan.closed_at) return t('relief.statusClosed')
  return t('relief.statusActive')
}

function loanBadgeClass(loan: ReliefAdminLoan): string {
  if (loan.overdue) return 'bg-red-50 text-red-700 dark:bg-red-900/20 dark:text-red-300'
  if (loan.closed_at) return 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-dark-300'
  return 'bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300'
}

onMounted(() => {
  void loadList(true)
})
</script>
