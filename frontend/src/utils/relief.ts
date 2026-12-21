import type { ReliefConfig } from '@/api/relief'

export const RELIEF_DEFAULT_CONFIG: ReliefConfig = {
  enabled: false,
  threshold_cents: 500,
  principal_cents: 1000,
  interest_bps: 500,
  term_days: 7,
  cooldown_days: 7,
  min_account_days: 7,
  daily_cap_cents: 10000,
  reserve_cents: 100
}

export function centsToUsd(value: number): number {
  return value / 100
}

export function usdToCents(value: number): number {
  return Math.round(value * 100)
}

export function usableBalanceCents(balance: number): number {
  if (!Number.isFinite(balance) || balance <= 0) return 0
  return Math.floor(balance * 100 + 1e-9)
}

export function parseUsdToCents(value: string): number | null {
  return parseDecimalPlaces(value, 2)
}

export function parsePercentToBps(value: string): number | null {
  return parseDecimalPlaces(value, 2)
}

function parseDecimalPlaces(value: string, places: number): number | null {
  const trimmed = value.trim()
  if (!trimmed) return null
  const match = /^(\d*)(?:\.(\d+))?$/.exec(trimmed)
  if (!match || (!match[1] && !match[2])) return null
  const fraction = match[2] ?? ''
  if (fraction.length > places) return null
  const whole = match[1] ? Number(match[1]) : 0
  const padded = fraction.padEnd(places, '0')
  return whole * 10 ** places + (padded ? Number(padded) : 0)
}

export function formatUsdInput(cents: number): string {
  return (cents / 100).toFixed(2)
}

export function formatPercentInput(bps: number): string {
  return (bps / 100).toFixed(2).replace(/\.?0+$/, '') || '0'
}

export function bpsToPercent(value: number): number {
  return value / 100
}

export function percentToBps(value: number): number {
  return Math.round(value * 100)
}

export function roundHalfUpDiv(numerator: number, denominator: number): number {
  return Math.floor((numerator + Math.floor(denominator / 2)) / denominator)
}

export function calculateReliefInterestCents(principalCents: number, interestBps: number): number {
  return roundHalfUpDiv(principalCents * interestBps, 10000)
}

export function calculateReliefTotalCents(principalCents: number, interestBps: number): number {
  return principalCents + calculateReliefInterestCents(principalCents, interestBps)
}

export function formatReliefUsd(value: number, locale: string): string {
  return new Intl.NumberFormat(locale, {
    style: 'currency',
    currency: 'USD',
    minimumFractionDigits: 2,
    maximumFractionDigits: 2
  }).format(value)
}

export function formatReliefPercent(bps: number, locale: string): string {
  return new Intl.NumberFormat(locale, {
    style: 'percent',
    minimumFractionDigits: 0,
    maximumFractionDigits: 2
  }).format(bps / 10000)
}

export function formatReliefDateTime(value: string | null | undefined, locale: string): string {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return new Intl.DateTimeFormat(locale, {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false
  }).format(date)
}

export function isWholeNumberInRange(value: number, min: number, max: number): boolean {
  return Number.isInteger(value) && value >= min && value <= max
}

export function validateReliefConfig(config: ReliefConfig): string | null {
  if (typeof config.enabled !== 'boolean') return 'enabled'
  if (!isWholeNumberInRange(config.threshold_cents, 1, 100000)) return 'threshold_cents'
  if (!isWholeNumberInRange(config.principal_cents, 1, 100000)) return 'principal_cents'
  if (!isWholeNumberInRange(config.interest_bps, 0, 1000)) return 'interest_bps'
  if (!isWholeNumberInRange(config.term_days, 1, 90)) return 'term_days'
  if (!isWholeNumberInRange(config.cooldown_days, 0, 365)) return 'cooldown_days'
  if (!isWholeNumberInRange(config.min_account_days, 0, 365)) return 'min_account_days'
  if (!isWholeNumberInRange(config.daily_cap_cents, config.principal_cents, 10000000)) {
    return 'daily_cap_cents'
  }
  if (!isWholeNumberInRange(config.reserve_cents, 0, 100000)) return 'reserve_cents'
  return null
}
