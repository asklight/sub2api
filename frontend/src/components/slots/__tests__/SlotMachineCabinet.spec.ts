import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, type VueWrapper } from '@vue/test-utils'
import { nextTick } from 'vue'
import { createI18n } from 'vue-i18n'
import SlotMachineCabinet from '../SlotMachineCabinet.vue'
import enSlots from '@/i18n/locales/en/slots'
import { slotAudio } from '@/utils/slotAudio'

let wrapper: VueWrapper | undefined
let reducedMotionMatch = false

function mountCabinet() {
  wrapper = mount(SlotMachineCabinet, {
    global: {
      plugins: [
        createI18n({
          legacy: false,
          locale: 'en',
          messages: { en: { slots: enSlots } }
        })
      ]
    }
  })
  return wrapper
}

describe('SlotMachineCabinet', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    localStorage.clear()
    slotAudio.setEnabled(true)
    reducedMotionMatch = false
    window.matchMedia = ((query: string) => ({
      matches: query.includes('prefers-reduced-motion') ? reducedMotionMatch : true,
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
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  it('renders 3 reels with 3 rows each and no probability or balance-tier wording', () => {
    mountCabinet()
    const reels = wrapper!.findAll('[data-reel-index]')
    expect(reels).toHaveLength(3)
    for (const reel of reels) {
      expect(reel.findAll('[data-row]')).toHaveLength(3)
    }

    const text = wrapper!.text()
    expect(text).not.toMatch(/%/)
    expect(text).not.toContain('balance')
    expect(text).not.toContain('probability')
  })

  it('toggles turbo and sound controls with localStorage persistence', async () => {
    mountCabinet()
    const turboBtn = wrapper!.get('[data-testid="slots-turbo-toggle"]')
    const soundBtn = wrapper!.get('[data-testid="slots-sound-toggle"]')

    expect(turboBtn.attributes('aria-pressed')).toBe('false')
    expect(soundBtn.attributes('aria-pressed')).toBe('true')

    await turboBtn.trigger('click')
    await soundBtn.trigger('click')

    expect(turboBtn.attributes('aria-pressed')).toBe('true')
    expect(soundBtn.attributes('aria-pressed')).toBe('false')
    expect(localStorage.getItem('slots-turbo-mode')).toBe('true')
    expect(localStorage.getItem('slots-sound-enabled')).toBe('false')
  })

  it('runs staggered landings with gold tension mode on jackpot and resolves after reveal beat', async () => {
    mountCabinet()
    const vm = wrapper!.vm as unknown as {
      startSpin: () => void
      landOnOutcome: (outcome: string, meta?: { reward?: number }) => Promise<void>
    }

    vm.startSpin()
    await nextTick()
    expect(wrapper!.attributes('data-phase')).toBe('spinning')
    expect(wrapper!.findAll('[data-reel-state="spinning"]')).toHaveLength(3)

    let settled = false
    const landPromise = vm.landOnOutcome('jackpot', { reward: 50 }).then(() => {
      settled = true
    })

    // Minimum spin-up is 380ms
    await vi.advanceTimersByTimeAsync(380)
    await nextTick()
    expect(wrapper!.attributes('data-phase')).toBe('settling')
    expect(wrapper!.findAll('[data-reel-state="settling"]')).toHaveLength(3)

    // Reel 1 lands at 1000ms total
    await vi.advanceTimersByTimeAsync(620)
    await nextTick()
    expect(wrapper!.get('[data-reel-index="0"]').attributes('data-reel-state')).toBe('landed')
    expect(wrapper!.get('[data-reel-index="1"]').attributes('data-reel-state')).toBe('settling')

    // Reel 2 lands at 1600ms total -> activates gold tension mode on Reel 3
    await vi.advanceTimersByTimeAsync(600)
    await nextTick()
    expect(wrapper!.get('[data-reel-index="1"]').attributes('data-reel-state')).toBe('landed')
    expect(wrapper!.attributes('data-tension')).toBe('gold')
    expect(wrapper!.text()).toContain(enSlots.suspenseWin)
    expect(settled).toBe(false)

    // Reel 3 lands at 3250ms total -> reveal beat (450ms) begins
    await vi.advanceTimersByTimeAsync(1650)
    await nextTick()
    expect(wrapper!.get('[data-reel-index="2"]').attributes('data-reel-state')).toBe('landed')
    expect(wrapper!.attributes('data-effect')).toBe('jackpot')
    expect(wrapper!.text()).toContain('$50')
    expect(settled).toBe(false)

    // After 450ms reveal beat -> promise resolves
    await vi.advanceTimersByTimeAsync(450)
    await landPromise
    expect(settled).toBe(true)
  })

  it('activates danger tension, impact shake, and shows exact bomb deduction on free and paid tiers', async () => {
    mountCabinet()
    const vm = wrapper!.vm as unknown as {
      startSpin: () => void
      landOnOutcome: (outcome: string, meta?: { bomb?: number; cost?: number }) => Promise<void>
    }

    vm.startSpin()
    const landPromise = vm.landOnOutcome('bomb', { bomb: 1.5, cost: 0 })

    await vi.advanceTimersByTimeAsync(1600)
    await nextTick()
    expect(wrapper!.attributes('data-tension')).toBe('danger')
    expect(wrapper!.text()).toContain(enSlots.suspenseBomb)

    await vi.advanceTimersByTimeAsync(1650)
    await nextTick()
    expect(wrapper!.attributes('data-effect')).toBe('bomb')
    expect(wrapper!.classes()).toContain('slot-cabinet-shake')
    expect(wrapper!.get('[data-testid="slots-status-banner"]').text()).toContain('Bomb penalty −$1.50')

    await vi.advanceTimersByTimeAsync(450)
    await landPromise

    // Paid tier bomb shows both bomb penalty and combined total loss (bomb + entry fee).
    vm.startSpin()
    const paidPromise = vm.landOnOutcome('bomb', { bomb: 12.34, cost: 20 })
    await vi.advanceTimersByTimeAsync(3250)
    await nextTick()
    expect(wrapper!.get('[data-testid="slots-status-banner"]').text()).toContain('Bomb penalty −$12.34 (total −$32.34)')
    await vi.advanceTimersByTimeAsync(450)
    await paidPromise
  })

  it('accelerates landings in turbo mode', async () => {
    localStorage.setItem('slots-turbo-mode', 'true')
    mountCabinet()
    const vm = wrapper!.vm as unknown as {
      startSpin: () => void
      landOnOutcome: (outcome: string, meta?: { reward?: number }) => Promise<void>
    }

    vm.startSpin()
    let settled = false
    const landPromise = vm.landOnOutcome('small', { reward: 0.5 }).then(() => {
      settled = true
    })

    await vi.advanceTimersByTimeAsync(800)
    await nextTick()
    expect(wrapper!.attributes('data-effect')).toBe('win')
    expect(settled).toBe(false)

    await vi.advanceTimersByTimeAsync(200)
    await landPromise
    expect(settled).toBe(true)
  })

  it('uses short settle without shake or particles when prefers-reduced-motion is active', async () => {
    reducedMotionMatch = true
    mountCabinet()
    const vm = wrapper!.vm as unknown as {
      startSpin: () => void
      landOnOutcome: (outcome: string, meta?: { bomb?: number }) => Promise<void>
    }

    vm.startSpin()
    let settled = false
    const landPromise = vm.landOnOutcome('bomb', { bomb: 2 }).then(() => {
      settled = true
    })

    await vi.advanceTimersByTimeAsync(220)
    await nextTick()
    expect(wrapper!.attributes('data-effect')).toBe('bomb')
    expect(wrapper!.classes()).not.toContain('slot-cabinet-shake')

    await vi.advanceTimersByTimeAsync(80)
    await landPromise
    expect(settled).toBe(true)
  })

  it('aborts spin cleanly and clears pending animations', async () => {
    mountCabinet()
    const vm = wrapper!.vm as unknown as {
      startSpin: () => void
      landOnOutcome: (outcome: string) => Promise<void>
      abortSpin: () => void
    }

    vm.startSpin()
    await nextTick()
    expect(wrapper!.attributes('data-phase')).toBe('spinning')

    let resolved = false
    const promise = vm.landOnOutcome('medium').then(() => {
      resolved = true
    })
    vm.abortSpin()
    await promise
    await nextTick()

    expect(resolved).toBe(true)
    expect(wrapper!.attributes('data-phase')).toBe('idle')
    expect(wrapper!.attributes('data-tension')).toBe('none')
  })
})
