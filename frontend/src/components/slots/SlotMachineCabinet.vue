<template>
  <section
    class="slot-cabinet relative overflow-hidden rounded-2xl border border-gray-200/90 bg-gradient-to-b from-gray-50 to-gray-100/80 p-3 text-gray-900 shadow-inner transition-shadow duration-300 dark:border-dark-700/80 dark:from-dark-900/90 dark:to-dark-950/90 dark:text-white sm:p-5"
    :class="[cabinetRingClass, { 'slot-cabinet-shake': shaking && !reducedMotion }]"
    :data-phase="phase"
    :data-tension="tensionActive"
    :data-effect="activeEffect ?? 'none'"
    :data-turbo="String(turbo)"
    :data-sound="String(soundEnabled)"
  >
    <!-- Bomb impact flash -->
    <div
      v-if="bombFlash && !reducedMotion"
      class="slot-bomb-flash pointer-events-none absolute inset-0 z-30 rounded-2xl bg-rose-500/20 dark:bg-rose-600/30"
      aria-hidden="true"
    />

    <!-- Win celebration particles -->
    <div
      v-if="showParticles && !reducedMotion"
      class="pointer-events-none absolute inset-0 z-30 overflow-hidden"
      aria-hidden="true"
    >
      <span
        v-for="p in celebrationParticles"
        :key="p.id"
        class="slot-sparkle absolute left-1/2 top-1/2 h-2 w-2"
        :class="[p.colorClass, p.shapeClass]"
        :style="{
          '--tx': p.tx,
          '--ty': p.ty,
          '--delay': p.delay,
          '--scale': p.scale
        }"
      />
    </div>

    <!-- Top control bar -->
    <div
      class="relative z-10 mb-3 flex flex-wrap items-center justify-between gap-2 border-b border-gray-200/80 pb-3 dark:border-dark-700/70 sm:mb-4"
    >
      <div class="flex min-w-0 items-center gap-2">
        <div class="flex shrink-0 items-center gap-1" aria-hidden="true">
          <span
            v-for="pipIdx in 3"
            :key="pipIdx"
            class="h-1.5 w-1.5 rounded-full transition-colors duration-300"
            :class="indicatorPipClass(pipIdx - 1)"
            :style="indicatorPipStyle(pipIdx - 1)"
          />
        </div>
        <span
          class="truncate rounded-full border px-2.5 py-0.5 text-[11px] font-medium transition-colors duration-300"
          :class="headerBadgeClass"
        >
          {{ headerBadgeText }}
        </span>
      </div>

      <div class="flex shrink-0 items-center gap-1.5">
        <button
          type="button"
          class="inline-flex items-center gap-1 rounded-lg border px-2 py-1 text-[11px] font-medium shadow-sm transition-colors duration-200 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500/50 sm:gap-1.5 sm:px-2.5 sm:text-xs"
          :class="toggleClass(turbo)"
          :aria-pressed="turbo"
          data-testid="slots-turbo-toggle"
          @click="toggleTurbo"
        >
          <svg viewBox="0 0 20 20" class="h-3.5 w-3.5 fill-current" aria-hidden="true">
            <path d="M11.3 1.5L4 11h5l-1 7.5L16 9h-5l.3-7.5z" />
          </svg>
          <span>{{ turbo ? t('slots.turboOn') : t('slots.turboOff') }}</span>
        </button>

        <button
          type="button"
          class="inline-flex items-center gap-1 rounded-lg border px-2 py-1 text-[11px] font-medium shadow-sm transition-colors duration-200 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500/50 sm:gap-1.5 sm:px-2.5 sm:text-xs"
          :class="toggleClass(soundEnabled)"
          :aria-pressed="soundEnabled"
          data-testid="slots-sound-toggle"
          @click="toggleSound"
        >
          <svg v-if="soundEnabled" viewBox="0 0 20 20" class="h-3.5 w-3.5 fill-current" aria-hidden="true">
            <path d="M9.5 3.5L5.5 7H2.5v6h3l4 3.5V3.5zm3.7 2.2a1 1 0 011.4 0 6 6 0 010 8.6 1 1 0 11-1.4-1.4 4 4 0 000-5.8 1 1 0 010-1.4zm2.6-2.4a1 1 0 011.4 0 9.5 9.5 0 010 13.4 1 1 0 11-1.4-1.4 7.5 7.5 0 000-10.6 1 1 0 010-1.4z" />
          </svg>
          <svg v-else viewBox="0 0 20 20" class="h-3.5 w-3.5 fill-current" aria-hidden="true">
            <path d="M9.5 3.5L5.5 7H2.5v6h3l4 3.5V3.5zm3.3 4.3l1.8 1.8 1.8-1.8 1.1 1.1-1.8 1.8 1.8 1.8-1.1 1.1-1.8-1.8-1.8 1.8-1.1-1.1 1.8-1.8-1.8-1.8 1.1-1.1z" />
          </svg>
          <span>{{ soundEnabled ? t('slots.soundOn') : t('slots.soundOff') }}</span>
        </button>
      </div>
    </div>

    <!-- 3-reel cylindrical drum viewport -->
    <div
      class="relative z-10 mx-auto max-w-lg px-3.5 sm:px-5"
      role="img"
      :aria-label="reelViewportAriaLabel"
    >
      <!-- Payline markers -->
      <span
        class="pointer-events-none absolute left-0 top-1/2 z-30 -translate-y-1/2 text-[10px] leading-none transition-colors duration-300 sm:text-xs"
        :class="paylinePointerClass"
        aria-hidden="true"
      >
        ▶
      </span>
      <span
        class="pointer-events-none absolute right-0 top-1/2 z-30 -translate-y-1/2 text-[10px] leading-none transition-colors duration-300 sm:text-xs"
        :class="paylinePointerClass"
        aria-hidden="true"
      >
        ◀
      </span>

      <!-- Recessed drum housing -->
      <div
        class="relative rounded-2xl border border-gray-200/90 bg-gray-200/60 p-2 shadow-inner dark:border-dark-700/80 dark:bg-dark-950/80 sm:p-2.5"
      >
        <!-- Center payline band -->
        <div
          class="pointer-events-none absolute inset-x-2 top-1/2 z-20 -translate-y-1/2 rounded-lg border transition-all duration-300 sm:inset-x-2.5"
          :class="paylineFrameClass"
          style="height: var(--slot-cell-h);"
          :title="t('slots.paylineLabel')"
          aria-hidden="true"
        />

        <!-- 3 reel columns -->
        <div class="grid grid-cols-3 gap-1.5 sm:gap-2.5">
          <div
            v-for="(reel, reelIndex) in reels"
            :key="reelIndex"
            class="slot-reel-window relative overflow-hidden rounded-xl border bg-white transition-all duration-300 dark:bg-dark-800"
            :class="reelWindowClass(reelIndex)"
            :data-reel-index="reelIndex"
            :data-reel-state="reel.state"
            :data-center-symbol="reel.window[1]"
          >
            <!-- Cylindrical top & bottom drum depth masks -->
            <div
              class="pointer-events-none absolute inset-x-0 top-0 z-10 h-8 bg-gradient-to-b from-white via-white/80 to-transparent dark:from-dark-900 dark:via-dark-900/80 dark:to-transparent sm:h-10"
              aria-hidden="true"
            />
            <div
              class="pointer-events-none absolute inset-x-0 bottom-0 z-10 h-8 bg-gradient-to-t from-white via-white/80 to-transparent dark:from-dark-900 dark:via-dark-900/80 dark:to-transparent sm:h-10"
              aria-hidden="true"
            />
            <!-- Drum edge hairlines -->
            <div
              class="pointer-events-none absolute inset-x-0 top-0 z-10 h-px bg-gray-900/5 dark:bg-black/40"
              aria-hidden="true"
            />
            <div
              class="pointer-events-none absolute inset-x-0 bottom-0 z-10 h-px bg-gray-900/5 dark:bg-black/40"
              aria-hidden="true"
            />

            <!-- Reel 3 tension glow (multiply keeps symbols crisp in light mode) -->
            <div
              v-if="reelIndex === 2 && tensionActive !== 'none'"
              class="pointer-events-none absolute inset-0 z-10 animate-pulse rounded-xl mix-blend-multiply dark:mix-blend-normal"
              :class="
                tensionActive === 'danger'
                  ? 'bg-rose-50/70 ring-2 ring-inset ring-rose-500/50 dark:bg-rose-500/10 dark:ring-rose-400/40'
                  : 'bg-amber-50/70 ring-2 ring-inset ring-amber-400/60 dark:bg-amber-400/10 dark:ring-amber-400/40'
              "
              aria-hidden="true"
            />

            <!-- Spinning infinite loop strip -->
            <div
              v-if="reel.state === 'spinning'"
              class="slot-spin-track will-change-transform"
              :class="{ 'slot-motion-blur': !reducedMotion }"
              :style="{
                '--spin-duration': `${turbo ? 210 : 380}ms`,
                animationDelay: `${reelIndex * 60}ms`
              }"
            >
              <div
                v-for="(sym, symIdx) in spinLoopStrip"
                :key="symIdx"
                class="slot-cell flex items-center justify-center"
              >
                <SlotSymbolIcon :symbol="sym" />
              </div>
            </div>

            <!-- Decelerating / overshoot snap-back strip -->
            <div
              v-else-if="reel.state === 'settling'"
              class="slot-settle-track will-change-transform"
              :class="{ 'slot-motion-blur-soft': !reducedMotion }"
              :style="{
                '--reel-start-rows': String(reel.strip.length - 3),
                '--reel-end-rows': String(REEL_BUFFER_ROWS),
                '--settle-duration': `${reel.durationMs}ms`
              }"
            >
              <div
                v-for="(sym, symIdx) in reel.strip"
                :key="symIdx"
                class="slot-cell flex items-center justify-center"
              >
                <SlotSymbolIcon :symbol="sym" />
              </div>
            </div>

            <!-- Landed / idle 3-row window -->
            <div v-else class="flex flex-col">
              <div
                v-for="(sym, rowIdx) in reel.window"
                :key="rowIdx"
                class="slot-cell relative flex items-center justify-center transition-all duration-200"
                :data-row="rowIdx === 0 ? 'top' : rowIdx === 1 ? 'center' : 'bottom'"
                :data-symbol-id="sym"
                :class="rowCellClass(reelIndex, rowIdx, sym)"
              >
                <SlotSymbolIcon :symbol="sym" />
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Bottom status callout -->
    <div class="relative z-10 mt-3 flex min-h-8 flex-wrap items-center justify-center gap-2 text-center sm:mt-4">
      <p
        class="inline-flex max-w-full items-center gap-2 rounded-full border px-3.5 py-1 text-xs font-medium tabular-nums shadow-sm transition-colors duration-300 sm:text-sm"
        :class="statusBannerClass"
        role="status"
        aria-live="polite"
        data-testid="slots-status-banner"
      >
        <span class="h-1.5 w-1.5 shrink-0 rounded-full" :class="statusDotClass" aria-hidden="true" />
        <span class="min-w-0 break-words">{{ statusBannerText }}</span>
      </p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SlotRound } from '@/api/slots'
import { slotAudio } from '@/utils/slotAudio'
import SlotSymbolIcon from './SlotSymbolIcon.vue'
import {
  REEL_BUFFER_ROWS,
  SLOT_SYMBOL_IDS,
  buildDecelerationStrip,
  buildStaticReelWindow,
  planOutcomeReels,
  type ReelPlan,
  type RevealEffect,
  type SlotSymbolId,
  type TensionMode
} from './slotReels'

export interface LandOutcomeMeta {
  reward?: number
  bomb?: number
  streakBonus?: number
  cost?: number
}

type ReelState = 'idle' | 'spinning' | 'settling' | 'landed'
type CabinetPhase = 'idle' | 'spinning' | 'settling' | 'revealed'

interface ReelModel {
  state: ReelState
  window: [SlotSymbolId, SlotSymbolId, SlotSymbolId]
  strip: SlotSymbolId[]
  durationMs: number
}

const TURBO_STORAGE_KEY = 'slots-turbo-mode'

const props = withDefaults(
  defineProps<{
    latest?: SlotRound | null
    spinning?: boolean
    disabled?: boolean
  }>(),
  {
    latest: null,
    spinning: false,
    disabled: false
  }
)

const { t, locale } = useI18n()

function readTurboPreference(): boolean {
  try {
    return globalThis.localStorage?.getItem(TURBO_STORAGE_KEY) === 'true'
  } catch {
    return false
  }
}

function isReducedMotion(): boolean {
  try {
    return Boolean(globalThis.window?.matchMedia?.('(prefers-reduced-motion: reduce)').matches)
  } catch {
    return false
  }
}

const turbo = ref<boolean>(readTurboPreference())
const soundEnabled = ref<boolean>(slotAudio.isEnabled())
const reducedMotion = ref<boolean>(isReducedMotion())

const phase = ref<CabinetPhase>('idle')
const tensionActive = ref<TensionMode>('none')
const activeEffect = ref<RevealEffect | null>(null)
const revealedOutcome = ref<string | null>(null)
const revealedMeta = ref<LandOutcomeMeta | undefined>(undefined)
const shaking = ref(false)
const bombFlash = ref(false)
const showParticles = ref(false)

const spinLoopStrip: SlotSymbolId[] = [...SLOT_SYMBOL_IDS, ...SLOT_SYMBOL_IDS]

// Saturated mid-tone confetti that reads crisply on both white and dark surfaces.
const celebrationParticles = [
  { id: 1, tx: '-115px', ty: '-72px', delay: '0ms', scale: '1.1', colorClass: 'bg-amber-500', shapeClass: 'rounded-full' },
  { id: 2, tx: '-88px', ty: '-95px', delay: '40ms', scale: '0.9', colorClass: 'bg-emerald-500', shapeClass: 'rounded-sm' },
  { id: 3, tx: '-48px', ty: '-108px', delay: '20ms', scale: '1.2', colorClass: 'bg-primary-500', shapeClass: 'rounded-full' },
  { id: 4, tx: '0px', ty: '-112px', delay: '60ms', scale: '1', colorClass: 'bg-purple-500', shapeClass: 'rounded-sm' },
  { id: 5, tx: '52px', ty: '-105px', delay: '30ms', scale: '1.15', colorClass: 'bg-amber-500', shapeClass: 'rounded-full' },
  { id: 6, tx: '92px', ty: '-88px', delay: '70ms', scale: '0.95', colorClass: 'bg-sky-500', shapeClass: 'rounded-sm' },
  { id: 7, tx: '122px', ty: '-58px', delay: '10ms', scale: '1.1', colorClass: 'bg-primary-500', shapeClass: 'rounded-full' },
  { id: 8, tx: '-124px', ty: '28px', delay: '50ms', scale: '0.9', colorClass: 'bg-sky-500', shapeClass: 'rounded-full' },
  { id: 9, tx: '-84px', ty: '68px', delay: '80ms', scale: '1.05', colorClass: 'bg-amber-500', shapeClass: 'rounded-sm' },
  { id: 10, tx: '-34px', ty: '84px', delay: '35ms', scale: '0.85', colorClass: 'bg-emerald-500', shapeClass: 'rounded-full' },
  { id: 11, tx: '42px', ty: '82px', delay: '55ms', scale: '1', colorClass: 'bg-purple-500', shapeClass: 'rounded-full' },
  { id: 12, tx: '94px', ty: '64px', delay: '25ms', scale: '1.1', colorClass: 'bg-primary-500', shapeClass: 'rounded-sm' },
  { id: 13, tx: '126px', ty: '22px', delay: '65ms', scale: '0.95', colorClass: 'bg-amber-500', shapeClass: 'rounded-full' }
] as const

function createDefaultReels(): [ReelModel, ReelModel, ReelModel] {
  const initialTargets: [SlotSymbolId, SlotSymbolId, SlotSymbolId] = ['medium', 'jackpot', 'medium']
  return [
    { state: 'idle', window: buildStaticReelWindow(0, initialTargets[0]), strip: [], durationMs: 0 },
    { state: 'idle', window: buildStaticReelWindow(1, initialTargets[1]), strip: [], durationMs: 0 },
    { state: 'idle', window: buildStaticReelWindow(2, initialTargets[2]), strip: [], durationMs: 0 }
  ]
}

const reels = ref<[ReelModel, ReelModel, ReelModel]>(createDefaultReels())
const activePlan = ref<ReelPlan | null>(null)

let spinStartedAt = 0
let activeRunToken = 0
let timers: ReturnType<typeof setTimeout>[] = []
let intervals: ReturnType<typeof setInterval>[] = []
let pendingResolve: (() => void) | null = null

function clearAllTimers() {
  for (const id of timers) clearTimeout(id)
  for (const id of intervals) clearInterval(id)
  timers = []
  intervals = []
}

function scheduleTimeout(fn: () => void, ms: number) {
  const id = setTimeout(fn, ms)
  timers.push(id)
  return id
}

function scheduleInterval(fn: () => void, ms: number) {
  const id = setInterval(fn, ms)
  intervals.push(id)
  return id
}

function applyLatestToIdleReels(latestRound: SlotRound | null | undefined) {
  if (!latestRound || phase.value === 'spinning' || phase.value === 'settling') return
  const plan = planOutcomeReels(latestRound.outcome, () => 0.99)
  activePlan.value = plan
  revealedOutcome.value = latestRound.outcome
  revealedMeta.value = {
    reward: latestRound.reward,
    bomb: latestRound.bomb,
    streakBonus: latestRound.streak_bonus,
    cost: latestRound.cost
  }
  reels.value = [
    { state: 'idle', window: buildStaticReelWindow(0, plan.targets[0]), strip: [], durationMs: 0 },
    { state: 'idle', window: buildStaticReelWindow(1, plan.targets[1]), strip: [], durationMs: 0 },
    {
      state: 'idle',
      window: buildStaticReelWindow(2, plan.targets[2], plan.reel3Neighbors),
      strip: [],
      durationMs: 0
    }
  ]
}

watch(
  () => props.latest?.id,
  () => {
    if (phase.value === 'idle') {
      applyLatestToIdleReels(props.latest)
    }
  },
  { immediate: true }
)

function toggleTurbo() {
  turbo.value = !turbo.value
  try {
    globalThis.localStorage?.setItem(TURBO_STORAGE_KEY, String(turbo.value))
  } catch {
    // Ignore storage failures.
  }
  if (soundEnabled.value) {
    slotAudio.unlock()
    slotAudio.playTick(turbo.value ? 1.35 : 0.9)
  }
}

function toggleSound() {
  soundEnabled.value = !soundEnabled.value
  slotAudio.setEnabled(soundEnabled.value)
  if (soundEnabled.value) {
    slotAudio.unlock()
    slotAudio.playTick(1.15)
  }
}

function startSpin(): void {
  activeRunToken++
  clearAllTimers()
  if (pendingResolve) {
    const resolve = pendingResolve
    pendingResolve = null
    resolve()
  }

  reducedMotion.value = isReducedMotion()
  spinStartedAt = Date.now()
  phase.value = 'spinning'
  tensionActive.value = 'none'
  activeEffect.value = null
  revealedOutcome.value = null
  revealedMeta.value = undefined
  activePlan.value = null
  shaking.value = false
  bombFlash.value = false
  showParticles.value = false

  reels.value = [
    { ...reels.value[0], state: 'spinning', strip: [], durationMs: 0 },
    { ...reels.value[1], state: 'spinning', strip: [], durationMs: 0 },
    { ...reels.value[2], state: 'spinning', strip: [], durationMs: 0 }
  ]

  slotAudio.unlock()
  slotAudio.playSpinStart()

  if (!reducedMotion.value) {
    const tickMs = turbo.value ? 55 : 95
    scheduleInterval(() => {
      if (phase.value === 'spinning' || phase.value === 'settling') {
        slotAudio.playTick(turbo.value ? 1.2 : 1)
      }
    }, tickMs)
  }
}

function triggerRevealAudioAndEffects(outcome: string, plan: ReelPlan, meta?: LandOutcomeMeta) {
  activeEffect.value = plan.effect
  revealedOutcome.value = outcome
  revealedMeta.value = meta
  phase.value = 'revealed'

  switch (plan.effect) {
    case 'jackpot':
      showParticles.value = !reducedMotion.value
      slotAudio.playWin('jackpot')
      break
    case 'big-win':
      showParticles.value = !reducedMotion.value
      slotAudio.playWin('large')
      break
    case 'win':
      showParticles.value = !reducedMotion.value
      slotAudio.playWin(outcome === 'medium' ? 'medium' : 'small')
      break
    case 'bomb':
      if (!reducedMotion.value) {
        shaking.value = true
        bombFlash.value = true
        scheduleTimeout(() => {
          shaking.value = false
          bombFlash.value = false
        }, 380)
      }
      slotAudio.playBomb()
      break
    case 'near-miss':
      slotAudio.playNearMiss()
      break
    case 'miss':
    default:
      break
  }
}

function landOnOutcome(outcome: string, meta?: LandOutcomeMeta): Promise<void> {
  const runToken = ++activeRunToken
  if (pendingResolve) {
    const prevResolve = pendingResolve
    pendingResolve = null
    prevResolve()
  }

  reducedMotion.value = isReducedMotion()
  const plan = planOutcomeReels(outcome)
  activePlan.value = plan

  return new Promise<void>(resolve => {
    pendingResolve = resolve

    const finish = () => {
      if (runToken !== activeRunToken) return
      clearAllTimers()
      pendingResolve = null
      resolve()
    }

    if (reducedMotion.value) {
      clearAllTimers()
      phase.value = 'settling'
      scheduleTimeout(() => {
        if (runToken !== activeRunToken) return
        const makeLanded = (idx: 0 | 1 | 2): ReelModel => ({
          state: 'landed',
          window: buildStaticReelWindow(
            idx,
            plan.targets[idx],
            idx === 2 ? plan.reel3Neighbors : undefined
          ),
          strip: [],
          durationMs: 0
        })
        reels.value = [makeLanded(0), makeLanded(1), makeLanded(2)]
        slotAudio.playReelStop(2, {
          matching: plan.effect === 'win' || plan.effect === 'big-win' || plan.effect === 'jackpot',
          danger: plan.effect === 'bomb'
        })
        triggerRevealAudioAndEffects(outcome, plan, meta)
        scheduleTimeout(finish, 80)
      }, 220)
      return
    }

    const isTurbo = turbo.value
    const minSpinUp = isTurbo ? 120 : 380
    const elapsed = spinStartedAt > 0 ? Date.now() - spinStartedAt : minSpinUp
    const waitSpinUp = Math.max(0, minSpinUp - elapsed)

    const beginDeceleration = () => {
      if (runToken !== activeRunToken) return
      clearAllTimers()
      phase.value = 'settling'

      const reel1Duration = isTurbo ? 260 : 620
      const reel2Duration = isTurbo ? 460 : 1220
      const hasTension = plan.tension !== 'none'
      const reel3Duration = hasTension ? (isTurbo ? 1000 : 2870) : isTurbo ? 680 : 1820

      const stripLengths: [number, number, number] = [
        REEL_BUFFER_ROWS + 12,
        REEL_BUFFER_ROWS + 18,
        REEL_BUFFER_ROWS + (hasTension ? 34 : 24)
      ]
      const durations: [number, number, number] = [reel1Duration, reel2Duration, reel3Duration]

      const strips: [SlotSymbolId[], SlotSymbolId[], SlotSymbolId[]] = [
        buildDecelerationStrip(0, plan, stripLengths[0]),
        buildDecelerationStrip(1, plan, stripLengths[1]),
        buildDecelerationStrip(2, plan, stripLengths[2])
      ]

      const windows: [
        [SlotSymbolId, SlotSymbolId, SlotSymbolId],
        [SlotSymbolId, SlotSymbolId, SlotSymbolId],
        [SlotSymbolId, SlotSymbolId, SlotSymbolId]
      ] = [
        [
          strips[0][REEL_BUFFER_ROWS],
          strips[0][REEL_BUFFER_ROWS + 1],
          strips[0][REEL_BUFFER_ROWS + 2]
        ],
        [
          strips[1][REEL_BUFFER_ROWS],
          strips[1][REEL_BUFFER_ROWS + 1],
          strips[1][REEL_BUFFER_ROWS + 2]
        ],
        [
          strips[2][REEL_BUFFER_ROWS],
          strips[2][REEL_BUFFER_ROWS + 1],
          strips[2][REEL_BUFFER_ROWS + 2]
        ]
      ]

      const makeSettling = (idx: 0 | 1 | 2): ReelModel => ({
        state: 'settling',
        window: windows[idx],
        strip: strips[idx],
        durationMs: durations[idx]
      })
      reels.value = [makeSettling(0), makeSettling(1), makeSettling(2)]

      // Spin tick sound while reels decelerate.
      let ticksLeft = true
      scheduleInterval(() => {
        if (ticksLeft && runToken === activeRunToken) {
          slotAudio.playTick(tensionActive.value !== 'none' ? 0.85 : isTurbo ? 1.18 : 0.96)
        }
      }, isTurbo ? 65 : 115)

      // Reel 1 locks in.
      scheduleTimeout(() => {
        if (runToken !== activeRunToken) return
        reels.value[0] = { ...reels.value[0], state: 'landed' }
        slotAudio.playReelStop(0)
      }, reel1Duration)

      // Reel 2 locks in -> trigger Tension Mode on Reel 3 if Reels 1 & 2 match!
      scheduleTimeout(() => {
        if (runToken !== activeRunToken) return
        reels.value[1] = { ...reels.value[1], state: 'landed' }
        if (hasTension) {
          tensionActive.value = plan.tension
          slotAudio.playReelStop(1, {
            matching: plan.tension === 'gold',
            danger: plan.tension === 'danger'
          })
          const pulseMs = isTurbo ? 150 : 320
          slotAudio.playTensionPulse(plan.tension === 'danger')
          scheduleInterval(() => {
            if (runToken === activeRunToken && tensionActive.value !== 'none') {
              slotAudio.playTensionPulse(tensionActive.value === 'danger')
            }
          }, pulseMs)
        } else {
          slotAudio.playReelStop(1)
        }
      }, reel2Duration)

      // Reel 3 locks in -> reveal impact + celebration beat.
      scheduleTimeout(() => {
        if (runToken !== activeRunToken) return
        ticksLeft = false
        clearAllTimers()
        tensionActive.value = 'none'
        reels.value[2] = { ...reels.value[2], state: 'landed' }
        slotAudio.playReelStop(2, {
          matching: plan.effect === 'win' || plan.effect === 'big-win' || plan.effect === 'jackpot',
          danger: plan.effect === 'bomb'
        })
        triggerRevealAudioAndEffects(outcome, plan, meta)
        const revealBeatMs = isTurbo ? 200 : 450
        scheduleTimeout(finish, revealBeatMs)
      }, reel3Duration)
    }

    if (waitSpinUp > 0) {
      scheduleTimeout(beginDeceleration, waitSpinUp)
    } else {
      beginDeceleration()
    }
  })
}

function abortSpin(): void {
  activeRunToken++
  clearAllTimers()
  phase.value = 'idle'
  tensionActive.value = 'none'
  activeEffect.value = null
  shaking.value = false
  bombFlash.value = false
  showParticles.value = false

  if (props.latest) {
    applyLatestToIdleReels(props.latest)
  } else {
    reels.value = createDefaultReels()
  }

  if (pendingResolve) {
    const resolve = pendingResolve
    pendingResolve = null
    resolve()
  }
}

onUnmounted(() => {
  activeRunToken++
  clearAllTimers()
  pendingResolve = null
})

defineExpose({
  startSpin,
  landOnOutcome,
  abortSpin
})

const formatMoney = (v: number) =>
  new Intl.NumberFormat(locale.value, {
    style: 'currency',
    currency: 'USD',
    maximumFractionDigits: 4
  }).format(v)

const headerBadgeText = computed(() => {
  if (tensionActive.value === 'danger') return t('slots.suspenseBomb')
  if (tensionActive.value === 'gold') return t('slots.suspenseWin')
  if (phase.value === 'spinning' || phase.value === 'settling') return t('slots.playing')
  if (activeEffect.value === 'near-miss') return t('slots.nearMissHint')
  return t('slots.machineHint')
})

/**
 * Visual tone shared by every accent in the cabinet (indicator pips, pills, payline,
 * pointers). Teal follows the Sub2API primary palette; semantic colors only appear
 * at tension / reveal peaks.
 */
type CabinetTone = 'idle' | 'live' | 'gold' | 'danger' | 'win' | 'near'

const tone = computed<CabinetTone>(() => {
  if (tensionActive.value === 'danger' || activeEffect.value === 'bomb') return 'danger'
  if (tensionActive.value === 'gold' || activeEffect.value === 'jackpot' || activeEffect.value === 'big-win') {
    return 'gold'
  }
  if (phase.value === 'spinning' || phase.value === 'settling') return 'live'
  if (activeEffect.value === 'win') return 'win'
  if (activeEffect.value === 'near-miss') return 'near'
  return 'idle'
})

const PILL_CLASS: Record<CabinetTone, string> = {
  idle: 'border-gray-200 bg-white text-gray-600 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-300',
  live: 'border-primary-200 bg-primary-50 text-primary-700 dark:border-primary-800 dark:bg-primary-900/20 dark:text-primary-300',
  gold: 'border-amber-200 bg-amber-50 text-amber-800 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-300',
  danger: 'border-rose-200 bg-rose-50 text-rose-700 dark:border-rose-500/30 dark:bg-rose-500/10 dark:text-rose-300',
  win: 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-500/30 dark:bg-emerald-500/10 dark:text-emerald-300',
  near: 'border-amber-200 bg-amber-50/80 text-amber-700 dark:border-amber-500/30 dark:bg-amber-400/10 dark:text-amber-300'
}

const DOT_CLASS: Record<CabinetTone, string> = {
  idle: 'bg-gray-300 dark:bg-dark-500',
  live: 'bg-primary-500 animate-pulse',
  gold: 'bg-amber-500 animate-pulse',
  danger: 'bg-rose-500 animate-pulse',
  win: 'bg-emerald-500',
  near: 'bg-amber-400'
}

const POINTER_CLASS: Record<CabinetTone, string> = {
  idle: 'text-primary-500/60 dark:text-primary-400/60',
  live: 'text-primary-500 dark:text-primary-400',
  gold: 'text-amber-500 dark:text-amber-400',
  danger: 'text-rose-500 dark:text-rose-400',
  win: 'text-emerald-500 dark:text-emerald-400',
  near: 'text-amber-500/80 dark:text-amber-400/80'
}

const PAYLINE_CLASS: Record<CabinetTone, string> = {
  idle: 'border-primary-500/40 bg-primary-500/[0.04] dark:border-primary-400/30 dark:bg-primary-400/[0.04]',
  live: 'border-primary-500/60 bg-primary-500/[0.06] dark:border-primary-400/50 dark:bg-primary-400/[0.06]',
  gold: 'border-amber-500/80 bg-amber-400/10 shadow-[0_0_18px_rgba(245,158,11,0.28)] dark:border-amber-400/80 dark:shadow-[0_0_20px_rgba(251,191,36,0.3)]',
  danger: 'border-rose-500/80 bg-rose-500/10 shadow-[0_0_18px_rgba(244,63,94,0.26)] dark:border-rose-400/80 dark:shadow-[0_0_20px_rgba(244,63,94,0.32)]',
  win: 'border-emerald-500/80 bg-emerald-500/10 shadow-[0_0_16px_rgba(16,185,129,0.24)] dark:border-emerald-400/80',
  near: 'border-amber-500/50 bg-amber-400/[0.06] dark:border-amber-400/40'
}

const headerBadgeClass = computed(() => PILL_CLASS[tone.value])
const statusBannerClass = computed(() => PILL_CLASS[tone.value])
const statusDotClass = computed(() => DOT_CLASS[tone.value])
const paylinePointerClass = computed(() => POINTER_CLASS[tone.value])
const paylineFrameClass = computed(() => PAYLINE_CLASS[tone.value])

const cabinetRingClass = computed(() => {
  if (tensionActive.value === 'danger' || activeEffect.value === 'bomb') {
    return 'ring-2 ring-rose-400/40 dark:ring-rose-500/40'
  }
  if (tensionActive.value === 'gold' || activeEffect.value === 'jackpot' || activeEffect.value === 'big-win') {
    return 'ring-2 ring-amber-400/40 dark:ring-amber-400/30'
  }
  return ''
})

function toggleClass(on: boolean): string {
  return on
    ? 'border-primary-300 bg-primary-50 text-primary-700 dark:border-primary-700 dark:bg-primary-900/30 dark:text-primary-300'
    : 'border-gray-200 bg-white text-gray-600 hover:bg-gray-50 hover:text-gray-900 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-300 dark:hover:bg-dark-700 dark:hover:text-white'
}

function reelWindowClass(reelIndex: number): string {
  if (reelIndex === 2 && tensionActive.value === 'gold') {
    return 'border-amber-400 shadow-[0_0_20px_rgba(245,158,11,0.3)] ring-2 ring-amber-400/70 dark:border-amber-400/80'
  }
  if (reelIndex === 2 && tensionActive.value === 'danger') {
    return 'border-rose-500 shadow-[0_0_20px_rgba(244,63,94,0.3)] ring-2 ring-rose-500/70 dark:border-rose-400/80'
  }
  return 'border-gray-200/80 shadow-sm dark:border-dark-700'
}

function rowCellClass(reelIndex: number, rowIdx: number, sym: SlotSymbolId): string {
  if (rowIdx !== 1) {
    // Highlight the near-miss adjacent symbol on Reel 3 so the player sees it stopped 1 slot off.
    if (
      reelIndex === 2 &&
      activeEffect.value === 'near-miss' &&
      activePlan.value?.nearMissSymbol === sym &&
      ((rowIdx === 0 && activePlan.value.reel3Neighbors?.top === sym) ||
        (rowIdx === 2 && activePlan.value.reel3Neighbors?.bottom === sym))
    ) {
      return 'rounded-lg bg-amber-50/90 ring-1 ring-inset ring-amber-400/80 dark:bg-amber-400/[0.15] dark:ring-amber-400/60'
    }
    return 'opacity-50 scale-90'
  }

  if (
    phase.value === 'revealed' &&
    (activeEffect.value === 'jackpot' || activeEffect.value === 'big-win' || activeEffect.value === 'win')
  ) {
    return reducedMotion.value ? 'scale-105' : 'slot-win-pop'
  }
  return ''
}

function indicatorPipClass(index: number): string {
  switch (tone.value) {
    case 'danger':
      return 'bg-rose-500 animate-pulse'
    case 'gold':
      return 'bg-amber-500 animate-pulse'
    case 'live':
      return 'bg-primary-500 slot-pip-chase'
    case 'win':
      return 'bg-emerald-500'
    case 'near':
      return index === 2 ? 'bg-amber-400' : 'bg-gray-300 dark:bg-dark-600'
    case 'idle':
    default:
      return index === 0 ? 'bg-primary-500' : 'bg-gray-300 dark:bg-dark-600'
  }
}

function indicatorPipStyle(index: number): Record<string, string> | undefined {
  if (tone.value === 'live') {
    return { animationDelay: `${index * 140}ms` }
  }
  return undefined
}

const statusBannerText = computed(() => {
  if (tensionActive.value === 'danger') return t('slots.suspenseBomb')
  if (tensionActive.value === 'gold') return t('slots.suspenseWin')
  if (phase.value === 'spinning' || phase.value === 'settling') return t('slots.playing')

  const outcome = revealedOutcome.value ?? props.latest?.outcome
  if (outcome) {
    const outcomeText = t(`slots.${outcome}`)
    if (activeEffect.value === 'near-miss') {
      return `${outcomeText} · ${t('slots.nearMissHint')}`
    }
    if (outcome === 'bomb') {
      const bombAmount = revealedMeta.value?.bomb ?? props.latest?.bomb ?? 0
      const entryCost = revealedMeta.value?.cost ?? props.latest?.cost ?? 0
      if (bombAmount > 0 && entryCost > 0) {
        return `${t('slots.result')} · ${outcomeText} · ${t('slots.bombLossTotal', {
          bomb: formatMoney(bombAmount),
          total: formatMoney(bombAmount + entryCost)
        })}`
      }
      if (bombAmount > 0) {
        return `${t('slots.result')} · ${outcomeText} · ${t('slots.bombLossOnly', {
          bomb: formatMoney(bombAmount)
        })}`
      }
      if (entryCost > 0) {
        return `${t('slots.result')} · ${outcomeText} · −${formatMoney(entryCost)}`
      }
      return `${t('slots.result')} · ${outcomeText}`
    }
    const totalWin = (revealedMeta.value?.reward ?? 0) + (revealedMeta.value?.streakBonus ?? 0)
    if (totalWin > 0) {
      return `${t('slots.result')} · ${outcomeText} · +${formatMoney(totalWin)}`
    }
    return `${t('slots.result')} · ${outcomeText}`
  }

  return t('slots.ready')
})

const reelViewportAriaLabel = computed(() => {
  if (phase.value === 'spinning' || phase.value === 'settling') return t('slots.playing')
  const outcome = revealedOutcome.value ?? props.latest?.outcome
  return outcome ? t(`slots.${outcome}`) : t('slots.ready')
})
</script>

<style scoped>
.slot-cabinet {
  --slot-cell-h: 68px;
}

@media (min-width: 640px) {
  .slot-cabinet {
    --slot-cell-h: 84px;
  }
}

.slot-reel-window {
  height: calc(var(--slot-cell-h) * 3);
}

.slot-cell {
  height: var(--slot-cell-h);
}

.slot-spin-track {
  animation: slot-infinite-scroll var(--spin-duration, 360ms) linear infinite;
}

.slot-settle-track {
  animation: slot-reel-land var(--settle-duration, 900ms) cubic-bezier(0.14, 0.94, 0.24, 1.06) forwards;
}

.slot-motion-blur {
  filter: blur(1.2px);
  transform: scaleY(1.05);
}

.slot-motion-blur-soft {
  animation-name: slot-reel-land-blur;
}

.slot-win-pop {
  animation: slot-win-bounce 420ms cubic-bezier(0.22, 1.25, 0.36, 1) forwards;
}

.slot-cabinet-shake {
  animation: slot-cabinet-shake 360ms cubic-bezier(0.36, 0.07, 0.19, 0.97) both;
}

.slot-bomb-flash {
  animation: slot-bomb-flash 360ms ease-out forwards;
}

.slot-sparkle {
  animation: slot-sparkle-burst 680ms cubic-bezier(0.16, 1, 0.3, 1) var(--delay, 0ms) forwards;
}

.slot-pip-chase {
  animation: slot-pip-chase 560ms ease-in-out infinite alternate;
}

@keyframes slot-infinite-scroll {
  from {
    transform: translate3d(0, calc(-7 * var(--slot-cell-h)), 0) scaleY(1.05);
  }
  to {
    transform: translate3d(0, 0, 0) scaleY(1.05);
  }
}

@keyframes slot-reel-land {
  from {
    transform: translate3d(0, calc(-1 * var(--reel-start-rows, 10) * var(--slot-cell-h)), 0);
  }
  to {
    transform: translate3d(0, calc(-1 * var(--reel-end-rows, 3) * var(--slot-cell-h)), 0);
  }
}

@keyframes slot-reel-land-blur {
  0% {
    transform: translate3d(0, calc(-1 * var(--reel-start-rows, 10) * var(--slot-cell-h)), 0);
    filter: blur(1.2px);
  }
  45% {
    filter: blur(0px);
  }
  100% {
    transform: translate3d(0, calc(-1 * var(--reel-end-rows, 3) * var(--slot-cell-h)), 0);
    filter: blur(0px);
  }
}

@keyframes slot-win-bounce {
  0% {
    transform: scale(1);
  }
  45% {
    transform: scale(1.16);
  }
  100% {
    transform: scale(1.06);
  }
}

@keyframes slot-cabinet-shake {
  0%, 100% {
    transform: translate3d(0, 0, 0);
  }
  15% {
    transform: translate3d(-6px, 3px, 0);
  }
  30% {
    transform: translate3d(6px, -3px, 0);
  }
  45% {
    transform: translate3d(-5px, -2px, 0);
  }
  60% {
    transform: translate3d(4px, 2px, 0);
  }
  75% {
    transform: translate3d(-2px, 1px, 0);
  }
}

@keyframes slot-bomb-flash {
  0% {
    opacity: 0.9;
  }
  100% {
    opacity: 0;
  }
}

@keyframes slot-sparkle-burst {
  0% {
    opacity: 1;
    transform: translate3d(0, 0, 0) scale(0.4);
  }
  100% {
    opacity: 0;
    transform: translate3d(var(--tx, 0px), var(--ty, -60px), 0) scale(var(--scale, 1));
  }
}

@keyframes slot-pip-chase {
  from {
    opacity: 0.3;
    transform: scale(0.8);
  }
  to {
    opacity: 1;
    transform: scale(1.15);
  }
}

@media (prefers-reduced-motion: reduce) {
  .slot-spin-track,
  .slot-settle-track,
  .slot-win-pop,
  .slot-cabinet-shake,
  .slot-bomb-flash,
  .slot-sparkle,
  .slot-pip-chase {
    animation: none !important;
  }
  .slot-motion-blur,
  .slot-motion-blur-soft {
    filter: none;
    transform: none;
  }
}
</style>
