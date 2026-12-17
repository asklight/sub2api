<template>
  <AppLayout>
    <div class="max-w-6xl space-y-5">
      <div v-if="error" role="alert" class="card flex flex-wrap items-center justify-between gap-3 p-5 text-red-600">
        <p>{{ error }}</p>
        <button class="btn btn-secondary btn-sm" :disabled="loading" @click="load">{{ t('slots.retry') }}</button>
      </div>
      <p v-if="loading && !config" role="status" class="text-sm text-gray-500">{{ t('slots.loading') }}</p>

      <div v-if="stats" class="card space-y-5 p-5 sm:p-6">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 class="font-semibold text-gray-900 dark:text-white">
              {{ t('slots.stats') }}
              <span class="ml-2 text-xs font-normal text-gray-400">{{ rangeLabel }} · UTC+8</span>
            </h2>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <div class="inline-flex rounded-lg border border-gray-200 bg-gray-50 p-0.5 dark:border-dark-700 dark:bg-dark-800" role="group">
              <button
                v-for="r in rangeOptions"
                :key="r"
                type="button"
                class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
                :class="statsRange === r ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white' : 'text-gray-500 hover:text-gray-800 dark:text-dark-400 dark:hover:text-white'"
                :disabled="statsLoading"
                @click="changeRange(r)"
              >
                {{ t(`slots.ranges.${r}`) }}
              </button>
            </div>
            <button type="button" class="btn btn-secondary btn-sm" :disabled="loading || statsLoading" @click="refreshStats">
              {{ t('slots.refresh') }}
            </button>
          </div>
        </div>

        <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <div class="rounded-xl border p-4" :class="netCardClass(stats.platform_net)">
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-medium text-gray-600 dark:text-dark-300">{{ t('slots.platformNet') }}</span>
              <span class="rounded-full px-2 py-0.5 text-[11px] font-medium" :class="netBadgeClass(stats.platform_net)">
                {{ stats.platform_net >= 0 ? t('slots.platformNetProfit') : t('slots.platformNetLoss') }}
              </span>
            </div>
            <div class="mt-2 text-2xl font-bold tracking-tight" :class="netTextClass(stats.platform_net)">
              {{ signedMoney(stats.platform_net) }}
            </div>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
              {{ t('slots.rounds') }} {{ stats.rounds }} · {{ t('slots.players') }} {{ stats.players }}
            </p>
          </div>

          <div class="rounded-xl border border-gray-200 bg-gray-50/70 p-4 dark:border-dark-700 dark:bg-dark-800/50">
            <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('slots.paidNet') }}</span>
            <div class="mt-2 text-xl font-semibold" :class="netTextClass(stats.paid_net)">
              {{ signedMoney(stats.paid_net) }}
            </div>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
              {{ t('slots.paidCost') }} {{ money(stats.paid_cost) }}
            </p>
          </div>

          <div class="rounded-xl border border-gray-200 bg-gray-50/70 p-4 dark:border-dark-700 dark:bg-dark-800/50">
            <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('slots.freeNet') }}</span>
            <div class="mt-2 text-xl font-semibold" :class="netTextClass(stats.free_net)">
              {{ signedMoney(stats.free_net) }}
            </div>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
              {{ t('slots.freeAwarded') }} {{ money(stats.free_awarded) }}
            </p>
          </div>

          <div class="rounded-xl border border-gray-200 bg-gray-50/70 p-4 dark:border-dark-700 dark:bg-dark-800/50">
            <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('slots.doubleImpact') }}</span>
            <div class="mt-2 text-xl font-semibold" :class="netTextClass(stats.double_platform_net)">
              {{ signedMoney(stats.double_platform_net) }}
            </div>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
              {{ t('slots.doubleRecord', { wins: stats.double_wins, losses: stats.double_losses }) }}
            </p>
          </div>
        </div>

        <p class="text-xs leading-relaxed text-gray-500 dark:text-dark-400">{{ t('slots.platformNetHint') }}</p>

        <div class="grid gap-4 md:grid-cols-3">
          <div class="rounded-lg border border-gray-100 p-3.5 text-sm dark:border-dark-700">
            <div class="mb-2 flex items-center justify-between text-xs font-medium text-gray-500 dark:text-dark-400">
              <span>{{ t('slots.inflowTitle') }}</span>
              <span class="font-semibold text-gray-900 dark:text-white">{{ money(stats.stake_kept + stats.bomb_deducted) }}</span>
            </div>
            <div class="space-y-1 text-xs text-gray-600 dark:text-dark-300">
              <div class="flex justify-between"><span>{{ t('slots.stakeKept') }}</span><span>{{ money(stats.stake_kept) }}</span></div>
              <div class="flex justify-between"><span>{{ t('slots.bombDeducted') }}</span><span>{{ money(stats.bomb_deducted) }}</span></div>
            </div>
          </div>

          <div class="rounded-lg border border-gray-100 p-3.5 text-sm dark:border-dark-700">
            <div class="mb-2 flex items-center justify-between text-xs font-medium text-gray-500 dark:text-dark-400">
              <span>{{ t('slots.outflowTitle') }}</span>
              <span class="font-semibold text-gray-900 dark:text-white">{{ money(stats.free_awarded + stats.paid_awarded) }}</span>
            </div>
            <div class="space-y-1 text-xs text-gray-600 dark:text-dark-300">
              <div class="flex justify-between"><span>{{ t('slots.freeAwarded') }}</span><span>{{ money(stats.free_awarded) }}</span></div>
              <div class="flex justify-between"><span>{{ t('slots.paidAwarded') }}</span><span>{{ money(stats.paid_awarded) }}</span></div>
            </div>
            <p class="mt-2 text-[11px] text-gray-400">{{ t('slots.streakIncludedHint', { amount: money(stats.streak_awarded), principal: money(stats.principal_returned) }) }}</p>
          </div>

          <div class="rounded-lg border border-gray-100 p-3.5 text-sm dark:border-dark-700">
            <div class="mb-2 flex items-center justify-between text-xs font-medium text-gray-500 dark:text-dark-400">
              <span>{{ t('slots.doubleTitle') }}</span>
              <span class="font-semibold text-gray-900 dark:text-white">{{ money(stats.pending_rewards) }}</span>
            </div>
            <div class="space-y-1 text-xs text-gray-600 dark:text-dark-300">
              <div class="flex justify-between"><span>{{ t('slots.pendingRewards') }}</span><span>{{ money(stats.pending_rewards) }}</span></div>
              <div class="flex justify-between"><span>{{ t('slots.principalReturned') }}</span><span>{{ money(stats.principal_returned) }}</span></div>
              <div class="flex justify-between"><span>{{ t('slots.streakAwarded') }}</span><span>{{ money(stats.streak_awarded) }}</span></div>
            </div>
          </div>
        </div>

        <div class="border-t border-gray-100 pt-4 dark:border-dark-700">
          <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
            <div class="flex flex-wrap gap-2">
              <button
                v-for="tab in detailTabs"
                :key="tab"
                type="button"
                class="rounded-lg px-3 py-1.5 text-xs font-medium transition-colors"
                :class="activeTab === tab ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300' : 'text-gray-500 hover:bg-gray-100 dark:text-dark-400 dark:hover:bg-dark-800'"
                @click="activeTab = tab"
              >
                {{ t(`slots.${tab}`) }}
              </button>
            </div>

            <div v-if="activeTab === 'leaderboard'" class="inline-flex rounded-lg border border-gray-200 bg-gray-50 p-0.5 dark:border-dark-700 dark:bg-dark-800">
              <button
                type="button"
                class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
                :class="boardMode === 'winners' ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white' : 'text-gray-500 dark:text-dark-400'"
                @click="boardMode = 'winners'"
              >
                {{ t('slots.topWinners') }}
              </button>
              <button
                type="button"
                class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
                :class="boardMode === 'contributors' ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white' : 'text-gray-500 dark:text-dark-400'"
                @click="boardMode = 'contributors'"
              >
                {{ t('slots.topContributors') }}
              </button>
            </div>
          </div>

          <div v-if="activeTab === 'tierBreakdown'" class="overflow-x-auto">
            <table class="w-full text-left text-xs sm:text-sm">
              <thead class="text-xs text-gray-500 dark:text-dark-400">
                <tr>
                  <th class="px-2 py-2.5">{{ t('slots.tier') }}</th>
                  <th class="px-2 py-2.5">{{ t('slots.rounds') }}</th>
                  <th class="px-2 py-2.5">{{ t('slots.players') }}</th>
                  <th class="px-2 py-2.5">{{ t('slots.paidCost') }}</th>
                  <th class="px-2 py-2.5">{{ t('slots.principalReturned') }}</th>
                  <th class="px-2 py-2.5">{{ t('slots.stakeKept') }}</th>
                  <th class="px-2 py-2.5">{{ t('slots.bombDeducted') }}</th>
                  <th class="px-2 py-2.5">{{ t('slots.awardedTotal') }}</th>
                  <th class="px-2 py-2.5 text-right">{{ t('slots.platformNet') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="row in stats.by_tier" :key="row.tier" class="border-t border-gray-100 dark:border-dark-700">
                  <td class="px-2 py-2.5 font-medium">{{ t(`slots.${row.tier}`) }}</td>
                  <td class="px-2 py-2.5">{{ row.rounds }}</td>
                  <td class="px-2 py-2.5">{{ row.players }}</td>
                  <td class="px-2 py-2.5">{{ money(row.cost) }}</td>
                  <td class="px-2 py-2.5">{{ money(row.principal_returned) }}</td>
                  <td class="px-2 py-2.5">{{ money(row.stake_kept) }}</td>
                  <td class="px-2 py-2.5">{{ money(row.bomb_deducted) }}</td>
                  <td class="px-2 py-2.5">{{ money(row.awarded) }}</td>
                  <td class="px-2 py-2.5 text-right font-semibold" :class="netTextClass(row.platform_net)">{{ signedMoney(row.platform_net) }}</td>
                </tr>
              </tbody>
            </table>
          </div>

          <div v-else-if="activeTab === 'dailyBreakdown'" class="max-h-80 overflow-x-auto overflow-y-auto">
            <p v-if="!stats.daily.length" class="py-4 text-center text-xs text-gray-400">{{ t('slots.noStatsData') }}</p>
            <table v-else class="w-full text-left text-xs sm:text-sm">
              <thead class="sticky top-0 bg-white text-xs text-gray-500 dark:bg-dark-900 dark:text-dark-400">
                <tr>
                  <th class="px-2 py-2.5">{{ t('slots.date') }}</th>
                  <th class="px-2 py-2.5">{{ t('slots.rounds') }}</th>
                  <th class="px-2 py-2.5">{{ t('slots.players') }}</th>
                  <th class="px-2 py-2.5">{{ t('slots.stakeKept') }}</th>
                  <th class="px-2 py-2.5">{{ t('slots.bombDeducted') }}</th>
                  <th class="px-2 py-2.5">{{ t('slots.freeAwarded') }}</th>
                  <th class="px-2 py-2.5">{{ t('slots.paidAwarded') }}</th>
                  <th class="px-2 py-2.5 text-right">{{ t('slots.platformNet') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="row in stats.daily" :key="row.date" class="border-t border-gray-100 dark:border-dark-700">
                  <td class="px-2 py-2.5 font-mono text-xs">{{ row.date }}</td>
                  <td class="px-2 py-2.5">{{ row.rounds }}</td>
                  <td class="px-2 py-2.5">{{ row.players }}</td>
                  <td class="px-2 py-2.5">{{ money(row.stake_kept) }}</td>
                  <td class="px-2 py-2.5">{{ money(row.bomb_deducted) }}</td>
                  <td class="px-2 py-2.5">{{ money(row.free_awarded) }}</td>
                  <td class="px-2 py-2.5">{{ money(row.paid_awarded) }}</td>
                  <td class="px-2 py-2.5 text-right font-semibold" :class="netTextClass(row.platform_net)">{{ signedMoney(row.platform_net) }}</td>
                </tr>
              </tbody>
            </table>
          </div>

          <div v-else class="max-h-80 overflow-x-auto overflow-y-auto">
            <p v-if="!leaderboardRows.length" class="py-4 text-center text-xs text-gray-400">{{ t('slots.noStatsData') }}</p>
            <table v-else class="w-full text-left text-xs sm:text-sm">
              <thead class="sticky top-0 bg-white text-xs text-gray-500 dark:bg-dark-900 dark:text-dark-400">
                <tr>
                  <th class="px-2 py-2.5">#</th>
                  <th class="px-2 py-2.5">{{ t('slots.user') }}</th>
                  <th class="px-2 py-2.5">{{ t('slots.rounds') }}</th>
                  <th class="px-2 py-2.5">{{ t('slots.paidCost') }}</th>
                  <th class="px-2 py-2.5">{{ t('slots.stakeKept') }}</th>
                  <th class="px-2 py-2.5">{{ t('slots.bombDeducted') }}</th>
                  <th class="px-2 py-2.5">{{ t('slots.awardedTotal') }}</th>
                  <th class="px-2 py-2.5 text-right">{{ t('slots.userNet') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(row, idx) in leaderboardRows" :key="row.user_id" class="border-t border-gray-100 dark:border-dark-700">
                  <td class="px-2 py-2.5 text-gray-400">{{ idx + 1 }}</td>
                  <td class="px-2 py-2.5">
                    <div class="font-medium text-gray-900 dark:text-white">{{ displayUser(row) }}</div>
                    <div v-if="row.email && row.username" class="text-[11px] text-gray-400">{{ row.email }}</div>
                  </td>
                  <td class="px-2 py-2.5">{{ row.rounds }}</td>
                  <td class="px-2 py-2.5">{{ money(row.paid_cost) }}</td>
                  <td class="px-2 py-2.5">{{ money(row.stake_kept) }}</td>
                  <td class="px-2 py-2.5">{{ money(row.bomb_deducted) }}</td>
                  <td class="px-2 py-2.5">{{ money(row.awarded) }}</td>
                  <td class="px-2 py-2.5 text-right font-semibold" :class="netTextClass(row.user_net)">{{ signedMoney(row.user_net) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <form v-if="config" class="space-y-4" @submit.prevent="save">
        <div class="card flex flex-wrap items-center justify-between gap-3 px-5 py-3.5">
          <div class="space-y-0.5">
            <div class="font-medium text-gray-900 dark:text-white">{{ t('slots.enable') }}</div>
            <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('slots.configHint') }}</p>
          </div>
          <div class="flex items-center gap-3">
            <Toggle v-model="config.enabled" :disabled="saving" />
            <button type="submit" class="btn btn-primary btn-sm" :disabled="saving">{{ saving ? t('slots.loading') : t('slots.save') }}</button>
          </div>
          <div class="w-full space-y-2 border-t border-gray-100 pt-3 dark:border-dark-700">
            <div class="flex flex-wrap items-center gap-x-3 gap-y-1.5">
              <span class="text-sm font-medium text-gray-900 dark:text-white">{{ t('slots.highBalance') }}</span>
              <Toggle :model-value="config.high_balance_enabled" :aria-label="t('slots.highBalance')" :disabled="saving" @update:model-value="toggleHighBalance" />
              <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('slots.highBalanceHint') }}</span>
            </div>
            <div v-if="config.high_balance_enabled" class="grid grid-cols-2 gap-2.5 text-xs text-gray-600 dark:text-dark-300 lg:grid-cols-4">
              <label>
                {{ t('slots.balanceThreshold') }}
                <input v-model.number="config.high_balance_threshold" name="high_balance_threshold" type="number" min="0.01" max="10000" step="0.01" required :disabled="saving" class="input mt-1 w-full !px-2.5 !py-1.5 text-xs" />
              </label>
              <label v-for="tier in config.tiers" :key="tier.id">
                {{ t('slots.highBombInput', { tier: t(`slots.${tier.id}`) }) }}
                <input
                  :name="`high_bomb_${tier.id}`"
                  :value="tier.high_balance_bomb_probability == null ? '' : tier.high_balance_bomb_probability / 100"
                  :placeholder="t('slots.followBase', { value: bombRange(tier).min / 100 })"
                  type="number"
                  :min="bombRange(tier).min / 100"
                  :max="bombRange(tier).max / 100"
                  step="0.01"
                  :disabled="saving"
                  :aria-invalid="!validHighBomb(tier)"
                  class="input mt-1 w-full !px-2.5 !py-1.5 text-xs"
                  @input="setHighBomb(tier, $event)"
                />
                <span class="mt-1 block text-[11px]" :class="validHighBomb(tier) ? 'text-gray-500 dark:text-dark-400' : 'text-red-600 dark:text-red-400'">
                  {{ t('slots.bombRange', { min: bombRange(tier).min / 100, max: bombRange(tier).max / 100 }) }}
                </span>
              </label>
            </div>
          </div>
        </div>

        <div v-for="tier in config.tiers" :key="tier.id" class="card space-y-3 p-4 sm:p-5">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h2 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t(`slots.${tier.id}`) }}</h2>
            <span
              class="rounded-full px-2.5 py-0.5 text-xs font-medium"
              :class="total(tier) === 10000 ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300' : 'bg-red-50 text-red-600 dark:bg-red-950/40 dark:text-red-400'"
            >
              {{ t('slots.totalProbability', { value: (total(tier) / 100).toFixed(2) }) }}
            </span>
          </div>

          <div class="grid grid-cols-2 gap-2.5 sm:grid-cols-3 lg:grid-cols-6">
            <label class="text-xs text-gray-600 dark:text-dark-300">
              <span class="block truncate">{{ t('slots.dailyLimit') }}</span>
              <input v-model.number="tier.daily_limit" type="number" min="1" max="100" step="1" required :disabled="saving" class="input mt-1 w-full !px-2.5 !py-1.5 text-xs" />
            </label>
            <label v-if="tier.id !== 'free'" class="text-xs text-gray-600 dark:text-dark-300">
              <span class="block truncate">{{ t('slots.entryFee') }}</span>
              <input v-model.number="tier.cost" type="number" min="0.01" max="10000" step="0.01" required :disabled="saving" class="input mt-1 w-full !px-2.5 !py-1.5 text-xs" />
            </label>
            <label v-else class="text-xs text-gray-600 dark:text-dark-300">
              <span class="block truncate">{{ t('slots.firstReward') }}</span>
              <input v-model.number="tier.first_reward" type="number" min="0.01" max="10000" step="0.01" required :disabled="saving" class="input mt-1 w-full !px-2.5 !py-1.5 text-xs" />
            </label>
            <label class="text-xs text-gray-600 dark:text-dark-300">
              <span class="block truncate">{{ t('slots.bombRate') }}</span>
              <input :value="rate(tier.bomb_rate)" type="number" min="0" max="100" step="0.01" required :disabled="saving" class="input mt-1 w-full !px-2.5 !py-1.5 text-xs" @input="tier.bomb_rate = inputNumber($event) / 100" />
            </label>
            <label v-for="(_, i) in tier.streak_bonuses" :key="i" class="text-xs text-gray-600 dark:text-dark-300">
              <span class="block truncate">{{ t('slots.streakBonus', { count: [3,5,7][i], amount: '' }) }}</span>
              <input v-model.number="tier.streak_bonuses[i]" type="number" min="0" max="10000" step="0.01" required :disabled="saving" class="input mt-1 w-full !px-2.5 !py-1.5 text-xs" />
            </label>
          </div>

          <div class="grid grid-cols-2 gap-2 sm:grid-cols-4 lg:grid-cols-7">
            <div v-for="outcome in tier.outcomes" :key="outcome.id" class="rounded-lg border border-gray-100 bg-gray-50/70 p-2 dark:border-dark-700 dark:bg-dark-800/50">
              <div class="mb-1.5 flex items-center justify-between gap-1">
                <span class="text-xs font-medium text-gray-800 dark:text-gray-200">{{ t(`slots.${outcome.id}`) }}</span>
                <span class="text-[11px] text-gray-400">%</span>
              </div>
              <input
                :value="outcome.probability / 100"
                :aria-label="`${t(`slots.${outcome.id}`)} ${t('slots.probabilityInput')}`"
                type="number"
                min="0"
                max="100"
                step="0.01"
                required
                :disabled="saving"
                class="input w-full !px-2 !py-1 text-xs"
                @input="outcome.probability = Math.round(inputNumber($event) * 100)"
              />
              <div class="mt-1.5">
                <div v-if="outcome.kind === 'win'" class="flex items-center gap-1">
                  <span class="text-[11px] text-gray-400">$</span>
                  <input
                    v-model.number="outcome.reward"
                    :aria-label="`${t(`slots.${outcome.id}`)} ${t('slots.rewardInput')}`"
                    type="number"
                    min="0.01"
                    max="10000"
                    step="0.01"
                    required
                    :disabled="saving"
                    class="input w-full !px-2 !py-1 text-xs"
                  />
                </div>
                <span v-else class="block py-1 text-[11px] text-gray-400">
                  {{ outcome.kind === 'bomb' ? t('slots.bombPrize') : outcome.kind === 'refund' ? t('slots.refundPrize') : '—' }}
                </span>
              </div>
            </div>
          </div>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-3">
          <p class="text-xs leading-relaxed text-gray-500 dark:text-dark-400">{{ t('slots.resetRule') }} {{ t('slots.streakRule') }}</p>
          <button type="submit" class="btn btn-primary" :disabled="saving">{{ saving ? t('slots.loading') : t('slots.save') }}</button>
        </div>
      </form>
    </div>
  </AppLayout>
</template>
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Toggle from '@/components/common/Toggle.vue'
import { slotsAPI, type SlotConfig, type SlotStats, type SlotStatsRange, type SlotTier, type SlotUserStats } from '@/api/slots'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t, locale } = useI18n(), app = useAppStore()
const config = ref<SlotConfig | null>(null), stats = ref<SlotStats | null>(null)
const loading = ref(false), statsLoading = ref(false), saving = ref(false), error = ref('')
const statsRange = ref<SlotStatsRange>('today')
const activeTab = ref<'tierBreakdown' | 'dailyBreakdown' | 'leaderboard'>('tierBreakdown')
const boardMode = ref<'winners' | 'contributors'>('winners')
const rangeOptions: SlotStatsRange[] = ['today', '7d', '30d', 'all']
const detailTabs = ['tierBreakdown', 'dailyBreakdown', 'leaderboard'] as const

const money = (v: number) => new Intl.NumberFormat(locale.value, { style: 'currency', currency: 'USD', maximumFractionDigits: 4 }).format(v)
const signedMoney = (v: number) => (v > 0 ? `+${money(v)}` : v < 0 ? `-${money(Math.abs(v))}` : money(0))
const netTextClass = (v: number) => (v > 0 ? 'text-emerald-600 dark:text-emerald-400' : v < 0 ? 'text-rose-600 dark:text-rose-400' : 'text-gray-900 dark:text-white')
const netCardClass = (v: number) => (v > 0 ? 'border-emerald-200 bg-emerald-50/60 dark:border-emerald-900/50 dark:bg-emerald-950/20' : v < 0 ? 'border-rose-200 bg-rose-50/60 dark:border-rose-900/50 dark:bg-rose-950/20' : 'border-gray-200 bg-gray-50/70 dark:border-dark-700 dark:bg-dark-800/50')
const netBadgeClass = (v: number) => (v >= 0 ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/60 dark:text-emerald-300' : 'bg-rose-100 text-rose-700 dark:bg-rose-900/60 dark:text-rose-300')

const rangeLabel = computed(() => {
  if (!stats.value) return ''
  if (!stats.value.start_date || stats.value.start_date === stats.value.end_date) return stats.value.end_date || stats.value.today
  return `${stats.value.start_date} ~ ${stats.value.end_date}`
})
const leaderboardRows = computed(() => {
  if (!stats.value) return []
  return boardMode.value === 'winners' ? stats.value.top_winners : stats.value.top_contributors
})
const displayUser = (row: SlotUserStats) => row.username || row.email || `#${row.user_id}`
const inputNumber = (event: Event) => Number((event.target as HTMLInputElement).value)
const rate = (v: number) => Number((v * 100).toFixed(4))
const total = (tier: SlotTier) => tier.outcomes.reduce((sum, o) => sum + o.probability, 0)
const validMoney = (v: number) => Number.isFinite(v) && v >= 0 && v <= 10000 && Math.abs(v * 100 - Math.round(v * 100)) < 0.000001
function bombRange(tier: SlotTier) {
  const min = tier.outcomes.find(o => o.kind === 'bomb')?.probability ?? 0
  const miss = tier.outcomes.find(o => o.kind === 'miss')?.probability ?? 0
  return { min, max: Math.min(10000, min + miss) }
}
function setHighBomb(tier: SlotTier, event: Event) {
  const input = event.target as HTMLInputElement
  tier.high_balance_bomb_probability = input.value === '' ? undefined : Math.round(input.valueAsNumber * 100)
}
function validHighBomb(tier: SlotTier) {
  const value = tier.high_balance_bomb_probability
  const { min, max } = bombRange(tier)
  return value == null || (Number.isInteger(value) && value >= min && value <= max)
}
function toggleHighBalance(enabled: boolean) {
  const c = config.value
  if (!c) return
  c.high_balance_enabled = enabled
  if (enabled) return
  // An unfinished input must not block saving after the controls collapse.
  if (!validMoney(c.high_balance_threshold) || c.high_balance_threshold <= 0) c.high_balance_threshold = 200
  for (const tier of c.tiers) {
    if (!validHighBomb(tier)) tier.high_balance_bomb_probability = undefined
  }
}

async function load() {
  if (saving.value) return
  loading.value = true; error.value = ''
  try {
    const [c, s] = await Promise.all([slotsAPI.config(), slotsAPI.stats(statsRange.value)])
    config.value = c; stats.value = s
  } catch (e) { error.value = extractApiErrorMessage(e, t('slots.loadFailed')) }
  finally { loading.value = false }
}
async function refreshStats() {
  if (statsLoading.value || loading.value) return
  statsLoading.value = true; error.value = ''
  try { stats.value = await slotsAPI.stats(statsRange.value) }
  catch (e) { error.value = extractApiErrorMessage(e, t('slots.loadFailed')) }
  finally { statsLoading.value = false }
}
async function changeRange(range: SlotStatsRange) {
  if (statsRange.value === range && stats.value) return
  statsRange.value = range
  await refreshStats()
}
async function save() {
  if (!config.value || saving.value) return
  const { high_balance_enabled, high_balance_threshold, tiers } = config.value
  if (high_balance_enabled && (!validMoney(high_balance_threshold) || high_balance_threshold <= 0 || !tiers.every(validHighBomb))) {
    error.value = t('slots.invalidHighBalance')
    return
  }
  if (config.value.tiers.some(tier => !Number.isInteger(tier.daily_limit) || tier.daily_limit < 1 || tier.daily_limit > 100 || !Number.isFinite(tier.bomb_rate) || tier.bomb_rate < 0 || tier.bomb_rate > 1 || ![tier.cost, tier.first_reward, ...tier.streak_bonuses, ...tier.outcomes.map(o => o.reward)].every(validMoney) || total(tier) !== 10000 || tier.outcomes.some(o => !Number.isInteger(o.probability) || o.probability < 0 || o.probability > 10000))) { error.value = t('slots.invalidConfig'); return }
  saving.value = true; error.value = ''
  try { config.value = await slotsAPI.saveConfig(config.value); app.showSuccess(t('slots.saved')) }
  catch (e) { error.value = extractApiErrorMessage(e, t('slots.saveFailed')) }
  finally { saving.value = false }
}
onMounted(load)
</script>
