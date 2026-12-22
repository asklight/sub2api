import { describe, expect, it } from 'vitest'
import {
  REEL_BUFFER_ROWS,
  SLOT_SYMBOLS,
  SLOT_SYMBOL_IDS,
  buildDecelerationStrip,
  planOutcomeReels
} from '../slotReels'

function seqRng(values: number[]): () => number {
  let index = 0
  return () => {
    const val = values[index % values.length]
    index++
    return val
  }
}

describe('slotReels', () => {
  it('defines 7 distinct symbol identifiers', () => {
    expect(SLOT_SYMBOLS).toHaveLength(7)
    expect(new Set(SLOT_SYMBOL_IDS)).toEqual(
      new Set(['jackpot', 'large', 'medium', 'small', 'mini', 'bomb', 'miss'])
    )
  })

  it('maps winning, mini, legacy refund, and bomb outcomes to matching 3-reel targets and tension modes', () => {
    expect(planOutcomeReels('jackpot')).toEqual({
      targets: ['jackpot', 'jackpot', 'jackpot'],
      tension: 'gold',
      effect: 'jackpot'
    })
    expect(planOutcomeReels('large')).toEqual({
      targets: ['large', 'large', 'large'],
      tension: 'gold',
      effect: 'big-win'
    })
    expect(planOutcomeReels('medium')).toEqual({
      targets: ['medium', 'medium', 'medium'],
      tension: 'gold',
      effect: 'win'
    })
    expect(planOutcomeReels('small')).toEqual({
      targets: ['small', 'small', 'small'],
      tension: 'none',
      effect: 'win'
    })
    expect(planOutcomeReels('guaranteed')).toEqual({
      targets: ['small', 'small', 'small'],
      tension: 'none',
      effect: 'win'
    })
    expect(planOutcomeReels('mini')).toEqual({
      targets: ['mini', 'mini', 'mini'],
      tension: 'none',
      effect: 'win'
    })
    expect(planOutcomeReels('refund')).toEqual({
      targets: ['mini', 'mini', 'mini'],
      tension: 'none',
      effect: 'win'
    })
    expect(planOutcomeReels('bomb')).toEqual({
      targets: ['bomb', 'bomb', 'bomb'],
      tension: 'danger',
      effect: 'bomb'
    })
  })

  it('creates near-miss drama on miss rounds when rng < 0.35 and places matching symbol adjacent on Reel 3', () => {
    // rng: 0.1 (< 0.35 near miss), 0.0 -> 'jackpot', 0.0 -> 'miss', 0.1 (< 0.5 -> top neighbor)
    const topPlan = planOutcomeReels('miss', seqRng([0.1, 0.0, 0.0, 0.1]))
    expect(topPlan.targets).toEqual(['jackpot', 'jackpot', 'miss'])
    expect(topPlan.tension).toBe('gold')
    expect(topPlan.effect).toBe('near-miss')
    expect(topPlan.nearMissSymbol).toBe('jackpot')
    expect(topPlan.reel3Neighbors).toEqual({ top: 'jackpot' })

    const topStrip = buildDecelerationStrip(2, topPlan, 34, seqRng([0.2, 0.5, 0.8]))
    expect(topStrip[REEL_BUFFER_ROWS]).toBe('jackpot')
    expect(topStrip[REEL_BUFFER_ROWS + 1]).toBe('miss')
    expect(topStrip[REEL_BUFFER_ROWS + 2]).not.toBe('jackpot')

    // rng: 0.2 (< 0.35 near miss), 0.4 -> 'large', 0.6 -> 'small', 0.8 (>= 0.5 -> bottom neighbor)
    const bottomPlan = planOutcomeReels('miss', seqRng([0.2, 0.4, 0.6, 0.8]))
    expect(bottomPlan.targets).toEqual(['large', 'large', 'small'])
    expect(bottomPlan.tension).toBe('gold')
    expect(bottomPlan.effect).toBe('near-miss')
    expect(bottomPlan.reel3Neighbors).toEqual({ bottom: 'large' })

    const bottomStrip = buildDecelerationStrip(2, bottomPlan, 34, seqRng([0.3, 0.7]))
    expect(bottomStrip[REEL_BUFFER_ROWS]).not.toBe('large')
    expect(bottomStrip[REEL_BUFFER_ROWS + 1]).toBe('small')
    expect(bottomStrip[REEL_BUFFER_ROWS + 2]).toBe('large')
  })

  it('never creates false tension or 3-of-a-kind on normal miss rounds (rng >= 0.35)', () => {
    for (let step = 0; step < 30; step++) {
      const r1 = 0.35 + (step % 6) * 0.1
      const r2 = (step * 0.17) % 1
      const r3 = (step * 0.31) % 1
      const r4 = (step * 0.47) % 1
      const plan = planOutcomeReels('miss', seqRng([r1, r2, r3, r4]))
      expect(plan.tension).toBe('none')
      expect(plan.effect).toBe('miss')
      expect(plan.targets[0]).not.toBe(plan.targets[1])
      expect(new Set(plan.targets).size).toBeGreaterThan(1)
    }
  })
})
