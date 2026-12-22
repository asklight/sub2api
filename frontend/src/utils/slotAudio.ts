const SOUND_STORAGE_KEY = 'slots-sound-enabled'

export type WinTier = 'small' | 'medium' | 'large' | 'jackpot'

export interface ReelStopAudioOptions {
  matching?: boolean
  danger?: boolean
}

type AudioContextCtor = new () => AudioContext

function resolveAudioContextCtor(): AudioContextCtor | null {
  const win = globalThis as unknown as {
    AudioContext?: AudioContextCtor
    webkitAudioContext?: AudioContextCtor
  }
  return win.AudioContext ?? win.webkitAudioContext ?? null
}

export class SlotAudioController {
  private ctx: AudioContext | null = null
  private enabled = true

  constructor() {
    this.enabled = this.readStoredPreference()
  }

  private readStoredPreference(): boolean {
    try {
      const saved = globalThis.localStorage?.getItem(SOUND_STORAGE_KEY)
      if (saved === 'false') return false
      if (saved === 'true') return true
    } catch {
      // Ignore storage access failures in restricted environments.
    }
    return true
  }

  isEnabled(): boolean {
    try {
      const saved = globalThis.localStorage?.getItem(SOUND_STORAGE_KEY)
      if (saved === 'false') {
        this.enabled = false
        return false
      }
      if (saved === 'true') {
        this.enabled = true
        return true
      }
    } catch {
      // Fall back to in-memory preference.
    }
    return this.enabled
  }

  setEnabled(enabled: boolean): void {
    this.enabled = enabled
    try {
      globalThis.localStorage?.setItem(SOUND_STORAGE_KEY, String(enabled))
    } catch {
      // Ignore storage errors.
    }
  }

  unlock(): void {
    try {
      const ctx = this.ensureContext()
      if (!ctx) return
      if (ctx.state === 'suspended' && typeof ctx.resume === 'function') {
        void ctx.resume().catch(() => undefined)
      }
    } catch {
      // Never throw when Web Audio is unavailable or blocked.
    }
  }

  private ensureContext(): AudioContext | null {
    if (this.ctx) return this.ctx
    const Ctor = resolveAudioContextCtor()
    if (!Ctor) return null
    try {
      this.ctx = new Ctor()
      return this.ctx
    } catch {
      return null
    }
  }

  private activeContext(): AudioContext | null {
    if (!this.isEnabled()) return null
    const ctx = this.ensureContext()
    if (!ctx) return null
    if (ctx.state === 'suspended' && typeof ctx.resume === 'function') {
      try {
        void ctx.resume().catch(() => undefined)
      } catch {
        // Ignore resume failure.
      }
    }
    return ctx
  }

  private tone(
    ctx: AudioContext,
    opts: {
      type: OscillatorType
      startFreq: number
      endFreq?: number
      startTime: number
      duration: number
      peakGain: number
      filterFreq?: number
      filterType?: BiquadFilterType
    }
  ): void {
    try {
      const osc = ctx.createOscillator()
      const gain = ctx.createGain()
      osc.type = opts.type
      osc.frequency.setValueAtTime(opts.startFreq, opts.startTime)
      if (opts.endFreq && opts.endFreq !== opts.startFreq) {
        osc.frequency.exponentialRampToValueAtTime(
          Math.max(20, opts.endFreq),
          opts.startTime + opts.duration
        )
      }

      gain.gain.setValueAtTime(0.0001, opts.startTime)
      gain.gain.linearRampToValueAtTime(opts.peakGain, opts.startTime + Math.min(0.012, opts.duration * 0.25))
      gain.gain.exponentialRampToValueAtTime(0.0001, opts.startTime + opts.duration)

      if (opts.filterFreq && typeof ctx.createBiquadFilter === 'function') {
        const filter = ctx.createBiquadFilter()
        filter.type = opts.filterType ?? 'lowpass'
        filter.frequency.setValueAtTime(opts.filterFreq, opts.startTime)
        osc.connect(filter)
        filter.connect(gain)
      } else {
        osc.connect(gain)
      }

      gain.connect(ctx.destination)
      osc.start(opts.startTime)
      osc.stop(opts.startTime + opts.duration + 0.01)
    } catch {
      // Ignore partial Web Audio mock errors.
    }
  }

  private noiseBurst(
    ctx: AudioContext,
    startTime: number,
    duration: number,
    peakGain: number,
    filterType: BiquadFilterType,
    startFreq: number,
    endFreq: number
  ): void {
    try {
      if (typeof ctx.createBuffer !== 'function' || typeof ctx.createBufferSource !== 'function') {
        return
      }
      const sampleRate = ctx.sampleRate || 44100
      const length = Math.max(1, Math.floor(sampleRate * duration))
      const buffer = ctx.createBuffer(1, length, sampleRate)
      const data = buffer.getChannelData(0)
      for (let i = 0; i < length; i++) {
        data[i] = Math.random() * 2 - 1
      }

      const source = ctx.createBufferSource()
      source.buffer = buffer

      const gain = ctx.createGain()
      gain.gain.setValueAtTime(peakGain, startTime)
      gain.gain.exponentialRampToValueAtTime(0.0001, startTime + duration)

      if (typeof ctx.createBiquadFilter === 'function') {
        const filter = ctx.createBiquadFilter()
        filter.type = filterType
        filter.frequency.setValueAtTime(startFreq, startTime)
        if (endFreq !== startFreq) {
          filter.frequency.exponentialRampToValueAtTime(Math.max(40, endFreq), startTime + duration)
        }
        source.connect(filter)
        filter.connect(gain)
      } else {
        source.connect(gain)
      }

      gain.connect(ctx.destination)
      source.start(startTime)
      source.stop(startTime + duration + 0.01)
    } catch {
      // Ignore missing buffer/filter methods in constrained environments.
    }
  }

  playSpinStart(): void {
    const ctx = this.activeContext()
    if (!ctx) return
    const now = ctx.currentTime
    // Mechanical lever click + rising drive hum.
    this.tone(ctx, {
      type: 'triangle',
      startFreq: 240,
      endFreq: 95,
      startTime: now,
      duration: 0.065,
      peakGain: 0.14
    })
    this.tone(ctx, {
      type: 'sine',
      startFreq: 145,
      endFreq: 330,
      startTime: now + 0.03,
      duration: 0.18,
      peakGain: 0.08
    })
  }

  playTick(pitchFactor = 1): void {
    const ctx = this.activeContext()
    if (!ctx) return
    const now = ctx.currentTime
    const clampedPitch = Math.max(0.5, Math.min(2, pitchFactor))
    this.tone(ctx, {
      type: 'triangle',
      startFreq: 920 * clampedPitch,
      endFreq: 420 * clampedPitch,
      startTime: now,
      duration: 0.024,
      peakGain: 0.045,
      filterFreq: 1600 * clampedPitch,
      filterType: 'bandpass'
    })
  }

  playReelStop(reelIndex: number, opts?: ReelStopAudioOptions): void {
    const ctx = this.activeContext()
    if (!ctx) return
    const now = ctx.currentTime
    const pitchBoost = 1 + Math.max(0, reelIndex) * 0.07

    // Weighty mechanical thud + crisp lock clack.
    this.tone(ctx, {
      type: 'sine',
      startFreq: 148 * pitchBoost,
      endFreq: 54,
      startTime: now,
      duration: 0.095,
      peakGain: 0.18
    })
    this.tone(ctx, {
      type: 'triangle',
      startFreq: 680 * pitchBoost,
      endFreq: 260,
      startTime: now,
      duration: 0.038,
      peakGain: 0.09
    })

    if (opts?.matching) {
      const chimeFreq = reelIndex >= 2 ? 880 : reelIndex === 1 ? 739.99 : 587.33
      this.tone(ctx, {
        type: 'sine',
        startFreq: chimeFreq,
        endFreq: chimeFreq * 1.01,
        startTime: now + 0.015,
        duration: 0.22,
        peakGain: 0.11
      })
    }

    if (opts?.danger) {
      this.tone(ctx, {
        type: 'sawtooth',
        startFreq: 196,
        endFreq: 146.83,
        startTime: now + 0.02,
        duration: 0.22,
        peakGain: 0.075,
        filterFreq: 540,
        filterType: 'lowpass'
      })
    }
  }

  playTensionPulse(danger = false): void {
    const ctx = this.activeContext()
    if (!ctx) return
    const now = ctx.currentTime
    if (danger) {
      this.tone(ctx, {
        type: 'triangle',
        startFreq: 118,
        endFreq: 74,
        startTime: now,
        duration: 0.11,
        peakGain: 0.11,
        filterFreq: 420
      })
      this.tone(ctx, {
        type: 'sine',
        startFreq: 165,
        endFreq: 132,
        startTime: now + 0.06,
        duration: 0.09,
        peakGain: 0.06
      })
      return
    }

    this.tone(ctx, {
      type: 'sine',
      startFreq: 280,
      endFreq: 350,
      startTime: now,
      duration: 0.11,
      peakGain: 0.085
    })
  }

  playWin(tier: WinTier): void {
    const ctx = this.activeContext()
    if (!ctx) return
    const now = ctx.currentTime

    const notesByTier: Record<WinTier, number[]> = {
      small: [523.25, 659.25, 783.99],
      medium: [523.25, 659.25, 783.99, 1046.5],
      large: [523.25, 659.25, 783.99, 987.77, 1046.5, 1318.51],
      jackpot: [523.25, 659.25, 783.99, 1046.5, 1318.51, 1567.98, 2093.0]
    }
    const notes = notesByTier[tier]
    const step = tier === 'jackpot' ? 0.075 : tier === 'large' ? 0.08 : 0.09
    const duration = tier === 'jackpot' ? 0.36 : tier === 'large' ? 0.28 : 0.2

    notes.forEach((freq, idx) => {
      this.tone(ctx, {
        type: idx === notes.length - 1 ? 'triangle' : 'sine',
        startFreq: freq,
        startTime: now + idx * step,
        duration,
        peakGain: tier === 'jackpot' ? 0.11 : 0.095
      })
    })

    if (tier === 'large' || tier === 'jackpot') {
      const chordStart = now + notes.length * step * 0.65
      for (const freq of [523.25, 659.25, 783.99]) {
        this.tone(ctx, {
          type: 'sine',
          startFreq: freq,
          startTime: chordStart,
          duration: tier === 'jackpot' ? 0.55 : 0.38,
          peakGain: 0.06
        })
      }
    }
  }

  playRefund(): void {
    const ctx = this.activeContext()
    if (!ctx) return
    const now = ctx.currentTime
    this.tone(ctx, {
      type: 'sine',
      startFreq: 440,
      startTime: now,
      duration: 0.16,
      peakGain: 0.085
    })
    this.tone(ctx, {
      type: 'sine',
      startFreq: 554.37,
      startTime: now + 0.1,
      duration: 0.22,
      peakGain: 0.09
    })
  }

  playBomb(): void {
    const ctx = this.activeContext()
    if (!ctx) return
    const now = ctx.currentTime
    this.tone(ctx, {
      type: 'sine',
      startFreq: 145,
      endFreq: 32,
      startTime: now,
      duration: 0.42,
      peakGain: 0.24
    })
    this.tone(ctx, {
      type: 'sawtooth',
      startFreq: 98,
      endFreq: 40,
      startTime: now,
      duration: 0.32,
      peakGain: 0.11,
      filterFreq: 320,
      filterType: 'lowpass'
    })
    this.noiseBurst(ctx, now, 0.28, 0.14, 'lowpass', 950, 140)
  }

  playNearMiss(): void {
    const ctx = this.activeContext()
    if (!ctx) return
    const now = ctx.currentTime
    this.tone(ctx, {
      type: 'triangle',
      startFreq: 480,
      endFreq: 245,
      startTime: now,
      duration: 0.26,
      peakGain: 0.085
    })
  }
}

export const slotAudio = new SlotAudioController()
