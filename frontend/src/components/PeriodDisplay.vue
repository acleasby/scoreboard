<template>
  <div class="period-display" v-if="format !== 'none'">
    <span class="period-text">{{ periodText }}</span>
    <span v-if="isFinal" class="final-badge">Final</span>
  </div>
  <div class="period-display" v-else-if="isFinal">
    <span class="final-badge">Final</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { GameFormat } from '../types/game'

const props = defineProps<{
  format: GameFormat
  currentPeriod: number
  isFinal: boolean
}>()

const periodText = computed(() => {
  const p = props.currentPeriod

  switch (props.format) {
    case 'halves':
      if (p === 1) return '1st Half'
      if (p === 2) return '2nd Half'
      return `OT ${p - 2}`

    case 'quarters':
      if (p === 1) return '1st Qtr'
      if (p === 2) return '2nd Qtr'
      if (p === 3) return '3rd Qtr'
      if (p === 4) return '4th Qtr'
      return `OT ${p - 4}`

    case 'periods':
      if (p === 1) return '1st Period'
      if (p === 2) return '2nd Period'
      if (p === 3) return '3rd Period'
      return `OT ${p - 3}`

    case 'innings': {
      const suffix = p === 1 ? 'st' : p === 2 ? 'nd' : p === 3 ? 'rd' : 'th'
      return `${p}${suffix} Inning`
    }

    case 'sets':
      return `Set ${p}`

    default:
      return ''
  }
})
</script>

<style scoped>
.period-display {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.5rem 1rem;
  background: rgba(0, 0, 0, 0.1);
  border-radius: 1rem;
}

.period-text {
  font-size: 1rem;
  font-weight: 600;
  color: #333;
}

.final-badge {
  background: #333;
  color: white;
  padding: 0.25rem 0.75rem;
  border-radius: 0.5rem;
  font-size: 0.875rem;
  font-weight: bold;
  text-transform: uppercase;
}
</style>
