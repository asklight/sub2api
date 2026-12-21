<template>
  <AppLayout>
    <div class="mx-auto max-w-6xl space-y-5">
      <div v-if="error" role="alert" class="card flex flex-col gap-3 p-4 text-sm text-red-600 dark:text-red-400 sm:flex-row sm:items-center sm:justify-between">
        <p>{{ error }}</p>
        <button type="button" class="btn btn-secondary btn-sm shrink-0" :disabled="loading" @click="refresh(true)">{{ t('relief.retry') }}</button>
      </div>
      <p v-if="loading && !status" role="status" class="py-12 text-center text-sm text-gray-500 dark:text-dark-400">{{ t('relief.loading') }}</p>

      <template v-if="status">
        <div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-end">
          <div class="min-w-0 md:hidden">
            <h1 class="text-xl font-semibold text-gray-900 dark:text-white sm:text-2xl">{{ t('relief.title') }}</h1>
            <p class="mt-1 text-sm text-gray-500 dark:text-dark-400">{{ t('relief.description') }}</p>
          </div>
          <button type="button" class="btn btn-secondary btn-sm shrink-0" :disabled="loading" @click="refresh(true)">{{ t('relief.refresh') }}</button>
        </div>

        <div class="grid gap-5 lg:grid-cols-[minmax(0,1.1fr)_minmax(0,.9fr)]">
          <section class="card order-1 overflow-hidden lg:order-none lg:col-start-1 lg:row-start-1">
            <div class="flex flex-wrap items-start justify-between gap-4 p-5 sm:p-6">
              <div class="min-w-0">
                <p class="text-sm text-gray-500 dark:text-dark-400">{{ t('relief.balance') }}</p>
                <p class="mt-1 text-3xl font-semibold tracking-tight text-primary-600 dark:text-primary-400">{{ money(status.balance) }}</p>
                <p class="mt-2 text-xs leading-relaxed text-gray-500 dark:text-dark-400">
                  {{ t('relief.relevanceHint') }}
                </p>
              </div>
              <span
                class="rounded-full px-3 py-1 text-xs font-medium"
                :class="status.eligible
                  ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/20 dark:text-emerald-300'
                  : 'bg-amber-50 text-amber-700 dark:bg-amber-900/20 dark:text-amber-300'"
              >
                {{ status.eligible ? t('relief.eligibleNow') : t('relief.notEligible') }}
              </span>
            </div>

            <div v-if="status.active" class="border-t border-gray-100 px-5 py-4 dark:border-dark-700 sm:px-6">
              <p class="text-xs text-gray-500 dark:text-dark-400">{{ t('relief.remaining') }}</p>
              <p class="mt-1 text-2xl font-semibold tabular-nums text-primary-600 dark:text-primary-400">{{ money(centsToUsd(status.active.remaining_cents)) }}</p>
              <a href="#relief-repayment" class="mt-2 inline-flex text-sm font-medium text-primary-600 hover:text-primary-700 dark:text-primary-400 dark:hover:text-primary-300">{{ t('relief.goRepay') }}</a>
            </div>

            <div v-if="!status.eligible && status.reason !== 'active'" role="status" class="px-5 pb-5 sm:px-6">
              <p class="rounded-xl bg-amber-50 px-4 py-3 text-sm leading-relaxed text-amber-800 dark:bg-amber-900/20 dark:text-amber-200">
                {{ ineligibleReason }}
              </p>
              <p v-if="status.next_eligible_at" class="mt-2 text-xs text-gray-500 dark:text-dark-400">
                {{ t('relief.nextEligible', { time: dateTime(status.next_eligible_at) }) }}
              </p>
            </div>

            <div v-if="status.eligible" class="space-y-4 border-t border-gray-100 px-5 py-5 dark:border-dark-700 sm:px-6">
              <dl class="grid gap-x-6 gap-y-3 text-sm sm:grid-cols-2">
                <div class="flex items-baseline justify-between gap-3">
                  <dt class="text-gray-500 dark:text-dark-400">{{ t('relief.principal') }}</dt>
                  <dd class="font-semibold tabular-nums text-gray-900 dark:text-white">{{ money(centsToUsd(status.config.principal_cents)) }}</dd>
                </div>
                <div class="flex items-baseline justify-between gap-3">
                  <dt class="text-gray-500 dark:text-dark-400">{{ t('relief.disbursementInterest') }}</dt>
                  <dd class="font-semibold tabular-nums text-gray-900 dark:text-white">
                    {{ money(centsToUsd(status.interest_cents)) }}
                    <span class="ml-1 text-xs font-normal text-gray-500 dark:text-dark-400">({{ percent(status.config.interest_bps) }})</span>
                  </dd>
                </div>
                <div class="flex items-baseline justify-between gap-3">
                  <dt class="text-gray-500 dark:text-dark-400">{{ t('relief.totalRepayment') }}</dt>
                  <dd class="font-semibold tabular-nums text-primary-600 dark:text-primary-400">{{ money(centsToUsd(status.total_cents)) }}</dd>
                </div>
                <div class="flex items-baseline justify-between gap-3">
                  <dt class="text-gray-500 dark:text-dark-400">{{ t('relief.termDays') }}</dt>
                  <dd class="font-medium text-gray-900 dark:text-white">{{ t('relief.days', { count: status.config.term_days }) }}</dd>
                </div>
                <div class="flex items-baseline justify-between gap-3 sm:col-span-2">
                  <dt class="text-gray-500 dark:text-dark-400">{{ t('relief.estimatedDue') }}</dt>
                  <dd class="font-medium text-gray-900 dark:text-white">{{ dateTime(previewDueAt) }}</dd>
                </div>
              </dl>
              <div class="flex flex-wrap items-center gap-3">
                <button type="button" class="btn btn-primary" :disabled="busy || loading || borrowCommitted" @click="openBorrowWithRefresh">{{ t('relief.borrowAction') }}</button>
                <p v-if="borrowCommitted" role="alert" class="text-xs text-amber-700 dark:text-amber-300">{{ t('relief.borrowCommittedRefresh') }}</p>
              </div>
              <div v-if="unresolvedBorrow" class="rounded-xl border border-amber-200 bg-amber-50 p-3 dark:border-amber-800/60 dark:bg-amber-900/20" role="status">
                <p class="text-xs leading-relaxed text-amber-800 dark:text-amber-200">{{ t('relief.uncertainBanner') }}</p>
                <div class="mt-2 flex flex-wrap gap-2">
                  <button type="button" class="btn btn-primary btn-sm" :disabled="busy || loading" @click="reviewPendingBorrow">{{ t('relief.reviewRetry') }}</button>
                  <button type="button" class="btn btn-secondary btn-sm" :disabled="busy || loading" @click="refresh(true)">{{ t('relief.verify') }}</button>
                </div>
              </div>
            </div>
          </section>

          <section v-if="status.active" id="relief-repayment" class="card order-2 scroll-mt-4 p-5 sm:p-6 lg:order-none lg:col-span-2" data-testid="active-loan">
            <div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
              <div>
                <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('relief.activeTitle') }}</h2>
                <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ t('relief.loanId') }} #{{ status.active.id }}</p>
              </div>
              <span
                class="self-start rounded-full px-3 py-1 text-xs font-medium"
                :class="status.active.overdue || isOverdue
                  ? 'bg-red-50 text-red-700 dark:bg-red-900/20 dark:text-red-300'
                  : 'bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300'"
              >
                {{ status.active.overdue || isOverdue ? t('relief.overdue') : t('relief.statusActive') }}
              </span>
            </div>

            <div class="mt-4 h-2 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700" role="progressbar" :aria-valuenow="repayPercent" aria-valuemin="0" aria-valuemax="100">
              <div class="h-full rounded-full bg-primary-500 transition-all" :style="{ width: `${repayPercent}%` }" />
            </div>
            <div class="mt-1.5 flex justify-between text-xs text-gray-500 dark:text-dark-400">
              <span>{{ t('relief.progress') }}</span>
              <span>{{ repayPercent }}%</span>
            </div>

            <dl class="mt-4 grid gap-x-6 gap-y-3 text-sm sm:grid-cols-2 lg:grid-cols-4">
              <div><dt class="text-gray-500 dark:text-dark-400">{{ t('relief.principal') }}</dt><dd class="mt-1 font-semibold tabular-nums text-gray-900 dark:text-white">{{ money(centsToUsd(status.active.principal_cents)) }}</dd></div>
              <div><dt class="text-gray-500 dark:text-dark-400">{{ t('relief.interest') }}</dt><dd class="mt-1 font-semibold tabular-nums text-gray-900 dark:text-white">{{ money(centsToUsd(status.active.interest_cents)) }}</dd></div>
              <div><dt class="text-gray-500 dark:text-dark-400">{{ t('relief.snapshotRate') }}</dt><dd class="mt-1 font-semibold tabular-nums text-gray-900 dark:text-white">{{ percent(status.active.interest_bps) }}</dd></div>
              <div><dt class="text-gray-500 dark:text-dark-400">{{ t('relief.loanReserve') }}</dt><dd class="mt-1 font-semibold tabular-nums text-gray-900 dark:text-white">{{ money(centsToUsd(status.active.reserve_cents)) }}</dd></div>
              <div><dt class="text-gray-500 dark:text-dark-400">{{ t('relief.paid') }}</dt><dd class="mt-1 font-semibold tabular-nums text-gray-900 dark:text-white">{{ money(centsToUsd(status.active.paid_cents)) }}</dd></div>
              <div><dt class="text-gray-500 dark:text-dark-400">{{ t('relief.remaining') }}</dt><dd class="mt-1 font-semibold tabular-nums text-primary-600 dark:text-primary-400">{{ money(centsToUsd(status.active.remaining_cents)) }}</dd></div>
              <div><dt class="text-gray-500 dark:text-dark-400">{{ t('relief.dueAt') }}</dt><dd class="mt-1 font-medium text-gray-900 dark:text-white">{{ dateTime(status.active.due_at) }}</dd></div>
              <div><dt class="text-gray-500 dark:text-dark-400">{{ t('relief.createdAt') }}</dt><dd class="mt-1 font-medium text-gray-900 dark:text-white">{{ dateTime(status.active.created_at) }}</dd></div>
            </dl>
            <p class="mt-3 rounded-lg bg-gray-50 px-3 py-2 text-xs leading-relaxed text-gray-500 dark:bg-dark-800 dark:text-dark-400">{{ t('relief.snapshotNote') }}</p>

            <form class="mt-4 border-t border-gray-100 pt-4 dark:border-dark-700" @submit.prevent="openRepay">
              <label for="relief-repay-amount" class="text-sm font-medium text-gray-800 dark:text-dark-200">{{ t('relief.repayAmount') }}</label>
              <div class="mt-2 flex flex-col gap-2 sm:flex-row">
                <div class="relative min-w-0 flex-1">
                  <span class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3 text-sm text-gray-400">$</span>
                  <input
                    id="relief-repay-amount"
                    v-model="repayInput"
                    type="text"
                    inputmode="decimal"
                    autocomplete="off"
                    class="input pl-7 text-base tabular-nums sm:text-sm"
                    :disabled="busy || !!unresolvedRepay || repayCommitted"
                    :aria-invalid="!!repayAmountError"
                    :placeholder="formatUsdInput(repayCapacityCents)"
                  />
                </div>
                <button type="button" class="btn btn-secondary" :disabled="busy || !!unresolvedRepay || repayCommitted" @click="fillFullRepay">{{ t('relief.repayFull') }}</button>
                <button type="submit" class="btn btn-primary" :disabled="busy || loading || !!unresolvedRepay || repayCommitted">{{ busy ? t('relief.submitting') : t('relief.confirmRepay') }}</button>
              </div>
              <p class="mt-1.5 text-xs text-gray-500 dark:text-dark-400">{{ t('relief.repayHint', { amount: money(centsToUsd(repayCapacityCents)) }) }}</p>
              <p v-if="repayAmountError" class="mt-1.5 text-xs text-red-600 dark:text-red-400">{{ repayAmountError }}</p>
              <p v-if="unresolvedRepay" class="mt-1.5 text-xs text-amber-700 dark:text-amber-300">{{ t('relief.repayBlocked') }}</p>
              <p v-if="repayCommitted" role="alert" class="mt-1.5 text-xs text-amber-700 dark:text-amber-300">{{ t('relief.repayCommittedRefresh') }}</p>
            </form>
          </section>

          <section class="card order-3 p-5 sm:p-6 lg:order-none lg:col-start-2 lg:row-start-1">
            <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('relief.rules') }}</h2>
            <ul class="mt-4 space-y-2.5 text-sm leading-relaxed text-gray-700 dark:text-dark-300">
              <li class="flex gap-2"><span class="mt-0.5 text-primary-500">•</span><span>{{ t('relief.ruleBalance') }}</span></li>
              <li class="flex gap-2"><span class="mt-0.5 text-primary-500">•</span><span>{{ t('relief.ruleInterest') }}</span></li>
              <li class="flex gap-2"><span class="mt-0.5 text-primary-500">•</span><span>{{ t('relief.ruleAutoAmount', { reserve: money(centsToUsd(displayReserveCents)) }) }}</span></li>
              <li class="flex gap-2"><span class="mt-0.5 text-primary-500">•</span><span>{{ t('relief.ruleInsufficient') }}</span></li>
              <li class="flex gap-2"><span class="mt-0.5 text-primary-500">•</span><span>{{ t('relief.ruleOnlyBalance') }}</span></li>
              <li class="flex gap-2"><span class="mt-0.5 text-primary-500">•</span><span>{{ t('relief.ruleCooldown') }}</span></li>
            </ul>
            <dl class="mt-4 grid grid-cols-2 gap-x-4 gap-y-3 border-t border-gray-100 pt-4 text-sm dark:border-dark-700">
              <div>
                <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('relief.applicationThreshold') }}</dt>
                <dd class="mt-1 font-medium tabular-nums">{{ money(centsToUsd(status.config.threshold_cents)) }}</dd>
              </div>
              <div>
                <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('relief.minAccountDays') }}</dt>
                <dd class="mt-1 font-medium">{{ t('relief.days', { count: status.config.min_account_days }) }}</dd>
              </div>
              <div>
                <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('relief.cooldownDays') }}</dt>
                <dd class="mt-1 font-medium">{{ t('relief.days', { count: status.config.cooldown_days }) }}</dd>
              </div>
              <div>
                <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('relief.dailyCap') }}</dt>
                <dd class="mt-1 font-medium tabular-nums">{{ money(centsToUsd(status.config.daily_cap_cents)) }}</dd>
              </div>
            </dl>
            <p class="mt-4 text-xs leading-relaxed text-gray-500 dark:text-dark-400">{{ t('relief.siteBalanceHint') }}</p>
          </section>
        </div>

        <section v-if="!status.active" class="card px-5 py-4 text-sm text-gray-500 dark:text-dark-400 sm:px-6">{{ t('relief.noActive') }}</section>

        <section v-if="unresolvedRepay" class="card border-amber-200 bg-amber-50 p-4 dark:border-amber-800/60 dark:bg-amber-900/20" role="status">
          <p class="text-sm leading-relaxed text-amber-800 dark:text-amber-200">{{ t('relief.uncertainRepay', { amount: money(centsToUsd(unresolvedRepay.amountCents)), loan: unresolvedRepay.loanId }) }}</p>
          <div class="mt-3 flex flex-wrap gap-2">
            <button type="button" class="btn btn-primary btn-sm" :disabled="busy || loading" @click="retryRepay">{{ t('relief.retrySame') }}</button>
            <button type="button" class="btn btn-secondary btn-sm" :disabled="busy || loading" @click="verifyUncertain">{{ t('relief.verify') }}</button>
          </div>
        </section>
        <p v-if="repayNotice" role="alert" class="card px-5 py-3 text-sm text-red-600 dark:text-red-400 sm:px-6">{{ repayNotice }}</p>

        <div class="grid gap-5 lg:grid-cols-2">
          <section class="card overflow-hidden">
            <div class="flex items-center justify-between gap-3 border-b border-gray-100 px-5 py-4 dark:border-dark-700">
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('relief.loansTitle') }}</h2>
              <span class="text-xs text-gray-500 dark:text-dark-400">{{ status.loans.length }}</span>
            </div>
            <p v-if="!status.loans.length" class="px-5 py-5 text-sm text-gray-500 dark:text-dark-400">{{ t('relief.loansEmpty') }}</p>
            <div v-else class="max-w-full overflow-x-auto">
              <table class="w-full min-w-[440px] text-left text-sm">
                <thead class="bg-gray-50 text-xs text-gray-500 dark:bg-dark-800 dark:text-dark-400">
                  <tr>
                    <th class="px-4 py-2.5 font-medium">{{ t('relief.loanId') }}</th>
                    <th class="px-4 py-2.5 font-medium">{{ t('relief.principal') }}</th>
                    <th class="px-4 py-2.5 font-medium">{{ t('relief.remaining') }}</th>
                    <th class="px-4 py-2.5 font-medium">{{ t('relief.status') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="loan in status.loans" :key="loan.id" class="border-t border-gray-100 dark:border-dark-700">
                    <td class="px-4 py-3 font-mono text-xs text-gray-600 dark:text-dark-300">#{{ loan.id }}<span class="block text-[11px] text-gray-400">{{ dateTime(loan.created_at) }}</span></td>
                    <td class="px-4 py-3 tabular-nums">{{ money(centsToUsd(loan.principal_cents)) }}</td>
                    <td class="px-4 py-3 tabular-nums">{{ money(centsToUsd(loan.remaining_cents)) }}</td>
                    <td class="px-4 py-3 text-xs text-gray-500 dark:text-dark-400">{{ loanStatusLabel(loan) }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </section>

          <section class="card overflow-hidden">
            <div class="flex items-center justify-between gap-3 border-b border-gray-100 px-5 py-4 dark:border-dark-700">
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('relief.transactionsTitle') }}</h2>
              <span class="text-xs text-gray-500 dark:text-dark-400">{{ status.transactions.length }}</span>
            </div>
            <p v-if="!status.transactions.length" class="px-5 py-5 text-sm text-gray-500 dark:text-dark-400">{{ t('relief.transactionsEmpty') }}</p>
            <div v-else class="max-w-full overflow-x-auto">
              <table class="w-full min-w-[440px] text-left text-sm">
                <thead class="bg-gray-50 text-xs text-gray-500 dark:bg-dark-800 dark:text-dark-400">
                  <tr>
                    <th class="px-4 py-2.5 font-medium">{{ t('relief.kind') }}</th>
                    <th class="px-4 py-2.5 font-medium">{{ t('relief.amount') }}</th>
                    <th class="px-4 py-2.5 font-medium">{{ t('relief.balanceAfter') }}</th>
                    <th class="px-4 py-2.5 font-medium">{{ t('relief.createdAt') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="tx in status.transactions" :key="tx.id" class="border-t border-gray-100 dark:border-dark-700">
                    <td class="px-4 py-3">
                      <span class="font-medium text-gray-800 dark:text-dark-200">{{ txKindLabel(tx.kind) }}</span>
                      <span class="block text-[11px] text-gray-400">#{{ tx.loan_id }}</span>
                    </td>
                    <td class="px-4 py-3 tabular-nums" :class="tx.kind === 'borrow' ? 'text-primary-600 dark:text-primary-400' : 'text-gray-900 dark:text-white'">{{ txSigned(tx) }}</td>
                    <td class="px-4 py-3 tabular-nums">{{ money(tx.balance_after) }}</td>
                    <td class="whitespace-nowrap px-4 py-3 text-xs text-gray-500 dark:text-dark-400">{{ dateTime(tx.created_at) }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </section>
        </div>
      </template>
    </div>

    <BaseDialog :show="showBorrowDialog" :title="t('relief.borrowDialogTitle')" width="normal" :close-on-escape="!busy" :show-close-button="!busy" @close="closeBorrow">
      <div v-if="status" class="space-y-4">
        <p class="text-sm text-gray-500 dark:text-dark-400">{{ t('relief.quote') }}</p>
        <dl class="space-y-2.5 rounded-xl bg-gray-50 p-4 text-sm dark:bg-dark-800">
          <div class="flex justify-between gap-3"><dt class="text-gray-500 dark:text-dark-400">{{ t('relief.principal') }}</dt><dd class="font-semibold tabular-nums text-gray-900 dark:text-white">{{ money(centsToUsd(status.config.principal_cents)) }}</dd></div>
          <div class="flex justify-between gap-3"><dt class="text-gray-500 dark:text-dark-400">{{ t('relief.disbursementInterest') }}</dt><dd class="font-semibold tabular-nums text-gray-900 dark:text-white">{{ money(centsToUsd(status.interest_cents)) }} ({{ percent(status.config.interest_bps) }})</dd></div>
          <div class="flex justify-between gap-3 border-t border-gray-200 pt-2.5 dark:border-dark-700"><dt class="font-medium text-gray-700 dark:text-dark-200">{{ t('relief.totalRepayment') }}</dt><dd class="font-semibold tabular-nums text-primary-600 dark:text-primary-400">{{ money(centsToUsd(status.total_cents)) }}</dd></div>
          <div class="flex justify-between gap-3"><dt class="text-gray-500 dark:text-dark-400">{{ t('relief.termDays') }}</dt><dd class="text-gray-900 dark:text-white">{{ t('relief.days', { count: status.config.term_days }) }}</dd></div>
          <div class="flex justify-between gap-3"><dt class="text-gray-500 dark:text-dark-400">{{ t('relief.loanReserve') }}</dt><dd class="font-semibold tabular-nums text-gray-900 dark:text-white">{{ money(centsToUsd(status.config.reserve_cents)) }}</dd></div>
          <div class="flex justify-between gap-3"><dt class="text-gray-500 dark:text-dark-400">{{ t('relief.estimatedDue') }}</dt><dd class="text-right text-gray-900 dark:text-white">{{ dateTime(previewDueAt) }}</dd></div>
        </dl>
        <ul class="space-y-2 text-xs leading-relaxed text-gray-600 dark:text-dark-300">
          <li>{{ t('relief.ruleInterest') }}</li>
          <li>{{ t('relief.ruleAutoAmount', { reserve: money(centsToUsd(status.config.reserve_cents)) }) }}</li>
          <li>{{ t('relief.ruleInsufficient') }}</li>
          <li>{{ t('relief.ruleOnlyBalance') }}</li>
        </ul>
        <label class="flex cursor-pointer items-start gap-2.5 rounded-xl border border-gray-200 p-3 text-sm leading-relaxed text-gray-700 dark:border-dark-700 dark:text-dark-200">
          <input v-model="consent" type="checkbox" class="mt-1 h-4 w-4 shrink-0 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-600 dark:bg-dark-800" :disabled="busy" />
          <span>{{ t('relief.consent') }}</span>
        </label>
        <div v-if="dialogUncertain" role="alert" class="rounded-lg bg-amber-50 px-3 py-2 text-sm text-amber-800 dark:bg-amber-900/20 dark:text-amber-200">
          <p>{{ retryBorrowNotice || t('relief.uncertainRetry') }}</p>
          <button type="button" class="btn btn-secondary btn-sm mt-2" :disabled="busy" @click="verifyBorrowUncertain">{{ t('relief.verify') }}</button>
        </div>
        <p v-else-if="dialogError" role="alert" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700 dark:bg-red-900/20 dark:text-red-300">{{ dialogError }}</p>
        <p v-else-if="quoteUpdated" role="alert" class="rounded-lg bg-amber-50 px-3 py-2 text-sm text-amber-800 dark:bg-amber-900/20 dark:text-amber-200">{{ t('relief.termsChanged') }}</p>
        <p v-else-if="retryBorrowNotice" role="alert" class="rounded-lg bg-amber-50 px-3 py-2 text-sm text-amber-800 dark:bg-amber-900/20 dark:text-amber-200">{{ retryBorrowNotice }}</p>
      </div>
      <template #footer>
        <div class="flex w-full flex-col gap-2 sm:flex-row">
          <button type="button" class="btn btn-secondary flex-1" :disabled="busy" @click="closeBorrow">{{ t('relief.cancel') }}</button>
          <button type="button" class="btn btn-primary flex-1" :disabled="busy || !consent || !status?.eligible || dialogUncertain" @click="submitBorrow">{{ busy ? t('relief.submitting') : t('relief.confirmBorrow') }}</button>
        </div>
      </template>
    </BaseDialog>

    <BaseDialog :show="showRepayDialog" :title="t('relief.repayDialogTitle')" width="narrow" :close-on-escape="!busy" :show-close-button="!busy" @close="closeRepay">
      <div v-if="repayPreview" class="space-y-4">
        <dl class="space-y-3 rounded-xl bg-gray-50 p-4 text-sm dark:bg-dark-800">
          <div class="flex justify-between gap-3"><dt class="text-gray-500 dark:text-dark-400">{{ t('relief.loanId') }}</dt><dd class="font-semibold tabular-nums text-gray-900 dark:text-white">#{{ repayPreview.loanId }}</dd></div>
          <div class="flex justify-between gap-3"><dt class="text-gray-500 dark:text-dark-400">{{ t('relief.repayConfirmAmount') }}</dt><dd class="font-semibold tabular-nums text-gray-900 dark:text-white">{{ money(centsToUsd(repayPreview.amountCents)) }}</dd></div>
          <div class="flex justify-between gap-3"><dt class="text-gray-500 dark:text-dark-400">{{ t('relief.repayConfirmRemaining') }}</dt><dd class="font-semibold tabular-nums text-primary-600 dark:text-primary-400">{{ money(centsToUsd(repayPreview.remainingAfter)) }}</dd></div>
        </dl>
        <p class="text-xs leading-relaxed text-gray-500 dark:text-dark-400">{{ t('relief.ruleOnlyBalance') }}</p>
        <p v-if="dialogError" role="alert" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700 dark:bg-red-900/20 dark:text-red-300">{{ dialogError }}</p>
      </div>
      <template #footer>
        <div class="flex w-full flex-col gap-2 sm:flex-row">
          <button type="button" class="btn btn-secondary flex-1" :disabled="busy" @click="closeRepay">{{ t('relief.cancel') }}</button>
          <button type="button" class="btn btn-primary flex-1" :disabled="busy || !repayPreview" @click="submitRepay">{{ busy ? t('relief.submitting') : t('relief.confirmRepay') }}</button>
        </div>
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { reliefAPI, type ReliefLoan, type ReliefStatus } from '@/api/relief'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { extractApiErrorCode, extractI18nErrorMessage } from '@/utils/apiError'
import {
  centsToUsd,
  formatReliefDateTime,
  formatReliefPercent,
  formatReliefUsd,
  formatUsdInput,
  parseUsdToCents,
  usableBalanceCents
} from '@/utils/relief'

const { t, locale } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()

const status = ref<ReliefStatus | null>(null)
const loading = ref(false)
const busy = ref(false)
const error = ref('')
const dialogError = ref('')
const dialogUncertain = ref(false)
const quoteUpdated = ref(false)
const retryBorrowNotice = ref('')
const borrowCommitted = ref(false)
const consent = ref(false)
const showBorrowDialog = ref(false)
const borrowDialogTermsKey = ref('')
const showRepayDialog = ref(false)
const repayInput = ref('')
const repayAmountError = ref('')
const repayNotice = ref('')
const repayVerificationSucceeded = ref(false)
const repayCommitted = ref(false)
const repayPreview = ref<{ loanId: number; amountCents: number; remainingAfter: number } | null>(null)

interface PendingBorrow {
  requestId: string
  termsKey: string
}
interface PendingRepay {
  requestId: string
  loanId: number
  amountCents: number
  remainingBefore: number
}
const unresolvedBorrow = ref<PendingBorrow | null>(null)
const unresolvedRepay = ref<PendingRepay | null>(null)
const storageKey = computed(() => `relief-pending-${authStore.user?.id ?? 'current'}`)
const clock = ref(Date.now())
const quotedAt = ref(Date.now())
let clockTimer: ReturnType<typeof setInterval> | undefined
let active = true
let refreshSequence = 0
let repaySubmitSequence = 0
let statusRequestSequence = 0
let committedRepay: PendingRepay | null = null
let committedBorrow: PendingBorrow | null = null

const money = (value: number) => formatReliefUsd(value, locale.value)
const percent = (bps: number) => formatReliefPercent(bps, locale.value)
const dateTime = (value: string | null | undefined) => formatReliefDateTime(value, locale.value)

const previewDueAt = computed(() => {
  if (!status.value) return ''
  return new Date(quotedAt.value + status.value.config.term_days * 24 * 60 * 60 * 1000).toISOString()
})

const ineligibleReason = computed(() => {
  if (!status.value) return ''
  const reason = status.value.reason
  if (reason === 'disabled') return t('relief.reasonDisabled')
  if (reason === 'active') return t('relief.reasonActive')
  if (reason === 'balance') return t('relief.reasonBalance', { threshold: money(centsToUsd(status.value.config.threshold_cents)) })
  if (reason === 'age') return t('relief.reasonAge')
  if (reason === 'cooldown') return t('relief.reasonCooldown')
  if (reason === 'daily_cap') return t('relief.reasonDailyCap')
  return ''
})

const repayPercent = computed(() => {
  const loan = status.value?.active
  if (!loan || loan.remaining_cents <= 0) return 100
  const total = loan.principal_cents + loan.interest_cents
  const paid = Math.max(0, total - loan.remaining_cents)
  return Math.max(0, Math.min(100, Math.round((paid / total) * 100)))
})

const repayCapacityCents = computed(() => {
  const loan = status.value?.active
  if (!loan) return 0
  return Math.min(loan.remaining_cents, usableBalanceCents(status.value?.balance ?? 0))
})

const displayReserveCents = computed(() => {
  if (!status.value) return 0
  return status.value.active?.reserve_cents ?? status.value.config.reserve_cents
})

const isOverdue = computed(() => {
  const loan = status.value?.active
  return !!loan?.due_at && !loan.overdue && new Date(loan.due_at).getTime() < clock.value
})

function persistPending() {
  try {
    if (!unresolvedBorrow.value && !unresolvedRepay.value) {
      sessionStorage.removeItem(storageKey.value)
      return
    }
    sessionStorage.setItem(
      storageKey.value,
      JSON.stringify({
        borrow: unresolvedBorrow.value,
        repay: unresolvedRepay.value
      })
    )
  } catch {
    // Storage can be unavailable in private or hardened browser modes.
  }
}

function invalidateStatusRequest() {
  statusRequestSequence++
}

function restorePending() {
  try {
    const raw = sessionStorage.getItem(storageKey.value)
    if (!raw) return
    const parsed = JSON.parse(raw) as Record<string, unknown>
    if (!parsed || typeof parsed !== 'object') {
      unresolvedBorrow.value = null
      unresolvedRepay.value = null
      sessionStorage.removeItem(storageKey.value)
      return
    }
    unresolvedBorrow.value = null
    unresolvedRepay.value = null
    if (isValidPendingBorrow(parsed.borrow)) unresolvedBorrow.value = parsed.borrow
    if (isValidPendingRepay(parsed.repay)) unresolvedRepay.value = parsed.repay
    if (!unresolvedBorrow.value && !unresolvedRepay.value) {
      sessionStorage.removeItem(storageKey.value)
    } else {
      persistPending()
    }
  } catch {
    unresolvedBorrow.value = null
    unresolvedRepay.value = null
    try {
      sessionStorage.removeItem(storageKey.value)
    } catch {
      // Storage can be unavailable in private or hardened browser modes.
    }
  }
}

function isValidPendingBorrow(value: unknown): value is PendingBorrow {
  if (!value || typeof value !== 'object') return false
  const pending = value as Record<string, unknown>
  return (
    typeof pending.requestId === 'string' &&
    /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(pending.requestId) &&
    typeof pending.termsKey === 'string' &&
    pending.termsKey.length > 0
  )
}

function isValidPendingRepay(value: unknown): value is PendingRepay {
  if (!value || typeof value !== 'object') return false
  const pending = value as Record<string, unknown>
  return (
    typeof pending.requestId === 'string' &&
    /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(pending.requestId) &&
    Number.isInteger(pending.loanId) &&
    typeof pending.loanId === 'number' &&
    pending.loanId > 0 &&
    Number.isInteger(pending.amountCents) &&
    typeof pending.amountCents === 'number' &&
    pending.amountCents > 0 &&
    Number.isInteger(pending.remainingBefore) &&
    typeof pending.remainingBefore === 'number' &&
    pending.remainingBefore >= pending.amountCents
  )
}

function clearPendingBorrow() {
  unresolvedBorrow.value = null
  invalidateStatusRequest()
  persistPending()
}

function clearPendingRepay() {
  unresolvedRepay.value = null
  repayVerificationSucceeded.value = false
  invalidateStatusRequest()
  persistPending()
}

function errorMessage(err: unknown, fallbackKey: string): string {
  return extractI18nErrorMessage(err, t, 'relief.errors', t(fallbackKey))
}

function isNetworkUncertain(err: unknown): boolean {
  if (!err || typeof err !== 'object') return false
  const network = err as { status?: number; code?: string | number }
  return (
    network.status === 0 ||
    (typeof network.status === 'number' && network.status >= 500) ||
    network.code === 'ERR_NETWORK' ||
    network.code === 'ECONNABORTED'
  )
}

function isTermsChanged(err: unknown): boolean {
  return extractApiErrorCode(err) === 'RELIEF_TERMS_CHANGED'
}

function isRejectedRequest(err: unknown): boolean {
  if (!err || typeof err !== 'object') return false
  const status = (err as { status?: unknown }).status
  return typeof status === 'number' && status >= 400 && status < 500
}

async function refresh(showError = false): Promise<boolean> {
  const sequence = ++refreshSequence
  const statusSequence = ++statusRequestSequence
  loading.value = true
  if (showError) error.value = ''
  let succeeded = false
  try {
    const latest = await reliefAPI.status()
    if (!active || sequence !== refreshSequence || statusSequence !== statusRequestSequence) {
      return false
    }
    status.value = {
      ...latest,
      active: latest.active ?? null,
      loans: Array.isArray(latest.loans) ? latest.loans : [],
      transactions: Array.isArray(latest.transactions) ? latest.transactions : []
    }
    if (committedBorrow) {
      if (latest.active) {
        committedBorrow = null
        borrowCommitted.value = false
      } else {
        error.value = t('relief.borrowRefreshStale')
      }
    }
    if (committedRepay) {
      if (
        !latest.active ||
        latest.active.id !== committedRepay.loanId ||
        latest.active.remaining_cents < committedRepay.remainingBefore
      ) {
        committedRepay = null
        repayCommitted.value = false
      } else {
        repayNotice.value = t('relief.repayRefreshStale')
      }
    }
    clock.value = Date.now()
    quotedAt.value = clock.value
    succeeded = true
    let borrowTermsChanged = false
    if (unresolvedBorrow.value) {
      if (latest.active) {
        clearPendingBorrow()
        await refreshUserQuietly()
      } else if (
        unresolvedBorrow.value.termsKey !== latest.terms_key ||
        !latest.eligible
      ) {
        clearPendingBorrow()
        borrowTermsChanged = true
      }
    }
    const dialogTermsChanged =
      showBorrowDialog.value &&
      !!borrowDialogTermsKey.value &&
      borrowDialogTermsKey.value !== latest.terms_key
    if (showBorrowDialog.value && !latest.eligible) {
      showBorrowDialog.value = false
      borrowDialogTermsKey.value = ''
      quoteUpdated.value = false
      consent.value = false
      dialogError.value = ''
    } else if (showBorrowDialog.value && (borrowTermsChanged || dialogTermsChanged)) {
      borrowDialogTermsKey.value = latest.terms_key
      quoteUpdated.value = true
      dialogUncertain.value = false
      consent.value = false
      dialogError.value = t('relief.termsChanged')
    }
    if (unresolvedRepay.value) {
      const pendingRepay = unresolvedRepay.value
      const activeLoan = latest.active
      if (
        !activeLoan ||
        activeLoan.id !== pendingRepay.loanId ||
        activeLoan.remaining_cents < pendingRepay.remainingBefore
      ) {
        clearPendingRepay()
        repayNotice.value = t('relief.repayVerifiedChanged')
        await refreshUserQuietly()
      } else if (
        activeLoan.remaining_cents === pendingRepay.remainingBefore &&
        pendingRepay.amountCents <= repayCapacityCents.value
      ) {
        repayVerificationSucceeded.value = true
      } else if (pendingRepay.amountCents > repayCapacityCents.value) {
        repayVerificationSucceeded.value = false
      }
    }
    if (
      showRepayDialog.value &&
      repayPreview.value &&
      (!latest.active ||
        latest.active.id !== repayPreview.value.loanId ||
        repayPreview.value.amountCents > latest.active.remaining_cents)
    ) {
      showRepayDialog.value = false
      repayPreview.value = null
    }
  } catch (err: unknown) {
    if (
      !active ||
      sequence !== refreshSequence ||
      statusSequence !== statusRequestSequence
    ) {
      return false
    }
    error.value = errorMessage(err, 'relief.loadFailed')
    repayVerificationSucceeded.value = false
  } finally {
    if (active && sequence === refreshSequence) loading.value = false
  }
  return succeeded
}

async function refreshUserQuietly() {
  try {
    await authStore.refreshUser()
  } catch {
    // The balance in relief status remains authoritative for this page.
  }
}

function openBorrow() {
  if (borrowCommitted.value) return
  dialogError.value = ''
  dialogUncertain.value = false
  quoteUpdated.value = false
  retryBorrowNotice.value =
    unresolvedBorrow.value && unresolvedBorrow.value.termsKey === status.value?.terms_key
      ? t('relief.uncertainRetry')
      : ''
  consent.value = false
  quotedAt.value = Date.now()
  borrowDialogTermsKey.value = status.value?.terms_key ?? ''
  showBorrowDialog.value = true
}

async function openBorrowWithRefresh() {
  if (borrowCommitted.value) return
  const refreshed = await refresh(false)
  if (refreshed && status.value?.eligible) {
    openBorrow()
  }
}

function closeBorrow() {
  if (busy.value) return
  showBorrowDialog.value = false
  borrowDialogTermsKey.value = ''
  dialogError.value = ''
  dialogUncertain.value = false
  quoteUpdated.value = false
  retryBorrowNotice.value = ''
  consent.value = false
}

async function submitBorrow() {
  if (busy.value || !status.value || borrowCommitted.value) return
  if (!consent.value || dialogUncertain.value) return
  if (!status.value.terms_key || !globalThis.crypto?.randomUUID) {
    dialogError.value = t('relief.termsChanged')
    return
  }
  const isRetry = !!unresolvedBorrow.value
  const pending: PendingBorrow =
    isRetry && unresolvedBorrow.value?.termsKey === status.value.terms_key
      ? unresolvedBorrow.value
      : {
          requestId: globalThis.crypto.randomUUID(),
          termsKey: status.value.terms_key
        }
  unresolvedBorrow.value = pending
  busy.value = true
  dialogError.value = ''
  dialogUncertain.value = false
  persistPending()
  try {
    await reliefAPI.borrow({
      request_id: pending.requestId,
      terms_key: pending.termsKey,
      accepted: true
    })
    committedBorrow = pending
    borrowCommitted.value = true
    clearPendingBorrow()
    showBorrowDialog.value = false
    borrowDialogTermsKey.value = ''
    consent.value = false
    appStore.showSuccess(t('relief.borrowSuccess'))
    await Promise.all([refresh(true), refreshUserQuietly()])
  } catch (err: unknown) {
    if (isNetworkUncertain(err)) {
      persistPending()
      const verified = await refresh()
      if (!verified) {
        dialogUncertain.value = true
        consent.value = false
        retryBorrowNotice.value = t('relief.verifyBeforeRetry')
        return
      }
      if (showBorrowDialog.value && unresolvedBorrow.value) {
        dialogUncertain.value = true
        consent.value = false
        dialogError.value = ''
        retryBorrowNotice.value = t('relief.uncertainRetry')
      }
    } else if (isTermsChanged(err)) {
      quoteUpdated.value = true
      consent.value = false
      clearPendingBorrow()
      await refresh(true)
      if (status.value?.eligible) {
        showBorrowDialog.value = false
        openBorrow()
        quoteUpdated.value = true
        consent.value = false
        dialogError.value = t('relief.termsChanged')
      }
    } else {
      clearPendingBorrow()
      consent.value = false
      if (isRetry && isRejectedRequest(err)) {
        showBorrowDialog.value = false
        error.value = errorMessage(err, 'relief.actionFailed')
      } else {
        dialogError.value = errorMessage(err, 'relief.actionFailed')
      }
    }
  } finally {
    busy.value = false
  }
}

function openRepay() {
  if (repayCommitted.value) return
  const loan = status.value?.active
  if (!loan) return
  const cents = parseUsdToCents(repayInput.value)
  if (cents === null || cents <= 0 || cents > loan.remaining_cents) {
    repayAmountError.value = t('relief.invalidRepay')
    return
  }
  if (cents > usableBalanceCents(status.value?.balance ?? 0)) {
    repayAmountError.value = t('relief.insufficientBalance', {
      available: money(centsToUsd(repayCapacityCents.value))
    })
    return
  }
  repayAmountError.value = ''
  dialogError.value = ''
  repayPreview.value = {
    loanId: loan.id,
    amountCents: cents,
    remainingAfter: Math.max(0, loan.remaining_cents - cents)
  }
  showRepayDialog.value = true
}

function fillFullRepay() {
  const loan = status.value?.active
  if (!loan || unresolvedRepay.value || repayCommitted.value) return
  repayInput.value = formatUsdInput(loan.remaining_cents)
  if (loan.remaining_cents > repayCapacityCents.value) {
    repayAmountError.value = t('relief.insufficientBalance', {
      available: money(centsToUsd(repayCapacityCents.value))
    })
    return
  }
  repayAmountError.value = ''
}

function closeRepay() {
  if (busy.value) return
  showRepayDialog.value = false
  repayPreview.value = null
  dialogError.value = ''
}

async function submitRepay() {
  if (busy.value || !repayPreview.value || unresolvedRepay.value || repayCommitted.value) return
  const preview = repayPreview.value
  const loan = status.value?.active
  if (
    !loan ||
    loan.id !== preview.loanId ||
    preview.amountCents > loan.remaining_cents ||
    preview.amountCents > usableBalanceCents(status.value?.balance ?? 0)
  ) {
    dialogError.value = t('relief.repayStateChanged')
    return
  }
  unresolvedRepay.value = {
    requestId: globalThis.crypto.randomUUID(),
    loanId: preview.loanId,
    amountCents: preview.amountCents,
    remainingBefore: loan.remaining_cents
  }
  const pending = unresolvedRepay.value
  persistPending()
  showRepayDialog.value = false
  repayPreview.value = null
  await executeRepay(pending)
}

async function executeRepay(pending: PendingRepay) {
  const sequence = ++repaySubmitSequence
  busy.value = true
  dialogError.value = ''
  repayNotice.value = ''
  repayVerificationSucceeded.value = false
  try {
    await reliefAPI.repay({
      request_id: pending.requestId,
      loan_id: pending.loanId,
      amount_cents: pending.amountCents
    })
    if (sequence !== repaySubmitSequence) return
    committedRepay = pending
    repayCommitted.value = true
    clearPendingRepay()
    repayInput.value = ''
    appStore.showSuccess(t('relief.repaySuccess'))
    await Promise.all([refresh(true), refreshUserQuietly()])
  } catch (err: unknown) {
    if (isNetworkUncertain(err)) {
      if (sequence !== repaySubmitSequence) return
      persistPending()
      repayNotice.value = t('relief.uncertainRepay', {
        amount: money(centsToUsd(pending.amountCents)),
        loan: pending.loanId
      })
      await refresh(false)
    } else if (isRejectedRequest(err)) {
      if (sequence !== repaySubmitSequence) return
      clearPendingRepay()
      repayNotice.value = errorMessage(err, 'relief.actionFailed')
      await refresh(false)
    } else {
      if (sequence !== repaySubmitSequence) return
      repayNotice.value = errorMessage(err, 'relief.actionFailed')
    }
  } finally {
    if (sequence === repaySubmitSequence) busy.value = false
  }
}

async function reviewPendingBorrow() {
  if (!unresolvedBorrow.value || busy.value || borrowCommitted.value) return
  const verified = await refresh(false)
  if (!verified || !unresolvedBorrow.value) return
  if (!status.value?.eligible || unresolvedBorrow.value.termsKey !== status.value.terms_key) {
    clearPendingBorrow()
    error.value = t('relief.termsChanged')
    return
  }
  openBorrow()
  retryBorrowNotice.value = t('relief.uncertainRetry')
}

async function retryRepay() {
  if (!unresolvedRepay.value || busy.value || repayCommitted.value) return
  repayVerificationSucceeded.value = false
  const verified = await refresh(false)
  if (!verified) return
  const pending = unresolvedRepay.value
  if (!pending || !repayVerificationSucceeded.value) return
  const activeLoan = status.value?.active
  if (
    !activeLoan ||
    activeLoan.id !== pending.loanId ||
    activeLoan.remaining_cents !== pending.remainingBefore ||
    pending.amountCents > repayCapacityCents.value
  ) {
    repayVerificationSucceeded.value = false
    repayNotice.value = t('relief.repayStateChanged')
    return
  }
  await executeRepay(pending)
}

async function verifyUncertain() {
  repayVerificationSucceeded.value = false
  await refresh(true)
}

async function verifyBorrowUncertain() {
  const verified = await refresh(true)
  if (verified && showBorrowDialog.value && unresolvedBorrow.value) {
    dialogUncertain.value = false
    consent.value = false
  }
}

function txKindLabel(kind: 'borrow' | 'repay' | 'auto'): string {
  if (kind === 'borrow') return t('relief.kindBorrow')
  if (kind === 'repay') return t('relief.kindRepay')
  return t('relief.kindAuto')
}

function txSigned(tx: { kind: string; amount_cents: number }): string {
  const amount = money(centsToUsd(tx.amount_cents))
  return tx.kind === 'borrow' ? `+${amount}` : `-${amount}`
}

function loanStatusLabel(loan: ReliefLoan): string {
  if (loan.overdue) return t('relief.statusOverdue')
  if (loan.closed_at) return t('relief.statusClosed')
  return t('relief.statusActive')
}

onMounted(async () => {
  restorePending()
  repayVerificationSucceeded.value = false
  clockTimer = setInterval(() => {
    clock.value = Date.now()
  }, 60000)
  await refresh(true)
})

onBeforeUnmount(() => {
  active = false
  if (clockTimer) clearInterval(clockTimer)
})
</script>
