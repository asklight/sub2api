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
        <div class="card flex flex-wrap items-center justify-between gap-3 px-5 py-4">
          <div class="space-y-0.5">
            <div class="font-medium text-gray-900 dark:text-white">{{ t('slots.enable') }}</div>
            <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('slots.configHint') }}</p>
          </div>
          <div class="flex items-center gap-3">
            <Toggle v-model="config.enabled" :disabled="saving" />
            <button type="submit" class="btn btn-primary btn-sm" :disabled="saving">{{ saving ? t('slots.loading') : t('slots.save') }}</button>
          </div>
          <div class="w-full space-y-2 border-t border-gray-100 pt-3.5 dark:border-dark-700">
            <div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
              <span class="text-sm font-medium text-gray-900 dark:text-white">{{ t('slots.balanceTiers') }}</span>
              <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('slots.balanceRulesHint') }}</span>
            </div>
            <div class="space-y-2 xl:space-y-0 xl:overflow-x-auto xl:rounded-lg xl:border xl:border-gray-200 dark:xl:border-dark-700">
              <div class="grid grid-cols-[minmax(0,1fr)_92px_92px] gap-1 px-2.5 py-1 text-[10px] font-medium text-gray-500 xl:hidden dark:text-dark-400">
                <span>{{ t('slots.ruleMatrixTier') }}</span>
                <span>{{ t('slots.balanceProbabilityShort') }}</span>
                <span>{{ t('slots.balanceRateShort') }}</span>
              </div>
              <div class="hidden min-w-[920px] bg-gray-50 text-[11px] font-medium text-gray-500 xl:block dark:bg-dark-800 dark:text-dark-400">
                <div class="grid grid-cols-[minmax(160px,0.9fr)_minmax(130px,0.75fr)_repeat(3,minmax(168px,1fr))] items-center gap-x-2.5 px-2.5 py-1.5">
                  <span>{{ t('slots.ruleMatrixRule') }}</span>
                  <span>{{ t('slots.ruleMatrixBalance') }}</span>
                  <span v-for="tier in config.tiers" :key="tier.id" class="text-center">{{ t(`slots.${tier.id}`) }}</span>
                </div>
                <div class="grid grid-cols-[minmax(160px,0.9fr)_minmax(130px,0.75fr)_repeat(3,minmax(168px,1fr))] gap-x-2.5 border-t border-gray-100 px-2.5 pb-1.5 dark:border-dark-700">
                  <span />
                  <span />
                  <div v-for="tier in config.tiers" :key="tier.id" class="grid grid-cols-2 gap-1.5 text-center">
                    <span>{{ t('slots.balanceProbabilityShort') }}</span>
                    <span>{{ t('slots.balanceRateShort') }}</span>
                  </div>
                </div>
              </div>
              <div
                v-for="rule in balanceRules"
                :key="rule.id"
                class="rounded-lg border border-gray-200 p-2.5 xl:grid xl:min-w-[920px] xl:grid-cols-[minmax(160px,0.9fr)_minmax(130px,0.75fr)_repeat(3,minmax(168px,1fr))] xl:items-start xl:gap-x-2.5 xl:rounded-none xl:border-0 xl:border-t xl:border-gray-100 xl:p-0 xl:px-2.5 xl:py-3 dark:border-dark-700 dark:xl:border-t-dark-700"
              >
                <div class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1.5 xl:block">
                  <div class="flex items-center gap-2">
                    <Toggle
                      :model-value="ruleEnabled(rule.id)"
                      :aria-label="t('slots.balanceRuleSwitch', { rule: t(rule.labelKey) })"
                      :disabled="saving"
                      @update:model-value="toggleRule(rule.id, $event)"
                    />
                    <span class="text-xs font-medium text-gray-800 dark:text-gray-200">{{ t(rule.labelKey) }}</span>
                  </div>
                  <p v-if="!ruleEnabled(rule.id)" class="text-[11px] text-gray-400 xl:mt-1">{{ t('slots.balanceRuleDisabled') }}</p>
                  <div v-else-if="rule.id === 'low'" class="flex items-center gap-1.5 xl:mt-1.5">
                    <div>
                      <label class="text-[11px] text-gray-500 dark:text-dark-400" for="low_balance_reward_multiplier">{{ t('slots.ruleMatrixMultiplier') }}</label>
                      <input
                        id="low_balance_reward_multiplier"
                        name="low_balance_reward_multiplier"
                        :value="multiplierInput"
                        type="number"
                        min="1"
                        max="10"
                        step="0.01"
                        required
                        :disabled="saving"
                        :aria-invalid="!validMultiplier(config.low_balance_reward_multiplier)"
                        class="input mt-0.5 w-16 !px-1.5 !py-1 text-xs"
                        @input="setMultiplier($event)"
                      />
                      <p v-if="!validMultiplier(config.low_balance_reward_multiplier)" class="mt-0.5 text-[11px] leading-tight text-red-600 dark:text-red-400">{{ t('slots.multiplierRange') }}</p>
                    </div>
                  </div>
                </div>
                <div v-if="ruleEnabled(rule.id)" class="mt-1.5 min-w-0 space-y-0.5 xl:mt-0">
                  <label class="block text-[11px] text-gray-500 xl:hidden dark:text-dark-400">{{ t('slots.thresholdInput') }}</label>
                  <div class="flex items-center gap-1.5">
                    <span class="shrink-0 text-[11px] text-gray-400">$</span>
                    <input
                      :name="`${rule.id}_balance_threshold`"
                      :value="thresholdInput(rule.id)"
                      type="number"
                      min="0.01"
                      max="10000"
                      step="0.01"
                      :disabled="saving"
                      :aria-invalid="invalidThreshold(rule.id)"
                      class="input min-w-0 w-full !px-1.5 !py-1 text-xs"
                      @input="setThreshold(rule.id, $event)"
                    />
                  </div>
                  <p class="min-h-[14px] text-[10px] leading-tight" :class="thresholdError(rule.id) ? 'text-red-600 dark:text-red-400' : 'text-gray-500 dark:text-dark-400'">
                    {{ thresholdError(rule.id) || ruleRange(rule.id) }}
                  </p>
                </div>
                <p v-else class="mt-1 text-[11px] text-gray-400 xl:mt-0">—</p>
                <template v-if="ruleEnabled(rule.id)">
                  <div v-for="tier in config.tiers" :key="tier.id" class="mt-1 min-w-0 xl:mt-0">
                    <div class="grid grid-cols-[minmax(0,1fr)_92px_92px] items-center gap-1 xl:grid-cols-2 xl:gap-1.5">
                      <span class="truncate text-xs text-gray-700 xl:hidden dark:text-gray-200">{{ t(`slots.${tier.id}`) }}</span>
                      <input
                        :name="`${rule.id}_bomb_${tier.id}`"
                        :value="probabilityInput(tier, rule.id)"
                        :placeholder="inheritPlaceholder(rule.id, tier, 'probability')"
                        :aria-label="t('slots.balanceProbabilityInput', { tier: t(`slots.${tier.id}`) })"
                        type="number"
                        min="0"
                        :max="bombRange(tier).max / 100"
                        step="0.01"
                        :disabled="saving"
                        :aria-invalid="!validRuleProbability(tier, rule.id)"
                        class="input min-w-0 w-full !px-1 !py-1 text-[11px] xl:!px-1.5"
                        @input="setProbability(tier, rule.id, $event)"
                      />
                      <input
                        :name="`${rule.id}_bomb_rate_${tier.id}`"
                        :value="rateInput(tier, rule.id)"
                        :placeholder="inheritPlaceholder(rule.id, tier, 'rate')"
                        :aria-label="t('slots.balanceRateInput', { tier: t(`slots.${tier.id}`) })"
                        type="number"
                        min="0"
                        max="100"
                        step="0.01"
                        :disabled="saving"
                        :aria-invalid="!validRuleRate(tier, rule.id)"
                        class="input min-w-0 w-full !px-1 !py-1 text-[11px] xl:!px-1.5"
                        @input="setRate(tier, rule.id, $event)"
                      />
                    </div>
                    <p v-if="ruleTierError(tier, rule.id)" class="mt-0.5 text-[10px] leading-tight text-red-600 dark:text-red-400">{{ ruleTierError(tier, rule.id) }}</p>
                  </div>
                </template>
              </div>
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

type BalanceRuleId = 'low' | 'high' | 'super'
const { t, locale } = useI18n(), app = useAppStore()
const config = ref<SlotConfig | null>(null), stats = ref<SlotStats | null>(null)
const loading = ref(false), statsLoading = ref(false), saving = ref(false), error = ref('')
const statsRange = ref<SlotStatsRange>('today')
const activeTab = ref<'tierBreakdown' | 'dailyBreakdown' | 'leaderboard'>('tierBreakdown')
const boardMode = ref<'winners' | 'contributors'>('winners')
const rangeOptions: SlotStatsRange[] = ['today', '7d', '30d', 'all']
const detailTabs = ['tierBreakdown', 'dailyBreakdown', 'leaderboard'] as const
const balanceRules: Array<{ id: BalanceRuleId; labelKey: string }> = [
  { id: 'low', labelKey: 'slots.lowBalance' },
  { id: 'high', labelKey: 'slots.highBalance' },
  { id: 'super', labelKey: 'slots.superBalance' }
]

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
const inputNumber = (event: Event) => {
  const input = event.target as HTMLInputElement
  return /^\d+(?:\.\d{1,2})?$/.test(input.value) ? input.valueAsNumber : Number.NaN
}
const rate = (v: number) => Number((v * 100).toFixed(4))
function rateInput(tier: SlotTier, id: BalanceRuleId) {
  const value = tier[`${id}_balance_bomb_rate` as 'low_balance_bomb_rate' | 'high_balance_bomb_rate' | 'super_balance_bomb_rate']
  return value == null ? '' : Number((value * 100).toFixed(6))
}
const numberInput = (v: number) => Number(v.toFixed(2))
const total = (tier: SlotTier) => tier.outcomes.reduce((sum, o) => sum + o.probability, 0)
const validMoney = (v: number) => Number.isFinite(v) && v >= 0 && v <= 10000 && Math.abs(v * 100 - Math.round(v * 100)) < 0.000001
const validThreshold = (v: number) => validMoney(v) && v >= 0.01
const validMultiplier = (v: number) => Number.isFinite(v) && v >= 1 && v <= 10 && Math.abs(v * 100 - Math.round(v * 100)) < 0.000001
const multiplierInput = computed(() => {
  const value = config.value?.low_balance_reward_multiplier
  return value == null || Number.isNaN(value) ? '' : numberInput(value)
})
const decimalInput = (value: string) => (/^\d+(?:\.\d{1,2})?$/.test(value) ? Number(value) : Number.NaN)
function bombRange(tier: SlotTier) {
  const min = tier.outcomes.find(o => o.kind === 'bomb')?.probability ?? 0
  const miss = tier.outcomes.find(o => o.kind === 'miss')?.probability ?? 0
  return { min, max: Math.min(10000, min + miss) }
}
function ruleEnabled(id: BalanceRuleId) {
  return !!config.value?.[`${id}_balance_enabled`]
}
function threshold(id: BalanceRuleId) {
  return config.value?.[`${id}_balance_threshold`]
}
function thresholdDefault(id: BalanceRuleId) {
  return { low: 50, high: 200, super: 500 }[id]
}
function thresholdInput(id: BalanceRuleId) {
  const value = threshold(id)
  return value == null || Number.isNaN(value) ? '' : numberInput(value)
}
function setThreshold(id: BalanceRuleId, event: Event) {
  const c = config.value
  const input = event.target as HTMLInputElement
  if (!c) return
  c[`${id}_balance_threshold`] = input.value === '' ? Number.NaN : decimalInput(input.value)
}
function probabilityField(id: BalanceRuleId) {
  return `${id}_balance_bomb_probability` as `${BalanceRuleId}_balance_bomb_probability`
}
function rateField(id: BalanceRuleId) {
  return `${id}_balance_bomb_rate` as `${BalanceRuleId}_balance_bomb_rate`
}
function probabilityInput(tier: SlotTier, id: BalanceRuleId) {
  const value = tier[probabilityField(id)]
  return value == null ? '' : value / 100
}
function setProbability(tier: SlotTier, id: BalanceRuleId, event: Event) {
  const input = event.target as HTMLInputElement
  tier[probabilityField(id)] = input.value === '' ? undefined : Math.round(decimalInput(input.value) * 100)
}
function setRate(tier: SlotTier, id: BalanceRuleId, event: Event) {
  const input = event.target as HTMLInputElement
  tier[rateField(id)] = input.value === '' ? undefined : decimalInput(input.value) / 100
}
function validRuleProbability(tier: SlotTier, id: BalanceRuleId) {
  const value = tier[probabilityField(id)]
  const { max } = bombRange(tier)
  return value == null || (Number.isInteger(value) && value >= 0 && value <= max)
}
function validRuleRate(tier: SlotTier, id: BalanceRuleId) {
  const value = tier[rateField(id)]
  return value == null || (Number.isFinite(value) && value >= 0 && value <= 1)
}
function thresholdOrderError(id: BalanceRuleId) {
  if (!ruleEnabled(id)) return ''
  const value = threshold(id) ?? Number.NaN
  if (!validThreshold(value)) return ''
  const enabled = balanceRules.filter(rule => ruleEnabled(rule.id))
  const index = balanceRules.findIndex(rule => rule.id === id)
  for (const other of enabled) {
    const otherIndex = balanceRules.findIndex(rule => rule.id === other.id)
    if (otherIndex >= index) continue
    const otherValue = threshold(other.id) ?? Number.NaN
    if (validThreshold(otherValue) && value <= otherValue) return t('slots.invalidThresholdOrder')
  }
  for (const other of enabled) {
    const otherIndex = balanceRules.findIndex(rule => rule.id === other.id)
    if (otherIndex <= index) continue
    const otherValue = threshold(other.id) ?? Number.NaN
    if (validThreshold(otherValue) && value >= otherValue) return t('slots.invalidThresholdOrder')
  }
  return ''
}
function thresholdError(id: BalanceRuleId) {
  if (!ruleEnabled(id)) return ''
  if (!validThreshold(threshold(id) ?? Number.NaN)) return t('slots.thresholdRange')
  return thresholdOrderError(id)
}
function invalidThreshold(id: BalanceRuleId) {
  return (ruleEnabled(id) && !validThreshold(threshold(id) ?? Number.NaN)) || thresholdOrderError(id) !== ''
}
function ruleTierError(tier: SlotTier, id: BalanceRuleId) {
  if (!ruleEnabled(id)) return ''
  if (!validRuleProbability(tier, id)) return t('slots.probabilityRange', { max: bombRange(tier).max / 100 })
  if (!validRuleRate(tier, id)) return t('slots.bombRateRange')
  return ''
}
function ruleRange(id: BalanceRuleId) {
  const c = config.value
  if (!c || !ruleEnabled(id) || thresholdOrderError(id)) return ''
  const value = threshold(id) ?? Number.NaN
  if (!validThreshold(value)) return t('slots.rangeUnset')
  const amount = money(value)
  if (id === 'low') return t('slots.rangeLess', { amount })
  if (id === 'super') return t('slots.rangeGreater', { amount })
  const superRule = ruleEnabled('super') && validThreshold(c.super_balance_threshold) ? c.super_balance_threshold : null
  if (superRule != null && superRule > value) return t('slots.rangeBetween', { min: amount, max: money(superRule) })
  return t('slots.rangeGreater', { amount })
}
function inheritPlaceholder(id: BalanceRuleId, tier: SlotTier, field: 'probability' | 'rate') {
  if (field === 'probability') {
    const high = ruleEnabled('high') ? tier.high_balance_bomb_probability : undefined
    const inherited = id === 'super' && ruleEnabled('high') ? high ?? bombRange(tier).min : bombRange(tier).min
    return t('slots.inheritPlaceholder', { value: inherited / 100 })
  }
  const high = ruleEnabled('high') ? tier.high_balance_bomb_rate : undefined
  const inherited = id === 'super' && ruleEnabled('high') ? high ?? tier.bomb_rate : tier.bomb_rate
  return t('slots.inheritPlaceholder', { value: rate(inherited) })
}
function setMultiplier(event: Event) {
  if (!config.value) return
  const input = event.target as HTMLInputElement
  config.value.low_balance_reward_multiplier = input.value === '' ? Number.NaN : decimalInput(input.value)
}
function toggleRule(id: BalanceRuleId, enabled: boolean) {
  const c = config.value
  if (!c) return
  c[`${id}_balance_enabled`] = enabled
  if (enabled) return
  if (id === 'low' && !validMultiplier(c.low_balance_reward_multiplier)) c.low_balance_reward_multiplier = 1.2
  if (!validThreshold(c[`${id}_balance_threshold`])) c[`${id}_balance_threshold`] = thresholdDefault(id)
  for (const tier of c.tiers) {
    if (!validRuleProbability(tier, id)) tier[probabilityField(id)] = undefined
    if (!validRuleRate(tier, id)) tier[rateField(id)] = undefined
  }
}
function cloneConfig(c: SlotConfig): SlotConfig {
  return {
    enabled: c.enabled,
    low_balance_enabled: c.low_balance_enabled,
    low_balance_threshold: c.low_balance_threshold,
    high_balance_enabled: c.high_balance_enabled,
    high_balance_threshold: c.high_balance_threshold,
    super_balance_enabled: c.super_balance_enabled,
    super_balance_threshold: c.super_balance_threshold,
    low_balance_reward_multiplier: c.low_balance_reward_multiplier,
    tiers: c.tiers.map(tier => ({
      id: tier.id,
      cost: tier.cost,
      daily_limit: tier.daily_limit,
      bomb_rate: tier.bomb_rate,
      low_balance_bomb_probability: tier.low_balance_bomb_probability,
      high_balance_bomb_probability: tier.high_balance_bomb_probability,
      super_balance_bomb_probability: tier.super_balance_bomb_probability,
      low_balance_bomb_rate: tier.low_balance_bomb_rate,
      high_balance_bomb_rate: tier.high_balance_bomb_rate,
      super_balance_bomb_rate: tier.super_balance_bomb_rate,
      first_reward: tier.first_reward,
      streak_bonuses: [...tier.streak_bonuses],
      outcomes: tier.outcomes.map(outcome => ({ ...outcome }))
    }))
  }
}
function normalizedConfig(c: SlotConfig): SlotConfig {
  const next = cloneConfig(c)
  next.low_balance_enabled = next.low_balance_enabled ?? false
  next.high_balance_enabled = next.high_balance_enabled ?? false
  next.super_balance_enabled = next.super_balance_enabled ?? false
  next.low_balance_threshold = next.low_balance_threshold ?? thresholdDefault('low')
  next.high_balance_threshold = next.high_balance_threshold ?? thresholdDefault('high')
  next.super_balance_threshold = next.super_balance_threshold ?? thresholdDefault('super')
  next.low_balance_reward_multiplier = next.low_balance_reward_multiplier ?? 1.2
  if (!next.low_balance_enabled && !validMultiplier(next.low_balance_reward_multiplier)) {
    next.low_balance_reward_multiplier = 1.2
  }
  for (const tier of next.tiers) {
    for (const id of ['low', 'high', 'super'] as BalanceRuleId[]) {
      const probability = tier[probabilityField(id)]
      if (probability != null && !Number.isInteger(probability)) tier[probabilityField(id)] = Math.round(probability)
    }
    if (tier.low_balance_bomb_rate == null) delete tier.low_balance_bomb_rate
    if (tier.high_balance_bomb_rate == null) delete tier.high_balance_bomb_rate
    if (tier.super_balance_bomb_rate == null) delete tier.super_balance_bomb_rate
  }
  return next
}

async function load() {
  if (saving.value) return
  loading.value = true; error.value = ''
  try {
    const [c, s] = await Promise.all([slotsAPI.config(), slotsAPI.stats(statsRange.value)])
    config.value = normalizedConfig(c); stats.value = s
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
  const c = config.value
  const tiers = c.tiers
  if (!ruleEnabled('low') && !validMultiplier(c.low_balance_reward_multiplier)) {
    c.low_balance_reward_multiplier = 1.2
  }
  const thresholds: number[] = []
  for (const rule of balanceRules) {
    if (!ruleEnabled(rule.id)) continue
    const value = threshold(rule.id) ?? Number.NaN
    if (!validThreshold(value)) { error.value = t('slots.invalidThresholdOrder'); return }
    thresholds.push(value)
  }
  if (thresholds.some((value, i) => i > 0 && value <= thresholds[i - 1])) {
    error.value = t('slots.invalidThresholdOrder')
    return
  }
  if (ruleEnabled('low') && !validMultiplier(c.low_balance_reward_multiplier)) {
    error.value = t('slots.invalidBalanceRules')
    return
  }
  for (const rule of balanceRules) {
    if (!ruleEnabled(rule.id)) continue
    if (!tiers.every(tier => validRuleProbability(tier, rule.id) && validRuleRate(tier, rule.id))) {
      error.value = t('slots.invalidBalanceRules')
      return
    }
  }
  if (config.value.tiers.some(tier => !Number.isInteger(tier.daily_limit) || tier.daily_limit < 1 || tier.daily_limit > 100 || !Number.isFinite(tier.bomb_rate) || tier.bomb_rate < 0 || tier.bomb_rate > 1 || ![tier.cost, tier.first_reward, ...tier.streak_bonuses, ...tier.outcomes.map(o => o.reward)].every(validMoney) || total(tier) !== 10000 || tier.outcomes.some(o => !Number.isInteger(o.probability) || o.probability < 0 || o.probability > 10000))) { error.value = t('slots.invalidConfig'); return }
  error.value = ''
  saving.value = true
  try {
    const saved = await slotsAPI.saveConfig(cloneConfig(c))
    config.value = normalizedConfig(saved)
    error.value = ''
    app.showSuccess(t('slots.saved'))
  }
  catch (e) { error.value = extractApiErrorMessage(e, t('slots.saveFailed')) }
  finally { saving.value = false }
}
onMounted(load)
</script>
