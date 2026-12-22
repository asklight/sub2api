import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, type VueWrapper } from '@vue/test-utils'
import { nextTick } from 'vue'
import { createI18n } from 'vue-i18n'
import SlotRewardDialog from '../SlotRewardDialog.vue'
import enSlots from '@/i18n/locales/en/slots'
import type { SlotRound } from '@/api/slots'

let wrapper: VueWrapper | undefined

const round = (overrides: Partial<SlotRound> = {}): SlotRound => ({
  id: 1,
  request_id: 'req-1',
  date: '2026-12-07',
  tier: 'free',
  outcome: 'small',
  cost: 0,
  principal: 0,
  reward: 0.5,
  streak_bonus: 0,
  bomb: 0,
  streak: 2,
  status: 'pending',
  awarded: 0,
  balance_after: 100,
  created_at: new Date().toISOString(),
  expires_at: new Date(Date.now() + 60000).toISOString(),
  settled_at: null,
  ...overrides
})

type Props = InstanceType<typeof SlotRewardDialog>['$props']

function mountDialog(props: Partial<Props>) {
  wrapper = mount(SlotRewardDialog, {
    props: { pending: null, ...props } as Props,
    attachTo: document.body,
    global: {
      stubs: { teleport: true },
      plugins: [createI18n({ legacy: false, locale: 'en', messages: { en: { slots: enSlots } } })]
    }
  })
  return wrapper
}

const pressEscape = () => document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))

beforeEach(() => {
  window.matchMedia = ((query: string) => ({
    matches: query.includes('prefers-reduced-motion') ? false : true,
    media: query,
    onchange: null,
    addListener: vi.fn(),
    removeListener: vi.fn(),
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
    dispatchEvent: vi.fn()
  })) as unknown as typeof window.matchMedia
})
afterEach(() => {
  wrapper?.unmount()
  wrapper = undefined
})

describe('SlotRewardDialog', () => {
  it('renders the reward choice stage with matching emblem, hero, breakdown and countdown, without probabilities', async () => {
    const w = mountDialog({ pending: round({ outcome: 'jackpot', reward: 20, streak_bonus: 5, principal: 2 }), seconds: 30 })
    await nextTick()

    expect(w.text()).toContain(enSlots.rewardTitle)
    expect(w.get('[data-testid="slots-reward-hero"] [data-symbol]').attributes('data-symbol')).toBe('jackpot')
    expect(w.get('[data-testid="slots-reward-hero"]').attributes('data-tier-tone')).toBe('gold')
    expect(w.get('[data-testid="slots-reward-total"]').text()).toBe('$25.00')
    expect(w.text()).toContain('Jackpot')
    expect(w.text()).toContain('2 wins in a row')

    const breakdown = w.get('[data-testid="slots-reward-breakdown"]').text()
    expect(breakdown).toContain(`${enSlots.baseReward}$20.00`)
    expect(breakdown).toContain(`${enSlots.streakReward}+$5.00`)
    expect(breakdown).toContain(`${enSlots.principal}$2.00`)

    expect(w.get('[data-testid="slots-countdown-bar"]').attributes('style')).toContain('width: 50%')
    expect(w.text()).toContain('Collects automatically in 30s')
    expect(w.text()).toContain(enSlots.doubleRisk)
    expect(w.text()).not.toMatch(/%/)

    expect(w.get('[data-testid="slots-reward-collect"]').text()).toBe('Collect $25.00')
    expect(w.get('[data-testid="slots-reward-double"]').text()).toContain('Double to $50.00')

    await w.get('[data-testid="slots-reward-double"]').trigger('click')
    expect(w.emitted('double')).toHaveLength(1)
    await w.get('[aria-label="Close modal"]').trigger('click')
    expect(w.emitted('collect')).toHaveLength(1)
  })

  it('uses the sky tone and mini emblem for paid mini prizes without principal rows', async () => {
    const w = mountDialog({ pending: round({ tier: 'premium', outcome: 'mini', cost: 20, reward: 20, streak: 0 }), seconds: 45 })
    await nextTick()
    expect(w.get('[data-testid="slots-reward-hero"] [data-symbol]').attributes('data-symbol')).toBe('mini')
    expect(w.get('[data-testid="slots-reward-hero"]').attributes('data-tier-tone')).toBe('sky')
    expect(w.get('[data-testid="slots-reward-total"]').text()).toBe('$20.00')
    expect(w.text()).toContain(enSlots.mini)
    expect(w.text()).not.toContain(enSlots.principal)
  })

  it('uses the teal tone for small prizes and disables doubling once the countdown ends', async () => {
    const w = mountDialog({ pending: round(), seconds: 0 })
    await nextTick()
    expect(w.get('[data-testid="slots-reward-hero"]').attributes('data-tier-tone')).toBe('primary')
    expect(w.get('[data-testid="slots-reward-double"]').attributes('disabled')).toBeDefined()
  })

  it('locks close and Escape while the doubling flip is running', async () => {
    const w = mountDialog({ pending: round(), doubling: true, settling: true, seconds: 40 })
    await nextTick()

    expect(w.find('[data-testid="slots-doubling"]').exists()).toBe(true)
    expect(w.find('[data-testid="slots-flip-coin"]').classes()).toContain('slot-flip-coin')
    expect(w.text()).toContain(enSlots.doublingTitle)
    expect(w.text()).toContain('$0.50')
    expect(w.text()).toContain('$1.00')
    expect(w.find('[aria-label="Close modal"]').exists()).toBe(false)
    expect(w.find('[data-testid="slots-reward-double"]').exists()).toBe(false)

    pressEscape()
    expect(w.emitted('collect')).toBeUndefined()
    expect(w.emitted('dismiss-result')).toBeUndefined()
  })

  it('shows an unmistakable success result after the flip and emits dismiss-result on continue', async () => {
    const w = mountDialog({ pending: round(), doubling: true, settling: true, seconds: 40 })
    await nextTick()
    await w.setProps({
      pending: null,
      doubling: false,
      doubleResult: { round: round({ status: 'doubled', awarded: 1, balance_after: 101, principal: 3 }), originalTotal: 0.5 }
    })
    await nextTick()
    await nextTick()

    const result = w.get('[data-testid="slots-double-result"]')
    expect(result.attributes('data-result')).toBe('doubled')
    expect(w.text()).toContain(enSlots.doubleWinTitle)
    expect(w.get('[data-testid="slots-double-before"]').text()).toBe('$0.50')
    expect(w.get('[data-testid="slots-double-after"]').text()).toBe('+$1.00')
    expect(w.get('[data-testid="slots-balance-after"]').text()).toBe('$101.00')
    expect(result.text()).toContain(`${enSlots.principal}$3.00`)
    expect(w.find('[data-testid="slots-double-sparkles"]').exists()).toBe(true)
    expect(w.text()).not.toMatch(/%/)

    const cont = w.get('[data-testid="slots-double-result-continue"]')
    expect(cont.text()).toBe('Done')
    expect(document.activeElement).toBe(cont.element)
    await cont.trigger('click')
    expect(w.emitted('dismiss-result')).toHaveLength(1)

    pressEscape()
    expect(w.emitted('dismiss-result')).toHaveLength(2)
  })

  it('shows an unmistakable failure result with the preserved stake and a batch continue action', async () => {
    const w = mountDialog({
      pending: null,
      batchLeft: 3,
      doubleResult: { round: round({ status: 'double_lost', awarded: 0, principal: 2, balance_after: 102 }), originalTotal: 0.5 }
    })
    await nextTick()

    expect(w.get('[data-testid="slots-double-result"]').attributes('data-result')).toBe('double_lost')
    expect(w.text()).toContain(enSlots.doubleLoseTitle)
    expect(w.text()).not.toContain(enSlots.doubleWinTitle)
    expect(w.get('[data-testid="slots-double-before"]').text()).toBe('$0.50')
    expect(w.get('[data-testid="slots-double-after"]').text()).toBe('$0.00')
    expect(w.text()).toContain(enSlots.doubleLost)
    expect(w.get('[data-testid="slots-principal-kept"]').text()).toBe('Returned stake $2.00 preserved')
    expect(w.get('[data-testid="slots-balance-after"]').text()).toBe('$102.00')
    expect(w.find('[data-testid="slots-double-sparkles"]').exists()).toBe(false)
    expect(w.text()).not.toMatch(/%/)

    const cont = w.get('[data-testid="slots-double-result-continue"]')
    expect(cont.text()).toBe('Next spin (3 left)')
    await cont.trigger('click')
    expect(w.emitted('dismiss-result')).toHaveLength(1)
    await w.get('[aria-label="Close modal"]').trigger('click')
    expect(w.emitted('dismiss-result')).toHaveLength(2)
    expect(w.emitted('collect')).toBeUndefined()
  })
})
