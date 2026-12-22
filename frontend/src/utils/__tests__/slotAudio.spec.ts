import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { SlotAudioController, slotAudio } from '../slotAudio'

function createMockAudioContext() {
  const oscNodes: Array<{
    type: string
    frequency: { setValueAtTime: ReturnType<typeof vi.fn>; exponentialRampToValueAtTime: ReturnType<typeof vi.fn> }
    connect: ReturnType<typeof vi.fn>
    start: ReturnType<typeof vi.fn>
    stop: ReturnType<typeof vi.fn>
  }> = []

  const gainNodes: Array<{
    gain: {
      setValueAtTime: ReturnType<typeof vi.fn>
      linearRampToValueAtTime: ReturnType<typeof vi.fn>
      exponentialRampToValueAtTime: ReturnType<typeof vi.fn>
    }
    connect: ReturnType<typeof vi.fn>
  }> = []

  const bufferSources: Array<{
    buffer: unknown
    connect: ReturnType<typeof vi.fn>
    start: ReturnType<typeof vi.fn>
    stop: ReturnType<typeof vi.fn>
  }> = []

  const resume = vi.fn().mockResolvedValue(undefined)

  const ctx = {
    state: 'suspended' as AudioContextState,
    currentTime: 10,
    sampleRate: 44100,
    destination: {},
    resume,
    createOscillator: vi.fn(() => {
      const node = {
        type: 'sine',
        frequency: {
          setValueAtTime: vi.fn(),
          exponentialRampToValueAtTime: vi.fn()
        },
        connect: vi.fn(),
        start: vi.fn(),
        stop: vi.fn()
      }
      oscNodes.push(node)
      return node
    }),
    createGain: vi.fn(() => {
      const node = {
        gain: {
          setValueAtTime: vi.fn(),
          linearRampToValueAtTime: vi.fn(),
          exponentialRampToValueAtTime: vi.fn()
        },
        connect: vi.fn()
      }
      gainNodes.push(node)
      return node
    }),
    createBiquadFilter: vi.fn(() => ({
      type: 'lowpass',
      frequency: {
        setValueAtTime: vi.fn(),
        exponentialRampToValueAtTime: vi.fn()
      },
      connect: vi.fn()
    })),
    createBuffer: vi.fn((_channels: number, length: number) => ({
      getChannelData: () => new Float32Array(length)
    })),
    createBufferSource: vi.fn(() => {
      const node = {
        buffer: null,
        connect: vi.fn(),
        start: vi.fn(),
        stop: vi.fn()
      }
      bufferSources.push(node)
      return node
    })
  }

  return { ctx, oscNodes, gainNodes, bufferSources, resume }
}

describe('slotAudio', () => {
  const originalAudioContext = (globalThis as unknown as { AudioContext?: unknown }).AudioContext
  const originalWebkitAudioContext = (globalThis as unknown as { webkitAudioContext?: unknown }).webkitAudioContext

  beforeEach(() => {
    localStorage.clear()
    slotAudio.setEnabled(true)
    delete (globalThis as unknown as { AudioContext?: unknown }).AudioContext
    delete (globalThis as unknown as { webkitAudioContext?: unknown }).webkitAudioContext
  })

  afterEach(() => {
    vi.restoreAllMocks()
    if (originalAudioContext) {
      (globalThis as unknown as { AudioContext?: unknown }).AudioContext = originalAudioContext
    } else {
      delete (globalThis as unknown as { AudioContext?: unknown }).AudioContext
    }
    if (originalWebkitAudioContext) {
      (globalThis as unknown as { webkitAudioContext?: unknown }).webkitAudioContext = originalWebkitAudioContext
    } else {
      delete (globalThis as unknown as { webkitAudioContext?: unknown }).webkitAudioContext
    }
  })

  it('no-ops safely when AudioContext is unavailable', () => {
    const controller = new SlotAudioController()
    expect(() => controller.unlock()).not.toThrow()
    expect(() => controller.playSpinStart()).not.toThrow()
    expect(() => controller.playTick(1.1)).not.toThrow()
    expect(() => controller.playReelStop(0, { matching: true })).not.toThrow()
    expect(() => controller.playReelStop(1, { danger: true })).not.toThrow()
    expect(() => controller.playTensionPulse(false)).not.toThrow()
    expect(() => controller.playTensionPulse(true)).not.toThrow()
    expect(() => controller.playWin('small')).not.toThrow()
    expect(() => controller.playWin('medium')).not.toThrow()
    expect(() => controller.playWin('large')).not.toThrow()
    expect(() => controller.playWin('jackpot')).not.toThrow()
    expect(() => controller.playRefund()).not.toThrow()
    expect(() => controller.playBomb()).not.toThrow()
    expect(() => controller.playNearMiss()).not.toThrow()
  })

  it('persists sound mute state in localStorage and defaults to true', () => {
    const fresh = new SlotAudioController()
    expect(fresh.isEnabled()).toBe(true)

    fresh.setEnabled(false)
    expect(fresh.isEnabled()).toBe(false)
    expect(localStorage.getItem('slots-sound-enabled')).toBe('false')

    const reloaded = new SlotAudioController()
    expect(reloaded.isEnabled()).toBe(false)

    reloaded.setEnabled(true)
    expect(reloaded.isEnabled()).toBe(true)
    expect(localStorage.getItem('slots-sound-enabled')).toBe('true')
  })

  it('synthesizes audio nodes via AudioContext when enabled and skips when muted', () => {
    const mock = createMockAudioContext()
    ;(globalThis as unknown as { AudioContext: unknown }).AudioContext = vi.fn(() => mock.ctx)

    const controller = new SlotAudioController()
    controller.unlock()
    expect(mock.resume).toHaveBeenCalledTimes(1)

    controller.playSpinStart()
    controller.playTick()
    controller.playReelStop(1, { matching: true })
    controller.playReelStop(2, { danger: true })
    controller.playTensionPulse(false)
    controller.playTensionPulse(true)
    controller.playWin('jackpot')
    controller.playRefund()
    controller.playBomb()
    controller.playNearMiss()

    expect(mock.oscNodes.length).toBeGreaterThan(15)
    expect(mock.bufferSources.length).toBe(1)

    const countBeforeMute = mock.oscNodes.length
    controller.setEnabled(false)
    controller.playWin('large')
    controller.playBomb()
    expect(mock.oscNodes.length).toBe(countBeforeMute)
  })
})
