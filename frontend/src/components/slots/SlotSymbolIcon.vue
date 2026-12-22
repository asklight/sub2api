<template>
  <div :class="rootClass" :data-symbol="symbol">
    <!--
      Duotone emblem set: every symbol sits on a softly tinted squircle tile
      (translucent fill + hairline stroke) so it reads on both white and dark
      surfaces, with a rich jewel-tone gradient glyph and a deep outline for
      crisp edges in light mode.
    -->

    <!-- Jackpot: gold crown over 777 -->
    <svg v-if="symbol === 'jackpot'" viewBox="0 0 64 64" :class="svgClass" aria-hidden="true">
      <defs>
        <linearGradient :id="gid('gold')" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="#fcd34d" />
          <stop offset="55%" stop-color="#f59e0b" />
          <stop offset="100%" stop-color="#d97706" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="16" fill="#f59e0b" fill-opacity="0.12" stroke="#f59e0b" stroke-opacity="0.3" stroke-width="1.5" />
      <path d="M15 31L19.5 17l7 7.5L32 13l5.5 11.5 7-7.5L49 31z" :fill="gref('gold')" stroke="#92400e" stroke-width="1.6" stroke-linejoin="round" />
      <rect x="15" y="31" width="34" height="3.5" rx="1.2" fill="#b45309" />
      <circle cx="19.5" cy="17" r="2.2" fill="#fef3c7" stroke="#92400e" stroke-width="1.2" />
      <circle cx="32" cy="13" r="2.4" fill="#fef3c7" stroke="#92400e" stroke-width="1.2" />
      <circle cx="44.5" cy="17" r="2.2" fill="#fef3c7" stroke="#92400e" stroke-width="1.2" />
      <path
        d="M16 38.5h10l-5 13h-4.5l4.6-10H16v-3zm11 0h10l-5 13h-4.5l4.6-10H27v-3zm11 0h10l-5 13h-4.5l4.6-10H38v-3z"
        :fill="gref('gold')"
        stroke="#92400e"
        stroke-width="1.1"
        stroke-linejoin="round"
      />
    </svg>

    <!-- Large: faceted amethyst diamond -->
    <svg v-else-if="symbol === 'large'" viewBox="0 0 64 64" :class="svgClass" aria-hidden="true">
      <defs>
        <linearGradient :id="gid('violet')" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0%" stop-color="#c4b5fd" />
          <stop offset="50%" stop-color="#8b5cf6" />
          <stop offset="100%" stop-color="#6d28d9" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="16" fill="#8b5cf6" fill-opacity="0.12" stroke="#8b5cf6" stroke-opacity="0.3" stroke-width="1.5" />
      <polygon points="20,15 44,15 54,27 32,52 10,27" :fill="gref('violet')" />
      <polygon points="20,15 44,15 54,27 10,27" fill="#ffffff" fill-opacity="0.22" />
      <path
        d="M10 27h44M20 15l5.5 12L32 52l6.5-25L44 15M25.5 27L32 15l6.5 12"
        fill="none"
        stroke="#ffffff"
        stroke-opacity="0.6"
        stroke-width="1.2"
        stroke-linejoin="round"
      />
      <polygon points="20,15 44,15 54,27 32,52 10,27" fill="none" stroke="#5b21b6" stroke-width="1.6" stroke-linejoin="round" />
      <path d="M50 7.5l1.1 2.6 2.6 1.1-2.6 1.1-1.1 2.6-1.1-2.6-2.6-1.1 2.6-1.1z" fill="#8b5cf6" />
    </svg>

    <!-- Medium: faceted emerald star -->
    <svg v-else-if="symbol === 'medium'" viewBox="0 0 64 64" :class="svgClass" aria-hidden="true">
      <defs>
        <linearGradient :id="gid('emerald')" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0%" stop-color="#6ee7b7" />
          <stop offset="55%" stop-color="#10b981" />
          <stop offset="100%" stop-color="#047857" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="16" fill="#10b981" fill-opacity="0.12" stroke="#10b981" stroke-opacity="0.3" stroke-width="1.5" />
      <polygon
        points="32,13 37.8,25 51,26.8 41.4,36.1 43.7,49.2 32,43 20.3,49.2 22.6,36.1 13,26.8 26.2,25"
        :fill="gref('emerald')"
      />
      <path
        d="M32 33.5V13M32 33.5L51 26.8M32 33.5l11.7 15.7M32 33.5L20.3 49.2M32 33.5L13 26.8"
        fill="none"
        stroke="#ffffff"
        stroke-opacity="0.45"
        stroke-width="1.1"
        stroke-linecap="round"
      />
      <polygon
        points="32,13 37.8,25 51,26.8 41.4,36.1 43.7,49.2 32,43 20.3,49.2 22.6,36.1 13,26.8 26.2,25"
        fill="none"
        stroke="#065f46"
        stroke-width="1.6"
        stroke-linejoin="round"
      />
    </svg>

    <!-- Small: teal clover coin (Sub2API primary) -->
    <svg v-else-if="symbol === 'small'" viewBox="0 0 64 64" :class="svgClass" aria-hidden="true">
      <defs>
        <linearGradient :id="gid('teal')" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0%" stop-color="#5eead4" />
          <stop offset="55%" stop-color="#14b8a6" />
          <stop offset="100%" stop-color="#0f766e" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="16" fill="#14b8a6" fill-opacity="0.12" stroke="#14b8a6" stroke-opacity="0.3" stroke-width="1.5" />
      <circle cx="32" cy="32" r="20" :fill="gref('teal')" stroke="#115e59" stroke-width="1.6" />
      <circle cx="32" cy="32" r="15.5" fill="none" stroke="#ffffff" stroke-opacity="0.5" stroke-width="1.2" />
      <path d="M33 33.5c1.4 3.8 3.4 6.6 6.6 8.6" fill="none" stroke="#ffffff" stroke-width="2" stroke-linecap="round" />
      <circle cx="32" cy="26.4" r="4.4" fill="#ffffff" />
      <circle cx="37.6" cy="32" r="4.4" fill="#ffffff" />
      <circle cx="32" cy="37.6" r="4.4" fill="#ffffff" />
      <circle cx="26.4" cy="32" r="4.4" fill="#ffffff" />
      <circle cx="32" cy="32" r="2.2" fill="#99f6e4" />
    </svg>

    <!-- Refund: indigo return shield -->
    <svg v-else-if="symbol === 'refund'" viewBox="0 0 64 64" :class="svgClass" aria-hidden="true">
      <defs>
        <linearGradient :id="gid('indigo')" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0%" stop-color="#a5b4fc" />
          <stop offset="55%" stop-color="#6366f1" />
          <stop offset="100%" stop-color="#4338ca" />
        </linearGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="16" fill="#6366f1" fill-opacity="0.12" stroke="#6366f1" stroke-opacity="0.3" stroke-width="1.5" />
      <path d="M32 9l19 7.2v14.3c0 11.6-7.9 21-19 24.5-11.1-3.5-19-12.9-19-24.5V16.2L32 9z" :fill="gref('indigo')" />
      <path d="M32 9v46c-11.1-3.5-19-12.9-19-24.5V16.2z" fill="#ffffff" fill-opacity="0.14" />
      <path
        d="M32 9l19 7.2v14.3c0 11.6-7.9 21-19 24.5-11.1-3.5-19-12.9-19-24.5V16.2L32 9z"
        fill="none"
        stroke="#3730a3"
        stroke-width="1.6"
        stroke-linejoin="round"
      />
      <g transform="translate(20 19)" fill="none" stroke="#ffffff" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round">
        <path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8" />
        <path d="M3 3v5h5" />
      </g>
    </svg>

    <!-- Bomb: charcoal body, crimson rim, orange spark -->
    <svg v-else-if="symbol === 'bomb'" viewBox="0 0 64 64" :class="svgClass" aria-hidden="true">
      <defs>
        <radialGradient :id="gid('bomb')" cx="36%" cy="32%" r="70%">
          <stop offset="0%" stop-color="#64748b" />
          <stop offset="50%" stop-color="#334155" />
          <stop offset="100%" stop-color="#0f172a" />
        </radialGradient>
      </defs>
      <rect x="3" y="3" width="58" height="58" rx="16" fill="#f43f5e" fill-opacity="0.1" stroke="#f43f5e" stroke-opacity="0.3" stroke-width="1.5" />
      <path d="M33 17.5c1.5-4.2 5.2-6.6 9.6-6" fill="none" stroke="#78716c" stroke-width="2.2" stroke-linecap="round" />
      <rect x="25" y="17" width="10" height="6" rx="1.6" fill="#e11d48" stroke="#9f1239" stroke-width="1.1" />
      <circle cx="30" cy="37" r="16" :fill="gref('bomb')" stroke="#e11d48" stroke-width="2.2" />
      <ellipse cx="24.5" cy="30.5" rx="4.6" ry="2.8" fill="#ffffff" fill-opacity="0.35" transform="rotate(-35 24.5 30.5)" />
      <rect x="28.6" y="31" width="2.8" height="8" rx="1.4" fill="#fb7185" />
      <circle cx="30" cy="43" r="1.6" fill="#fb7185" />
      <polygon points="45,4.5 46.8,8.2 50.8,8.6 47.8,11.3 48.7,15.2 45,13.2 41.3,15.2 42.2,11.3 39.2,8.6 43.2,8.2" fill="#f97316" />
      <circle cx="45" cy="10.2" r="1.8" fill="#fde047" />
    </svg>

    <!-- Miss: understated slate chip with dash -->
    <svg v-else viewBox="0 0 64 64" :class="svgClass" aria-hidden="true">
      <circle cx="32" cy="32" r="17" fill="#94a3b8" fill-opacity="0.12" stroke="#94a3b8" stroke-width="1.8" stroke-dasharray="4.5 3.5" />
      <rect x="24" y="30.2" width="16" height="3.6" rx="1.8" fill="#94a3b8" />
    </svg>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { SlotSymbolId } from './slotReels'

const props = withDefaults(
  defineProps<{
    symbol: SlotSymbolId
    size?: 'sm' | 'md'
  }>(),
  {
    size: 'md'
  }
)

const uid = ++nextIconUid

const rootClass = computed(() =>
  props.size === 'sm'
    ? 'relative inline-flex shrink-0 items-center justify-center select-none'
    : 'relative flex h-full w-full items-center justify-center select-none'
)

const svgClass = computed(() => (props.size === 'sm' ? 'h-6 w-6' : 'h-10 w-10 drop-shadow-sm sm:h-12 sm:w-12'))

const gid = (name: string) => `slot-${name}-grad-${uid}`
const gref = (name: string) => `url(#${gid(name)})`
</script>

<script lang="ts">
let nextIconUid = 0
</script>
