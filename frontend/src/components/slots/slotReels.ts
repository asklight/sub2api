export type SlotSymbolId =
  | 'jackpot'
  | 'large'
  | 'medium'
  | 'small'
  | 'refund'
  | 'bomb'
  | 'miss'

export type SlotOutcomeType =
  | 'jackpot'
  | 'large'
  | 'medium'
  | 'small'
  | 'guaranteed'
  | 'refund'
  | 'bomb'
  | 'miss'

export type TensionMode = 'none' | 'gold' | 'danger'

export type RevealEffect =
  | 'jackpot'
  | 'big-win'
  | 'win'
  | 'refund'
  | 'bomb'
  | 'near-miss'
  | 'miss'

export interface SlotSymbolSpec {
  id: SlotSymbolId
  accentClass: string
  glowColor: string
}

export const SLOT_SYMBOLS: readonly SlotSymbolSpec[] = [
  { id: 'jackpot', accentClass: 'text-amber-300', glowColor: 'rgba(251, 191, 36, 0.5)' },
  { id: 'large', accentClass: 'text-fuchsia-300', glowColor: 'rgba(232, 121, 249, 0.45)' },
  { id: 'medium', accentClass: 'text-emerald-300', glowColor: 'rgba(52, 211, 153, 0.45)' },
  { id: 'small', accentClass: 'text-sky-300', glowColor: 'rgba(56, 189, 248, 0.4)' },
  { id: 'refund', accentClass: 'text-indigo-300', glowColor: 'rgba(129, 140, 248, 0.4)' },
  { id: 'bomb', accentClass: 'text-rose-400', glowColor: 'rgba(251, 113, 133, 0.5)' },
  { id: 'miss', accentClass: 'text-slate-400', glowColor: 'rgba(148, 163, 184, 0.25)' }
] as const

export const SLOT_SYMBOL_IDS: readonly SlotSymbolId[] = SLOT_SYMBOLS.map(s => s.id)

export interface ReelPlan {
  targets: [SlotSymbolId, SlotSymbolId, SlotSymbolId]
  tension: TensionMode
  effect: RevealEffect
  nearMissSymbol?: SlotSymbolId
  reel3Neighbors?: {
    top?: SlotSymbolId
    bottom?: SlotSymbolId
  }
}

const NEAR_MISS_CANDIDATES: readonly SlotSymbolId[] = ['jackpot', 'large', 'medium']
const NEAR_MISS_CENTERS: readonly SlotSymbolId[] = ['miss', 'small']

function pickWithRng<T>(items: readonly T[], rng: () => number): T {
  const raw = rng()
  const clamped = Number.isFinite(raw) ? Math.min(0.999999, Math.max(0, raw)) : 0
  return items[Math.floor(clamped * items.length)]
}

export function planOutcomeReels(
  outcome: string,
  rng: () => number = Math.random
): ReelPlan {
  switch (outcome) {
    case 'jackpot':
      return {
        targets: ['jackpot', 'jackpot', 'jackpot'],
        tension: 'gold',
        effect: 'jackpot'
      }
    case 'large':
      return {
        targets: ['large', 'large', 'large'],
        tension: 'gold',
        effect: 'big-win'
      }
    case 'medium':
      return {
        targets: ['medium', 'medium', 'medium'],
        tension: 'gold',
        effect: 'win'
      }
    case 'small':
    case 'guaranteed':
      return {
        targets: ['small', 'small', 'small'],
        tension: 'none',
        effect: 'win'
      }
    case 'refund':
      return {
        targets: ['refund', 'refund', 'refund'],
        tension: 'none',
        effect: 'refund'
      }
    case 'bomb':
      return {
        targets: ['bomb', 'bomb', 'bomb'],
        tension: 'danger',
        effect: 'bomb'
      }
    case 'miss':
    default: {
      if (rng() < 0.35) {
        const teaseSymbol = pickWithRng(NEAR_MISS_CANDIDATES, rng)
        const centerSymbol = pickWithRng(NEAR_MISS_CENTERS, rng)
        const placeOnTop = rng() < 0.5
        return {
          targets: [teaseSymbol, teaseSymbol, centerSymbol],
          tension: 'gold',
          effect: 'near-miss',
          nearMissSymbol: teaseSymbol,
          reel3Neighbors: placeOnTop ? { top: teaseSymbol } : { bottom: teaseSymbol }
        }
      }

      const first = pickWithRng(SLOT_SYMBOL_IDS, rng)
      const secondPool = SLOT_SYMBOL_IDS.filter(id => id !== first)
      const second = pickWithRng(secondPool, rng)
      const thirdPool = SLOT_SYMBOL_IDS.filter(id => id !== second)
      const third = pickWithRng(thirdPool, rng)
      return {
        targets: [first, second, third],
        tension: 'none',
        effect: 'miss'
      }
    }
  }
}

export const REEL_BUFFER_ROWS = 3

/**
 * Builds a deceleration strip for one reel.
 * Indices [0..REEL_BUFFER_ROWS-1] are off-screen overshoot buffer rows above the top peek.
 * Index REEL_BUFFER_ROWS is the top peek row, REEL_BUFFER_ROWS + 1 is the center payline,
 * and REEL_BUFFER_ROWS + 2 is the bottom peek row.
 */
export function buildDecelerationStrip(
  reelIndex: number,
  plan: ReelPlan,
  totalLength: number,
  rng: () => number = Math.random
): SlotSymbolId[] {
  const target = plan.targets[reelIndex] ?? 'miss'
  const pickDifferent = (excluded: SlotSymbolId[]): SlotSymbolId => {
    const pool = SLOT_SYMBOL_IDS.filter(id => !excluded.includes(id))
    return pickWithRng(pool.length ? pool : SLOT_SYMBOL_IDS, rng)
  }

  let topPeek: SlotSymbolId
  let bottomPeek: SlotSymbolId

  if (reelIndex === 2 && plan.reel3Neighbors) {
    topPeek = plan.reel3Neighbors.top ?? pickDifferent([target, plan.targets[0]])
    bottomPeek = plan.reel3Neighbors.bottom ?? pickDifferent([target, plan.targets[0], topPeek])
  } else {
    topPeek = pickDifferent([target])
    bottomPeek = pickDifferent([target, topPeek])
  }

  const effectiveLength = Math.max(REEL_BUFFER_ROWS + 4, totalLength)
  const strip: SlotSymbolId[] = []

  // Overshoot safety buffer above topPeek.
  for (let i = 0; i < REEL_BUFFER_ROWS; i++) {
    const prev = strip[i - 1]
    strip.push(pickDifferent(prev ? [prev, topPeek] : [topPeek]))
  }

  // Visible resting window: [topPeek, target, bottomPeek].
  strip.push(topPeek, target, bottomPeek)

  // Remaining scroll-through tail symbols (start of downward travel).
  while (strip.length < effectiveLength) {
    const prev = strip[strip.length - 1]
    strip.push(pickDifferent([prev]))
  }

  return strip
}

export function buildStaticReelWindow(
  reelIndex: number,
  centerSymbol: SlotSymbolId,
  neighbors?: { top?: SlotSymbolId; bottom?: SlotSymbolId }
): [SlotSymbolId, SlotSymbolId, SlotSymbolId] {
  const idx = SLOT_SYMBOL_IDS.indexOf(centerSymbol)
  const safeIdx = idx >= 0 ? idx : SLOT_SYMBOL_IDS.length - 1
  const fallbackTop = SLOT_SYMBOL_IDS[(safeIdx + 2 + reelIndex) % SLOT_SYMBOL_IDS.length]
  const fallbackBottom = SLOT_SYMBOL_IDS[(safeIdx + 4 + reelIndex) % SLOT_SYMBOL_IDS.length]
  return [
    neighbors?.top ?? fallbackTop,
    centerSymbol,
    neighbors?.bottom ?? fallbackBottom
  ]
}
