import { describe, expect, it } from 'vitest'
import {
  RELIEF_DEFAULT_CONFIG,
  calculateReliefInterestCents,
  calculateReliefTotalCents,
  formatPercentInput,
  formatUsdInput,
  parsePercentToBps,
  parseUsdToCents,
  usableBalanceCents,
  validateReliefConfig
} from '@/utils/relief'

describe('relief amount and rate conversion', () => {
  it('converts USD and percentage inputs to exact cents and basis points', () => {
    expect(parseUsdToCents('0.01')).toBe(1)
    expect(parseUsdToCents('12.34')).toBe(1234)
    expect(parseUsdToCents('12.3')).toBe(1230)
    expect(parseUsdToCents('12.345')).toBeNull()
    expect(parsePercentToBps('1.25')).toBe(125)
    expect(parsePercentToBps('0.1')).toBe(10)
    expect(parsePercentToBps('10.001')).toBeNull()
    expect(parseUsdToCents('-1')).toBeNull()
    expect(parseUsdToCents('abc')).toBeNull()
  })

  it('formats saved values back into editable inputs without losing integer precision', () => {
    expect(formatUsdInput(1)).toBe('0.01')
    expect(formatUsdInput(100000)).toBe('1000.00')
    expect(formatPercentInput(500)).toBe('5')
    expect(formatPercentInput(125)).toBe('1.25')
    expect(formatPercentInput(0)).toBe('0')
  })

  it('only exposes whole cents from a balance without rounding up', () => {
    expect(usableBalanceCents(1.15)).toBe(115)
    expect(usableBalanceCents(1.239)).toBe(123)
    expect(usableBalanceCents(0.009)).toBe(0)
    expect(usableBalanceCents(-1)).toBe(0)
    expect(usableBalanceCents(Number.NaN)).toBe(0)
  })

  it('rounds one-time interest to the nearest cent using half-up rounding', () => {
    expect(calculateReliefInterestCents(1000, 500)).toBe(50)
    expect(calculateReliefInterestCents(1, 1000)).toBe(0)
    expect(calculateReliefInterestCents(150, 500)).toBe(8)
    expect(calculateReliefInterestCents(250, 500)).toBe(13)
    expect(calculateReliefTotalCents(250, 500)).toBe(263)
  })

  it('validates every config range and the daily cap relative to principal', () => {
    expect(validateReliefConfig(RELIEF_DEFAULT_CONFIG)).toBeNull()
    expect(validateReliefConfig({ ...RELIEF_DEFAULT_CONFIG, threshold_cents: 0 })).toBe('threshold_cents')
    expect(validateReliefConfig({ ...RELIEF_DEFAULT_CONFIG, principal_cents: 100001 })).toBe('principal_cents')
    expect(validateReliefConfig({ ...RELIEF_DEFAULT_CONFIG, interest_bps: 1001 })).toBe('interest_bps')
    expect(validateReliefConfig({ ...RELIEF_DEFAULT_CONFIG, term_days: 91 })).toBe('term_days')
    expect(validateReliefConfig({ ...RELIEF_DEFAULT_CONFIG, cooldown_days: 366 })).toBe('cooldown_days')
    expect(validateReliefConfig({ ...RELIEF_DEFAULT_CONFIG, min_account_days: 366 })).toBe('min_account_days')
    expect(validateReliefConfig({ ...RELIEF_DEFAULT_CONFIG, daily_cap_cents: 999 })).toBe('daily_cap_cents')
    expect(validateReliefConfig({ ...RELIEF_DEFAULT_CONFIG, daily_cap_cents: 10000001 })).toBe('daily_cap_cents')
    expect(validateReliefConfig({ ...RELIEF_DEFAULT_CONFIG, reserve_cents: 100001 })).toBe('reserve_cents')
  })
})
