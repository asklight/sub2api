<template>
  <section class="min-w-0 space-y-4" :aria-busy="loading">
    <div class="flex items-center justify-between gap-1.5 sm:gap-2">
      <div class="flex min-w-0 flex-1 items-center gap-1.5 sm:gap-2">
        <input type="date" class="input min-w-0 max-w-40 flex-1 px-1.5 text-sm sm:px-4" :aria-label="t('checkin.date')"
          :value="day || data?.today" :max="data?.today" @change="changeDate(($event.target as HTMLInputElement).value)" />
        <div class="flex gap-1.5">
          <button class="btn btn-sm btn-secondary" type="button" :disabled="!data" @click="yesterday">{{ label('yesterday') }}</button>
          <button class="btn btn-sm btn-secondary" type="button" @click="changeDate('')">{{ label('today') }}</button>
        </div>
        <span class="hidden text-xs text-gray-500 dark:text-dark-400 sm:block">{{ label('timezone') }}</span>
      </div>
      <button class="btn btn-secondary btn-sm" type="button" :disabled="loading" @click="load(page)">{{ label('refresh') }}</button>
    </div>
    <div v-if="error" role="alert" class="card flex items-center justify-between gap-3 p-4 text-sm text-red-600 dark:text-red-400">
      {{ error }} <button class="btn btn-sm btn-secondary" @click="load(page)">{{ t('checkin.retry') }}</button>
    </div>

    <div v-if="summary" class="grid grid-cols-2 gap-3 xl:grid-cols-4">
      <div class="card min-w-0 p-3 sm:p-4">
        <p class="caption">{{ label('participation') }}</p>
        <p class="metric">{{ rate }}</p>
        <div class="my-2 h-1.5 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
          <div class="h-full rounded-full bg-primary-500" :style="{ width: rate }" />
        </div>
        <p class="caption">{{ t('checkin.admin.progress', { checked, total: summary.users }) }}</p>
      </div>
      <div v-for="mode in modes" :key="mode.key" class="card min-w-0 p-3 sm:p-4">
        <p class="caption">{{ t('checkin.' + mode.key) }}</p>
        <p class="metric">{{ t('checkin.admin.count', { count: summary[mode.key] }) }}</p>
        <p class="mt-2 break-words text-sm font-medium tabular-nums" :class="tone(summary[mode.amount])">
          {{ signed(summary[mode.amount]) }}
        </p>
      </div>
      <div class="card min-w-0 p-3 sm:p-4">
        <p class="caption">{{ label('net') }}</p>
        <p class="metric" :class="tone(summary.net_amount)">{{ signed(summary.net_amount) }}</p>
        <p class="caption mt-2">{{ label('netHint') }}</p>
      </div>
    </div>

    <div class="card min-w-0 overflow-hidden">
      <div class="space-y-3 p-4 sm:px-5">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex flex-wrap items-baseline gap-2">
            <h2 class="text-base font-semibold">{{ label('roster') }}</h2>
            <span v-if="data && !loading" class="caption">{{ t('checkin.admin.matches', { count: data.total }) }}</span>
          </div>
          <div class="relative w-full sm:w-72">
            <input v-model="search" class="input w-full pr-9 text-sm" :placeholder="label('search')" :aria-label="label('search')"
              maxlength="128" @input="queueSearch" @keydown.enter.prevent="load(1)" />
            <button v-if="search" type="button" class="absolute inset-y-0 right-0 px-3 text-lg text-gray-500"
              :aria-label="label('clear')" @click="search = ''; load(1)">×</button>
          </div>
        </div>
        <div class="flex flex-wrap gap-1.5">
          <button v-for="key in filters" :key="key" type="button" :aria-pressed="filter === key"
            class="rounded-lg px-2.5 py-1.5 text-sm font-medium transition-colors"
            :class="filter === key ? 'bg-primary-600 text-white' : 'bg-gray-100 text-gray-600 hover:bg-gray-200 dark:bg-dark-700 dark:text-dark-200 dark:hover:bg-dark-600'"
            @click="filter = key; load(1)">
            {{ label(key) }} <span v-if="counts" class="ml-0.5 text-xs tabular-nums opacity-80">{{ counts[key] }}</span>
          </button>
        </div>
      </div>

      <p v-if="loading" role="status" class="caption px-4 py-8 text-center">{{ t('checkin.loading') }}</p>
      <template v-else-if="data">
        <p v-if="!data.items.length" class="caption px-4 py-8 text-center">{{ label('empty') }}</p>
        <div v-else class="max-w-full overflow-x-auto">
          <table class="roster relative w-full text-left text-sm">
            <thead class="bg-gray-50 text-xs text-gray-500 dark:bg-dark-800 dark:text-dark-300">
              <tr>
                <th>{{ label('user') }}</th><th>{{ label('status') }}</th>
                <th>{{ t('checkin.reward') }}</th><th>{{ label('streak') }}</th>
                <th>{{ label('cumulative') }}</th><th>{{ label('totalAmount') }}</th>
                <th><span class="sr-only">{{ label('details') }}</span></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in data.items" :key="item.user_id" class="border-t border-gray-100 dark:border-dark-700">
                <td class="identity">
                  <div class="flex min-w-0 items-center gap-1.5">
                    <strong class="truncate font-medium" :title="item.username || item.email">{{ item.username || item.email || '#' + item.user_id }}</strong>
                    <span v-if="item.role === 'admin'" class="shrink-0 text-xs text-primary-600 dark:text-primary-400">{{ label('admin') }}</span>
                  </div>
                  <div class="caption mt-0.5 truncate" :title="item.email">#{{ item.user_id }} {{ item.username ? item.email : '' }}</div>
                </td>
                <td :data-label="label('status')">
                  <span v-if="item.record" class="inline-flex items-center gap-1.5 whitespace-nowrap">
                    <span class="rounded-md px-2 py-1 text-xs font-medium" :class="modeClass(item.record)">{{ t('checkin.' + item.record.checkin_type) }}</span>
                    <span class="caption">{{ clock(item.record.created_at) }}</span>
                  </span>
                  <span v-else class="text-sm text-gray-500 dark:text-dark-400">{{ label('unchecked') }}</span>
                </td>
                <td :data-label="t('checkin.reward')">
                  <template v-if="item.record">
                    <span :class="tone(item.record.reward_amount)" class="font-medium">{{ signed(item.record.reward_amount) }}</span>
                    <div v-if="item.record.checkin_type === 'luck'" class="caption mt-0.5" :title="label('stake')">{{ stake(item.record) }}</div>
                  </template>
                  <span v-else class="caption">—</span>
                </td>
                <td :data-label="label('streak')">{{ days(item.streak_days) }}</td>
                <td :data-label="label('cumulative')">
                  <template v-if="item.total_days">
                    {{ days(item.total_days) }}
                    <div v-if="!item.record" class="caption mt-0.5">{{ t('checkin.admin.last', { date: item.last_date }) }}</div>
                  </template>
                  <span v-else class="caption">{{ label('never') }}</span>
                </td>
                <td :data-label="label('totalAmount')" :class="tone(item.total_amount)">{{ item.total_days ? signed(item.total_amount) : '—' }}</td>
                <td class="action">
                  <button type="button" class="rounded-lg px-2 py-1.5 text-sm font-medium text-primary-700 hover:bg-primary-50 dark:text-primary-300 dark:hover:bg-dark-700"
                    :aria-label="label('details') + ' #' + item.user_id" @click="openHistory(item)">{{ label('details') }} ›</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <Pagination v-if="data.total > pageSize" :total="data.total" :page="page" :page-size="pageSize"
          :show-page-size-selector="false" @update:page="load" />
        <p class="caption border-t border-gray-100 px-4 py-3 dark:border-dark-700">{{ label('timezone') }} · {{ t('checkin.admin.asOf', { date: data.date }) }} · {{ label('scope') }}</p>
      </template>
    </div>

    <BaseDialog :show="!!selected" :title="label('history')" width="wide" @close="closeHistory">
      <div v-if="selected && data" class="min-w-0 space-y-4">
        <div class="rounded-xl bg-gray-50 p-3 dark:bg-dark-800">
          <p class="break-all font-medium">{{ selected.username }} #{{ selected.user_id }} {{ selected.email }}</p>
          <p class="caption mt-1">{{ t('checkin.admin.asOf', { date: data.date }) }} · {{ label('cumulative') }} {{ days(selected.total_days) }} ·
            {{ label('totalAmount') }} <span :class="tone(selected.total_amount)">{{ signed(selected.total_amount) }}</span></p>
        </div>
        <p v-if="historyBusy" role="status" class="caption">{{ t('checkin.loading') }}</p>
        <p v-else-if="historyError" role="alert" class="text-sm text-red-600 dark:text-red-400">
          {{ historyError }} <button class="btn btn-secondary btn-sm" @click="loadHistory(historyPage)">{{ t('checkin.retry') }}</button>
        </p>
        <template v-else-if="history">
          <p v-if="!history.total" class="caption">{{ label('noRecords') }}</p>
          <ul class="divide-y divide-gray-100 dark:divide-dark-700">
            <li v-for="r in history.records" :key="r.date" class="grid grid-cols-2 items-center gap-x-2 gap-y-1 py-3 text-sm tabular-nums sm:grid-cols-[1.3fr_1fr_1.2fr_1.3fr]">
              <div>{{ r.date }} <span class="caption">{{ clock(r.created_at) }}</span></div>
              <div class="text-right sm:text-left"><span class="rounded-md px-2 py-1 text-xs" :class="modeClass(r)">{{ t('checkin.' + r.checkin_type) }}</span></div>
              <div>
                <span class="font-medium" :class="tone(r.reward_amount)">{{ signed(r.reward_amount) }}</span>
                <p v-if="r.checkin_type === 'luck'" class="caption mt-1">{{ stake(r) }}</p>
              </div>
              <div class="caption break-words text-right">{{ label('after') }} {{ money(r.balance_after) }}<br />{{ label('streak') }} {{ days(r.streak_days) }}</div>
            </li>
          </ul>
          <Pagination v-if="history.total > historySize" :total="history.total" :page="historyPage" :page-size="historySize"
            :show-page-size-selector="false" @update:page="loadHistory" />
        </template>
      </div>
    </BaseDialog>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Pagination from '@/components/common/Pagination.vue'
import { checkinAPI, type CheckinAdminUser, type CheckinFilter, type CheckinHistory, type CheckinOverview, type CheckinRecord } from '@/api/checkin'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t, locale } = useI18n()
const label = (key: string) => t('checkin.admin.' + key)
const days = (count: number) => t('checkin.days', { count })
const modes = [{ key: 'normal', amount: 'normal_amount' }, { key: 'luck', amount: 'luck_amount' }] as const
const filters: CheckinFilter[] = ['all', 'checked', 'unchecked', 'normal', 'luck']
const pageSize = 20, historySize = 10
const day = ref(''), search = ref(''), page = ref(1), filter = ref<CheckinFilter>('all')
const data = ref<CheckinOverview | null>(null)
const loading = ref(false), error = ref('')
const selected = ref<CheckinAdminUser | null>(null)
const history = ref<CheckinHistory | null>(null)
const historyBusy = ref(false), historyError = ref(''), historyPage = ref(1)
let timer: ReturnType<typeof setTimeout> | undefined
let sequence = 0, historySequence = 0

const summary = computed(() => data.value?.summary)
const checked = computed(() => (summary.value?.normal ?? 0) + (summary.value?.luck ?? 0))
const counts = computed(() => {
  const s = summary.value
  return s && { all: s.users, checked: checked.value, unchecked: s.users - checked.value, normal: s.normal, luck: s.luck }
})
const rate = computed(() => (summary.value?.users ? Math.round(checked.value / summary.value.users * 1000) / 10 : 0) + '%')
const currency = computed(() => new Intl.NumberFormat(locale.value, { style: 'currency', currency: 'USD', currencyDisplay: 'narrowSymbol', minimumFractionDigits: 2, maximumFractionDigits: 8 }))
const money = (value: number) => currency.value.format(value)
const signed = (value: number) => (value > 0 ? '+' : '') + money(value)
const tone = (value: number) => value > 0 ? 'text-emerald-700 dark:text-emerald-400' : value < 0 ? 'text-red-600 dark:text-red-400' : ''
const clockFormat = new Intl.DateTimeFormat('en-GB', { timeZone: 'Asia/Shanghai', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })
const clock = (iso: string) => clockFormat.format(new Date(iso))
const stake = (r: CheckinRecord) => money(r.bet_amount) + ' × ' + r.multiplier.toFixed(2)
const modeClass = (r: CheckinRecord) => r.checkin_type === 'normal'
  ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
  : 'bg-amber-50 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'

function changeDate(value: string) {
  day.value = value
  if (data.value && data.value.date !== (value || data.value.today)) data.value = null
  load(1)
}
function yesterday() {
  if (!data.value) return
  const d = new Date(data.value.today + 'T00:00:00Z')
  d.setUTCDate(d.getUTCDate() - 1)
  changeDate(d.toISOString().slice(0, 10))
}
function queueSearch() {
  clearTimeout(timer)
  sequence++
  loading.value = true
  timer = setTimeout(() => load(1), 280)
}
async function load(nextPage: number) {
  clearTimeout(timer)
  const id = ++sequence
  page.value = nextPage
  loading.value = true
  error.value = ''
  try {
    const result = await checkinAPI.overview({ date: day.value || undefined, search: search.value.trim(), filter: filter.value, page: nextPage, page_size: pageSize })
    if (id !== sequence) return
    if (!result.items.length && nextPage > 1 && result.total <= (nextPage - 1) * pageSize) {
      await load(Math.max(1, Math.ceil(result.total / pageSize)))
      return
    }
    data.value = result
  } catch (e) {
    if (id !== sequence) return
    data.value = null
    error.value = extractApiErrorMessage(e, t('checkin.loadFailed'))
  } finally {
    if (id === sequence) loading.value = false
  }
}
function openHistory(item: CheckinAdminUser) {
  selected.value = item
  loadHistory(1)
}
function closeHistory() {
  historySequence++
  selected.value = null
  history.value = null
}
async function loadHistory(nextPage: number) {
  if (!selected.value || !data.value) return
  const id = ++historySequence
  historyPage.value = nextPage
  historyBusy.value = true
  historyError.value = ''
  try {
    const result = await checkinAPI.history(selected.value.user_id, { date: data.value.date, page: nextPage, page_size: historySize })
    if (id === historySequence) history.value = result
  } catch (e) {
    if (id === historySequence) historyError.value = extractApiErrorMessage(e, t('checkin.loadFailed'))
  } finally {
    if (id === historySequence) historyBusy.value = false
  }
}
onMounted(() => load(1))
onUnmounted(() => {
  clearTimeout(timer)
  sequence++
  historySequence++
})
</script>

<style scoped>
.caption { @apply text-xs leading-relaxed text-gray-500 dark:text-dark-400; }
.metric { @apply mt-1 break-words text-xl font-semibold tabular-nums sm:text-2xl; }
.roster th, .roster td { @apply whitespace-nowrap px-4 py-3 font-normal tabular-nums; }
.roster .identity { @apply max-w-[16rem]; }
@media (min-width: 1024px) and (max-width: 1240px) {
  .roster th, .roster td { @apply px-2; }
  .roster .identity { max-width: 170px; }
}
@media (max-width: 1023px) {
  .roster, .roster tbody { display: block; }
  .roster thead { display: none; }
  .roster tr { @apply grid grid-cols-2 gap-x-3 gap-y-2 p-4; }
  .roster td { @apply min-w-0 whitespace-normal break-words p-0; }
  .roster td::before { content: attr(data-label); @apply block text-xs text-gray-500 dark:text-dark-400; }
  .roster .identity { @apply row-start-1 max-w-none pr-16; grid-column: 1 / -1; }
  .roster .action { @apply col-start-2 row-start-1 justify-self-end; }
}
</style>
