<template>
  <div class="relative flex h-full w-full items-center justify-center select-none" :data-symbol="symbol">
    <!-- Jackpot: Golden Crown & 777 Emblem -->
    <svg v-if="symbol === 'jackpot'" viewBox="0 0 64 64" class="h-11 w-11 sm:h-14 sm:w-14 drop-shadow-[0_0_10px_rgba(251,191,36,0.55)]" aria-hidden="true">
      <defs>
        <linearGradient :id="`slot-gold-grad-${uid}`" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stop-color="#fef08a" />
          <stop offset="48%" stop-color="#f59e0b" />
          <stop offset="100%" stop-color="#d97706" />
        </linearGradient>
      </defs>
      <circle cx="32" cy="34" r="24" fill="rgba(245,158,11,0.16)" :stroke="`url(#slot-gold-grad-${uid})`" stroke-width="2" />
      <path d="M18 22l6 6 8-10 8 10 6-6-3 12H21l-3-12z" :fill="`url(#slot-gold-grad-${uid})`" />
      <path d="M17 39h10l-5 13h-4.5l4.6-10H17v-3zm11 0h10l-5 13h-4.5l4.6-10H28v-3zm11 0h10l-5 13h-4.5l4.6-10H39v-3z" fill="#fef9c3" />
    </svg>

    <!-- Large: Faceted Diamond Emblem -->
    <svg v-else-if="symbol === 'large'" viewBox="0 0 64 64" class="h-11 w-11 sm:h-14 sm:w-14 drop-shadow-[0_0_10px_rgba(217,70,239,0.5)]" aria-hidden="true">
      <defs>
        <linearGradient :id="`slot-diamond-grad-${uid}`" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stop-color="#f5d0fe" />
          <stop offset="50%" stop-color="#d946ef" />
          <stop offset="100%" stop-color="#7e22ce" />
        </linearGradient>
      </defs>
      <polygon points="20,14 44,14 54,27 32,52 10,27" :fill="`url(#slot-diamond-grad-${uid})`" stroke="#fae8ff" stroke-width="1.8" stroke-linejoin="round" />
      <polyline points="10,27 54,27" fill="none" stroke="#fae8ff" stroke-width="1.4" opacity="0.8" />
      <polyline points="20,14 25,27 32,52 39,27 44,14" fill="none" stroke="#fae8ff" stroke-width="1.3" opacity="0.75" />
    </svg>

    <!-- Medium: Emerald Star Emblem -->
    <svg v-else-if="symbol === 'medium'" viewBox="0 0 64 64" class="h-11 w-11 sm:h-14 sm:w-14 drop-shadow-[0_0_9px_rgba(52,211,153,0.45)]" aria-hidden="true">
      <defs>
        <linearGradient :id="`slot-emerald-grad-${uid}`" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stop-color="#a7f3d0" />
          <stop offset="55%" stop-color="#10b981" />
          <stop offset="100%" stop-color="#047857" />
        </linearGradient>
      </defs>
      <circle cx="32" cy="32" r="22" fill="rgba(16,185,129,0.14)" stroke="#34d399" stroke-width="1.6" />
      <polygon points="32,12 37.8,24 51,25.8 41.4,35.1 43.7,48.2 32,42 20.3,48.2 22.6,35.1 13,25.8 26.2,24" :fill="`url(#slot-emerald-grad-${uid})`" stroke="#d1fae5" stroke-width="1.4" stroke-linejoin="round" />
    </svg>

    <!-- Small: Sky Clover / Coin Emblem -->
    <svg v-else-if="symbol === 'small'" viewBox="0 0 64 64" class="h-10 w-10 sm:h-12 sm:w-12 drop-shadow-[0_0_8px_rgba(56,189,248,0.4)]" aria-hidden="true">
      <defs>
        <linearGradient :id="`slot-sky-grad-${uid}`" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stop-color="#bae6fd" />
          <stop offset="55%" stop-color="#38bdf8" />
          <stop offset="100%" stop-color="#0284c7" />
        </linearGradient>
      </defs>
      <circle cx="32" cy="32" r="21" :fill="`url(#slot-sky-grad-${uid})`" stroke="#e0f2fe" stroke-width="2" />
      <circle cx="32" cy="32" r="15" fill="none" stroke="#0c4a6e" stroke-width="1.6" opacity="0.45" />
      <path d="M32 21c2.5 0 4.5 2 4.5 4.4 0 1.4-.6 2.6-1.6 3.4 1.3-.3 2.7-.2 3.9.4 2.1 1.1 2.9 3.8 1.8 5.9-1.1 2.1-3.7 2.9-5.8 1.8-.8-.4-1.5-1-2-1.8v6.4h-1.6v-6.4c-.5.8-1.2 1.4-2 1.8-2.1 1.1-4.7.3-5.8-1.8-1.1-2.1-.3-4.8 1.8-5.9 1.2-.6 2.6-.7 3.9-.4-1-.8-1.6-2-1.6-3.4 0-2.4 2-4.4 4.5-4.4z" fill="#f0f9ff" />
    </svg>

    <!-- Refund: Indigo Return Shield Emblem -->
    <svg v-else-if="symbol === 'refund'" viewBox="0 0 64 64" class="h-10 w-10 sm:h-12 sm:w-12 drop-shadow-[0_0_8px_rgba(129,140,248,0.4)]" aria-hidden="true">
      <defs>
        <linearGradient :id="`slot-indigo-grad-${uid}`" x1="0%" y1="0%" x2="100%" y2="100%">
          <stop offset="0%" stop-color="#c7d2fe" />
          <stop offset="55%" stop-color="#6366f1" />
          <stop offset="100%" stop-color="#3730a3" />
        </linearGradient>
      </defs>
      <path d="M32 10l18 7v14c0 11.4-7.6 20.6-18 24-10.4-3.4-18-12.6-18-24V17l18-7z" :fill="`url(#slot-indigo-grad-${uid})`" stroke="#e0e7ff" stroke-width="1.8" stroke-linejoin="round" />
      <path d="M26 28l-6 5 6 5v-3.5h8.5a5.5 5.5 0 0 1 0 11H30v3.5h4.5a9 9 0 0 0 0-18H26V28z" fill="#eef2ff" />
    </svg>

    <!-- Bomb: Crimson Hazard Bomb Emblem -->
    <svg v-else-if="symbol === 'bomb'" viewBox="0 0 64 64" class="h-11 w-11 sm:h-14 sm:w-14 drop-shadow-[0_0_10px_rgba(244,63,94,0.5)]" aria-hidden="true">
      <defs>
        <radialGradient :id="`slot-bomb-grad-${uid}`" cx="38%" cy="35%" r="65%">
          <stop offset="0%" stop-color="#fda4af" />
          <stop offset="45%" stop-color="#e11d48" />
          <stop offset="100%" stop-color="#881337" />
        </radialGradient>
      </defs>
      <circle cx="30" cy="36" r="17" :fill="`url(#slot-bomb-grad-${uid})`" stroke="#ffe4e6" stroke-width="1.6" />
      <rect x="26" y="15" width="8" height="5" rx="1.5" fill="#9f1239" stroke="#fecdd3" stroke-width="1.2" />
      <path d="M33 15c2-4 6-6 10-5" fill="none" stroke="#fed7aa" stroke-width="2.2" stroke-linecap="round" />
      <polygon points="46,7 48,11 52,11 49,14 50,18 46,15.5 42,18 43,14 40,11 44,11" fill="#fbbf24" />
      <path d="M24 30l12 12M36 30L24 42" stroke="#fff1f2" stroke-width="2.8" stroke-linecap="round" />
    </svg>

    <!-- Miss: Neutral Slate Spade / Blank Chip Emblem -->
    <svg v-else viewBox="0 0 64 64" class="h-10 w-10 sm:h-12 sm:w-12 opacity-85" aria-hidden="true">
      <circle cx="32" cy="32" r="20" fill="rgba(51,65,85,0.55)" stroke="#64748b" stroke-width="1.8" stroke-dasharray="5 3" />
      <path d="M32 19c-4.5 5-10 9.4-10 14.3 0 3.4 2.7 6 6.1 6 1.6 0 3-.6 3.9-1.6-.2 2.4-1.2 4.6-3.1 6.3h6.2c-1.9-1.7-2.9-3.9-3.1-6.3.9 1 2.3 1.6 3.9 1.6 3.4 0 6.1-2.6 6.1-6C42 28.4 36.5 24 32 19z" fill="#94a3b8" />
    </svg>
  </div>
</template>

<script setup lang="ts">
import type { SlotSymbolId } from './slotReels'

defineProps<{
  symbol: SlotSymbolId
}>()

const uid = ++nextIconUid
</script>

<script lang="ts">
let nextIconUid = 0
</script>
