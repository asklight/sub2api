<template>
  <BaseDialog
    :show="visible"
    :title="dialogTitle"
    width="narrow"
    :show-close-button="closable"
    :close-on-escape="closable"
    @close="handleClose"
  >
    <!-- Stage C: unmistakable double result -->
    <div
      v-if="stage === 'result' && doubleResult"
      class="space-y-4"
      data-testid="slots-double-result"
      :data-result="resultWon ? 'doubled' : 'double_lost'"
      role="status"
      aria-live="polite"
    >
      <div
        class="relative overflow-hidden rounded-2xl border bg-gradient-to-b px-5 pb-5 pt-6 text-center"
        :class="[
          resultWon
            ? 'border-emerald-200 from-emerald-50/90 to-white dark:border-emerald-500/30 dark:from-emerald-500/10 dark:to-dark-800/80'
            : 'border-rose-200 from-rose-50/90 to-white dark:border-rose-500/30 dark:from-rose-500/10 dark:to-dark-800/80',
          { 'slot-result-shake': !resultWon && !reducedMotion, 'slot-result-pop': resultWon && !reducedMotion }
        ]"
      >
        <!-- Lightweight GPU sparkles for a successful double -->
        <div v-if="resultWon && !reducedMotion" class="pointer-events-none absolute inset-0" aria-hidden="true" data-testid="slots-double-sparkles">
          <span
            v-for="(p, i) in sparkles"
            :key="i"
            class="slot-result-sparkle absolute left-1/2 top-12 h-1.5 w-1.5 rounded-full"
            :class="p.gold ? 'bg-amber-400' : 'bg-emerald-400'"
            :style="{ '--tx': `${p.x}px`, '--ty': `${p.y}px`, '--delay': `${p.delay}ms` }"
          ></span>
        </div>

        <!-- Emblem -->
        <div class="relative mx-auto flex h-16 w-16 items-center justify-center" aria-hidden="true">
          <span
            class="absolute inset-0 rounded-full"
            :class="resultWon ? 'bg-emerald-500/[0.15] dark:bg-emerald-400/[0.15]' : 'bg-rose-500/[0.12] dark:bg-rose-400/[0.12]'"
          ></span>
          <span
            class="relative flex h-12 w-12 items-center justify-center rounded-full text-white shadow-md"
            :class="resultWon ? 'bg-gradient-to-br from-emerald-400 to-emerald-600 shadow-emerald-500/30' : 'bg-gradient-to-br from-rose-400 to-rose-600 shadow-rose-500/30'"
          >
            <Icon :name="resultWon ? 'check' : 'x'" size="lg" :stroke-width="2.5" />
          </span>
          <span
            v-if="resultWon"
            class="absolute -right-2 -top-1 rounded-full border border-amber-200 bg-gradient-to-b from-amber-300 to-amber-500 px-1.5 py-0.5 text-[10px] font-bold leading-none text-amber-950 shadow-sm dark:border-amber-400/40"
          >×2</span>
        </div>

        <!-- Before → after -->
        <div class="mt-4 flex flex-wrap items-center justify-center gap-x-3 gap-y-1">
          <span class="text-base font-medium tabular-nums text-gray-400 line-through decoration-2 dark:text-dark-500" data-testid="slots-double-before">{{ money(doubleResult.originalTotal) }}</span>
          <Icon name="arrowRight" size="sm" class="text-gray-400 dark:text-dark-500" />
          <span
            v-if="resultWon"
            class="text-4xl font-bold tracking-tight tabular-nums text-emerald-600 dark:text-emerald-400"
            data-testid="slots-double-after"
          >+{{ money(doubleResult.round.awarded) }}</span>
          <span
            v-else
            class="text-3xl font-bold tracking-tight tabular-nums text-rose-600 dark:text-rose-400"
            data-testid="slots-double-after"
          >{{ money(0) }}</span>
          <span
            v-if="resultWon"
            class="rounded-full bg-emerald-100 px-2 py-0.5 text-xs font-semibold text-emerald-700 dark:bg-emerald-500/[0.15] dark:text-emerald-300"
          >×2</span>
        </div>
        <p
          class="mt-2 text-sm"
          :class="resultWon ? 'text-emerald-700 dark:text-emerald-300' : 'text-rose-700 dark:text-rose-300'"
        >{{ resultWon ? t('slots.doubled', { amount: money(doubleResult.round.awarded) }) : t('slots.doubleLost') }}</p>
      </div>

      <p
        v-if="!resultWon && doubleResult.round.principal > 0"
        class="flex items-start gap-2 rounded-xl border border-indigo-200/80 bg-indigo-50/80 px-3.5 py-2.5 text-xs leading-relaxed text-indigo-800 dark:border-indigo-500/30 dark:bg-indigo-500/10 dark:text-indigo-200"
        data-testid="slots-principal-kept"
      >
        <Icon name="shield" size="sm" class="mt-px shrink-0" />
        <span>{{ t('slots.principalKept', { amount: money(doubleResult.round.principal) }) }}</span>
      </p>

      <dl class="space-y-2.5 rounded-xl border border-gray-100 bg-gray-50/70 p-3.5 text-sm tabular-nums dark:border-dark-700 dark:bg-dark-900/50">
        <div class="flex items-center justify-between gap-3">
          <dt class="text-gray-500 dark:text-dark-400">{{ t('slots.balanceAfter') }}</dt>
          <dd class="font-semibold text-gray-900 dark:text-white" data-testid="slots-balance-after">{{ money(doubleResult.round.balance_after) }}</dd>
        </div>
        <div v-if="resultWon && doubleResult.round.principal > 0" class="flex items-center justify-between gap-3">
          <dt class="text-gray-500 dark:text-dark-400">{{ t('slots.principal') }}</dt>
          <dd class="font-medium text-indigo-600 dark:text-indigo-300">{{ money(doubleResult.round.principal) }}</dd>
        </div>
      </dl>
    </div>

    <!-- Stage B: doubling flip suspense -->
    <div
      v-else-if="stage === 'doubling'"
      class="flex flex-col items-center py-4 text-center"
      data-testid="slots-doubling"
      role="status"
      aria-live="polite"
    >
      <div class="slot-flip-scene relative flex h-28 w-28 items-center justify-center" aria-hidden="true">
        <span class="absolute inset-0 rounded-full bg-primary-500/10 dark:bg-primary-400/10" :class="{ 'slot-flip-pulse': !reducedMotion }"></span>
        <span class="absolute inset-2 rounded-full border-2 border-dashed border-primary-300/70 dark:border-primary-500/40" :class="{ 'slot-flip-orbit': !reducedMotion }"></span>
        <span
          class="relative flex h-20 w-20 items-center justify-center rounded-full border-4 border-amber-200 bg-gradient-to-br from-amber-300 via-amber-400 to-amber-500 text-2xl font-black text-amber-950 shadow-lg shadow-amber-500/30 dark:border-amber-300/60"
          :class="{ 'slot-flip-coin': !reducedMotion }"
          data-testid="slots-flip-coin"
        >×2</span>
      </div>
      <p class="mt-5 text-lg font-semibold text-gray-900 dark:text-white">{{ t('slots.doublingTitle') }}</p>
      <p class="mt-2 flex items-center gap-2 text-sm tabular-nums">
        <span class="text-gray-500 dark:text-dark-400">{{ money(stakeTotal) }}</span>
        <Icon name="arrowRight" size="sm" class="text-gray-400 dark:text-dark-500" />
        <span class="font-semibold text-primary-600 dark:text-primary-400">{{ money(2 * stakeTotal) }}</span>
      </p>
    </div>

    <!-- Stage A: reward choice -->
    <div v-else-if="pending" class="space-y-4" data-testid="slots-reward-choice">
      <div
        class="relative overflow-hidden rounded-2xl border bg-gradient-to-b px-5 pb-5 pt-5 text-center"
        :class="heroClass"
        data-testid="slots-reward-hero"
        :data-tier-tone="tone"
      >
        <div class="mx-auto h-16 w-16">
          <SlotSymbolIcon :symbol="outcomeSymbol" size="md" />
        </div>
        <div class="mt-2 flex flex-wrap items-center justify-center gap-2">
          <span class="rounded-full px-2.5 py-0.5 text-xs font-semibold" :class="pillClass">{{ t(`slots.${pending.outcome}`) }}</span>
          <span
            v-if="pending.streak > 0"
            class="inline-flex items-center gap-1 rounded-full bg-white/80 px-2.5 py-0.5 text-xs font-medium tabular-nums text-gray-600 ring-1 ring-gray-200 dark:bg-dark-800/60 dark:text-dark-300 dark:ring-dark-600"
          ><span class="h-1.5 w-1.5 rounded-full bg-primary-500" aria-hidden="true"></span>{{ t('slots.streak', { count: pending.streak }) }}</span>
        </div>
        <p class="mt-3 text-4xl font-bold tracking-tight tabular-nums" :class="amountClass" data-testid="slots-reward-total">{{ money(total) }}</p>
        <p class="mt-1 text-xs font-medium text-gray-500 dark:text-dark-400">{{ t('slots.rewardTotal') }}</p>
      </div>

      <dl class="space-y-2.5 rounded-xl border border-gray-100 bg-gray-50/70 p-3.5 text-sm tabular-nums dark:border-dark-700 dark:bg-dark-900/50" data-testid="slots-reward-breakdown">
        <div class="flex items-center justify-between gap-3">
          <dt class="text-gray-500 dark:text-dark-400">{{ t('slots.baseReward') }}</dt>
          <dd class="font-medium text-gray-900 dark:text-white">{{ money(pending.reward) }}</dd>
        </div>
        <div class="flex items-center justify-between gap-3">
          <dt class="text-gray-500 dark:text-dark-400">{{ t('slots.streakReward') }}</dt>
          <dd class="font-medium" :class="pending.streak_bonus > 0 ? 'text-primary-600 dark:text-primary-400' : 'text-gray-900 dark:text-white'">{{ pending.streak_bonus > 0 ? '+' : '' }}{{ money(pending.streak_bonus) }}</dd>
        </div>
        <div v-if="pending.principal > 0" class="flex items-center justify-between gap-3 border-t border-gray-200/70 pt-2.5 dark:border-dark-700">
          <dt class="text-gray-500 dark:text-dark-400">{{ t('slots.principal') }}</dt>
          <dd class="rounded-full bg-indigo-50 px-2 py-0.5 text-xs font-medium text-indigo-700 dark:bg-indigo-500/[0.15] dark:text-indigo-300">{{ money(pending.principal) }}</dd>
        </div>
      </dl>

      <p class="flex items-start gap-2 rounded-xl border border-amber-200/80 bg-amber-50/80 px-3.5 py-2.5 text-xs leading-relaxed text-amber-800 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-200">
        <Icon name="exclamationTriangle" size="sm" class="mt-px shrink-0" />
        <span>{{ t('slots.doubleRisk') }}</span>
      </p>

      <div>
        <div
          class="h-1.5 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700"
          role="progressbar"
          aria-valuemin="0"
          aria-valuemax="60"
          :aria-valuenow="Math.max(0, seconds)"
          :aria-label="t('slots.autoCollect', { seconds })"
        >
          <div
            class="h-full rounded-full transition-[width] duration-1000 ease-linear"
            :class="seconds <= 10 ? 'bg-amber-500 dark:bg-amber-400' : 'bg-primary-500 dark:bg-primary-400'"
            :style="{ width: `${countdownWidth}%` }"
            data-testid="slots-countdown-bar"
          ></div>
        </div>
        <p class="mt-2 text-xs tabular-nums text-gray-500 dark:text-dark-400">{{ t('slots.autoCollect', { seconds }) }}</p>
      </div>

      <p v-if="settleError" role="alert" class="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-sm text-red-700 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-300">{{ settleError }}</p>
    </div>

    <template #footer>
      <div v-if="stage === 'result'" class="flex w-full">
        <button
          ref="continueRef"
          type="button"
          class="btn btn-primary w-full"
          data-testid="slots-double-result-continue"
          @click="emit('dismiss-result')"
        >{{ batchLeft > 0 ? t('slots.continueBatch', { count: batchLeft }) : t('slots.continuePlay') }}</button>
      </div>
      <div v-else-if="stage === 'doubling'" class="flex w-full">
        <button type="button" class="btn btn-secondary w-full" disabled>{{ t('slots.settling') }}</button>
      </div>
      <div v-else-if="pending" class="flex w-full flex-col gap-3 sm:flex-row">
        <button
          type="button"
          class="btn btn-secondary flex-1"
          data-testid="slots-reward-collect"
          :disabled="settling"
          @click="emit('collect')"
        >{{ settling ? t('slots.settling') : t('slots.collect', { amount: money(total) }) }}</button>
        <button
          type="button"
          class="btn btn-primary flex-1"
          data-testid="slots-reward-double"
          :disabled="settling || seconds <= 0"
          @click="emit('double')"
        >
          <span>{{ t('slots.double', { amount: money(2 * total) }) }}</span>
          <span class="rounded-md bg-white/20 px-1.5 py-0.5 text-[11px] font-bold leading-none" aria-hidden="true">×2</span>
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import SlotSymbolIcon from './SlotSymbolIcon.vue'
import { SLOT_SYMBOL_IDS, type SlotSymbolId } from './slotReels'
import type { SlotRound } from '@/api/slots'

const props = withDefaults(
  defineProps<{
    pending: SlotRound | null
    doubleResult?: SlotDoubleResult | null
    doubling?: boolean
    settling?: boolean
    seconds?: number
    batchLeft?: number
    settleError?: string
  }>(),
  {
    doubleResult: null,
    doubling: false,
    settling: false,
    seconds: 0,
    batchLeft: 0,
    settleError: ''
  }
)

const emit = defineEmits<{
  (e: 'collect'): void
  (e: 'double'): void
  (e: 'dismiss-result'): void
}>()

const { t, locale } = useI18n()

type Stage = 'choice' | 'doubling' | 'result'
const stage = computed<Stage>(() => (props.doubleResult ? 'result' : props.doubling ? 'doubling' : 'choice'))
const visible = computed(() => !!props.doubleResult || props.doubling || !!props.pending)
const resultWon = computed(() => props.doubleResult?.round.status === 'doubled')
// The choice stage collects on close; the flip stage is locked until the server answers.
const closable = computed(() => stage.value === 'result' || (stage.value === 'choice' && !props.settling))

const dialogTitle = computed(() => {
  if (stage.value === 'result') return resultWon.value ? t('slots.doubleWinTitle') : t('slots.doubleLoseTitle')
  return t('slots.rewardTitle')
})

const total = computed(() => (props.pending ? props.pending.reward + props.pending.streak_bonus : 0))
const stakeTotal = computed(() => (props.pending ? total.value : props.doubleResult?.originalTotal ?? 0))
const countdownWidth = computed(() => Math.max(0, Math.min(100, (props.seconds / 60) * 100)))

const outcomeSymbol = computed<SlotSymbolId>(() => {
  const id = props.pending?.outcome ?? 'small'
  if (id === 'guaranteed') return 'small'
  return (SLOT_SYMBOL_IDS as readonly string[]).includes(id) ? (id as SlotSymbolId) : 'small'
})

type Tone = 'gold' | 'emerald' | 'sky' | 'primary'
const tone = computed<Tone>(() => {
  const id = props.pending?.outcome
  if (id === 'jackpot' || id === 'large') return 'gold'
  if (id === 'medium') return 'emerald'
  if (id === 'mini') return 'sky'
  return 'primary'
})
const heroClass = computed(() => ({
  gold: 'border-amber-200/80 from-amber-50/90 to-white dark:border-amber-500/30 dark:from-amber-500/10 dark:to-dark-800/80',
  emerald: 'border-emerald-200/80 from-emerald-50/90 to-white dark:border-emerald-500/30 dark:from-emerald-500/10 dark:to-dark-800/80',
  sky: 'border-sky-200/80 from-sky-50/90 to-white dark:border-sky-500/30 dark:from-sky-500/10 dark:to-dark-800/80',
  primary: 'border-primary-200/80 from-primary-50/90 to-white dark:border-primary-500/30 dark:from-primary-500/10 dark:to-dark-800/80'
})[tone.value])
const pillClass = computed(() => ({
  gold: 'bg-amber-100 text-amber-800 dark:bg-amber-500/[0.15] dark:text-amber-300',
  emerald: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-500/[0.15] dark:text-emerald-300',
  sky: 'bg-sky-100 text-sky-800 dark:bg-sky-500/[0.15] dark:text-sky-300',
  primary: 'bg-primary-100 text-primary-800 dark:bg-primary-500/[0.15] dark:text-primary-300'
})[tone.value])
const amountClass = computed(() => ({
  gold: 'text-amber-600 dark:text-amber-400',
  emerald: 'text-emerald-600 dark:text-emerald-400',
  sky: 'text-sky-600 dark:text-sky-400',
  primary: 'text-primary-600 dark:text-primary-400'
})[tone.value])

const money = (v: number) =>
  new Intl.NumberFormat(locale.value, { style: 'currency', currency: 'USD', maximumFractionDigits: 4 }).format(v)

function isReducedMotion(): boolean {
  try {
    return Boolean(globalThis.window?.matchMedia?.('(prefers-reduced-motion: reduce)').matches)
  } catch {
    return false
  }
}
const reducedMotion = ref(isReducedMotion())

// Deterministic burst so the celebration looks identical on every success.
const sparkles = Array.from({ length: 12 }, (_, i) => {
  const angle = (i / 12) * Math.PI * 2
  const radius = 54 + (i % 3) * 14
  return { x: Math.round(Math.cos(angle) * radius), y: Math.round(Math.sin(angle) * radius * 0.7), delay: (i % 4) * 40, gold: i % 2 === 0 }
})

const continueRef = ref<HTMLButtonElement | null>(null)
watch(stage, async (next) => {
  reducedMotion.value = isReducedMotion()
  // The dialog stays open across stages, so move focus to the new primary action explicitly.
  if (next === 'result') {
    await nextTick()
    continueRef.value?.focus()
  }
})

function handleClose() {
  if (stage.value === 'result') emit('dismiss-result')
  else if (stage.value === 'choice' && !props.settling) emit('collect')
}
</script>

<script lang="ts">
import type { SlotRound as SlotRoundModel } from '@/api/slots'

export interface SlotDoubleResult {
  round: SlotRoundModel
  originalTotal: number
}
</script>

<style scoped>
.slot-flip-scene {
  perspective: 600px;
}

.slot-flip-coin {
  animation: slot-flip-coin 640ms cubic-bezier(0.45, 0.05, 0.55, 0.95) infinite;
  backface-visibility: visible;
  transform-style: preserve-3d;
  will-change: transform;
}

.slot-flip-pulse {
  animation: slot-flip-pulse 900ms ease-out infinite;
  will-change: transform, opacity;
}

.slot-flip-orbit {
  animation: slot-flip-orbit 2.4s linear infinite;
}

.slot-result-pop {
  animation: slot-result-pop 420ms cubic-bezier(0.22, 1.25, 0.36, 1) both;
}

.slot-result-shake {
  animation: slot-result-shake 420ms cubic-bezier(0.36, 0.07, 0.19, 0.97) both;
}

.slot-result-sparkle {
  opacity: 0;
  animation: slot-result-sparkle 760ms cubic-bezier(0.16, 1, 0.3, 1) var(--delay, 0ms) forwards;
  will-change: transform, opacity;
}

@keyframes slot-flip-coin {
  0% {
    transform: rotateY(0deg) scale(1);
  }
  50% {
    transform: rotateY(180deg) scale(1.08);
  }
  100% {
    transform: rotateY(360deg) scale(1);
  }
}

@keyframes slot-flip-pulse {
  0% {
    opacity: 0.9;
    transform: scale(0.85);
  }
  100% {
    opacity: 0;
    transform: scale(1.25);
  }
}

@keyframes slot-flip-orbit {
  to {
    transform: rotate(360deg);
  }
}

@keyframes slot-result-pop {
  0% {
    transform: scale(0.94);
    opacity: 0.4;
  }
  60% {
    transform: scale(1.03);
    opacity: 1;
  }
  100% {
    transform: scale(1);
  }
}

@keyframes slot-result-shake {
  0%, 100% {
    transform: translate3d(0, 0, 0);
  }
  20% {
    transform: translate3d(-6px, 0, 0);
  }
  40% {
    transform: translate3d(5px, 0, 0);
  }
  60% {
    transform: translate3d(-3px, 0, 0);
  }
  80% {
    transform: translate3d(2px, 0, 0);
  }
}

@keyframes slot-result-sparkle {
  0% {
    opacity: 1;
    transform: translate3d(-50%, 0, 0) scale(0.4);
  }
  100% {
    opacity: 0;
    transform: translate3d(calc(-50% + var(--tx, 0px)), var(--ty, -40px), 0) scale(1);
  }
}

@media (prefers-reduced-motion: reduce) {
  .slot-flip-coin,
  .slot-flip-pulse,
  .slot-flip-orbit,
  .slot-result-pop,
  .slot-result-shake,
  .slot-result-sparkle {
    animation: none !important;
  }
}
</style>
