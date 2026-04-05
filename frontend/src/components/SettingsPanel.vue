<template>
  <div class="settings-overlay" @click.self="$emit('close')">
    <div class="settings-panel">
      <div class="settings-header">
        <h2>Game Settings</h2>
        <button class="close-btn" @click="$emit('close')">X</button>
      </div>

      <div class="settings-section">
        <h3>Away Team</h3>
        <input
          v-model="awayName"
          type="text"
          placeholder="Team name"
          maxlength="30"
          :disabled="props.disabled"
          @change="updateAwayTeam"
        />
        <div class="color-picker">
          <span>Color:</span>
          <div class="color-options">
            <button
              v-for="color in colors"
              :key="color.value"
              class="color-btn"
              :class="{ selected: awayColor === color.value }"
              :style="{ backgroundColor: color.value }"
              :disabled="props.disabled"
              @click="!props.disabled && (awayColor = color.value, updateAwayTeam())"
              :title="color.name"
            />
          </div>
        </div>
      </div>

      <div class="settings-section">
        <h3>Home Team</h3>
        <input
          v-model="homeName"
          type="text"
          placeholder="Team name"
          maxlength="30"
          :disabled="props.disabled"
          @change="updateHomeTeam"
        />
        <div class="color-picker">
          <span>Color:</span>
          <div class="color-options">
            <button
              v-for="color in colors"
              :key="color.value"
              class="color-btn"
              :class="{ selected: homeColor === color.value }"
              :style="{ backgroundColor: color.value }"
              :disabled="props.disabled"
              @click="!props.disabled && (homeColor = color.value, updateHomeTeam())"
              :title="color.name"
            />
          </div>
        </div>
      </div>

      <div class="settings-section" v-if="game.format !== 'none'">
        <h3>Period</h3>
        <div class="period-controls">
          <select v-model.number="currentPeriod" :disabled="props.disabled" @change="updatePeriod">
            <option v-for="n in 10" :key="n" :value="n">
              {{ getPeriodLabel(n) }}
            </option>
          </select>
          <button class="btn secondary" :disabled="props.disabled" @click="$emit('advancePeriod')">
            Next Period
          </button>
        </div>
      </div>

      <div class="settings-section">
        <h3>Game Status</h3>
        <button
          v-if="game.status === 'active'"
          class="btn danger"
          :disabled="props.disabled"
          @click="$emit('finalize')"
        >
          Finalize Game
        </button>
        <button
          v-else
          class="btn secondary"
          :disabled="props.disabled"
          @click="$emit('reopen')"
        >
          Reopen Game
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import type { Game, GameFormat } from '../types/game'

const props = defineProps<{
  game: Game
  disabled?: boolean
}>()

const emit = defineEmits<{
  close: []
  updateTeam: [team: 'home' | 'away', name: string, color: string]
  setPeriod: [period: number]
  advancePeriod: []
  finalize: []
  reopen: []
}>()

const colors = [
  { name: 'Red', value: '#E63946' },
  { name: 'Blue', value: '#1D74F5' },
  { name: 'Green', value: '#2A9D8F' },
  { name: 'Gold', value: '#E9C46A' },
  { name: 'Purple', value: '#7B2CBF' },
  { name: 'Orange', value: '#F4A261' },
  { name: 'Black', value: '#264653' },
  { name: 'White', value: '#F1FAEE' }
]

const homeName = ref(props.game.homeTeam.name)
const homeColor = ref(props.game.homeTeam.color)
const awayName = ref(props.game.awayTeam.name)
const awayColor = ref(props.game.awayTeam.color)
const currentPeriod = ref(props.game.currentPeriod)

watch(() => props.game, (newGame) => {
  homeName.value = newGame.homeTeam.name
  homeColor.value = newGame.homeTeam.color
  awayName.value = newGame.awayTeam.name
  awayColor.value = newGame.awayTeam.color
  currentPeriod.value = newGame.currentPeriod
}, { deep: true })

function updateHomeTeam() {
  emit('updateTeam', 'home', homeName.value, homeColor.value)
}

function updateAwayTeam() {
  emit('updateTeam', 'away', awayName.value, awayColor.value)
}

function updatePeriod() {
  emit('setPeriod', currentPeriod.value)
}

function getPeriodLabel(n: number): string {
  const format = props.game.format as GameFormat
  switch (format) {
    case 'halves':
      if (n === 1) return '1st Half'
      if (n === 2) return '2nd Half'
      return `OT ${n - 2}`
    case 'quarters':
      if (n === 1) return '1st Qtr'
      if (n === 2) return '2nd Qtr'
      if (n === 3) return '3rd Qtr'
      if (n === 4) return '4th Qtr'
      return `OT ${n - 4}`
    case 'periods':
      if (n === 1) return '1st Period'
      if (n === 2) return '2nd Period'
      if (n === 3) return '3rd Period'
      return `OT ${n - 3}`
    case 'innings':
      const suffix = n === 1 ? 'st' : n === 2 ? 'nd' : n === 3 ? 'rd' : 'th'
      return `${n}${suffix}`
    case 'sets':
      return `Set ${n}`
    default:
      return String(n)
  }
}
</script>

<style scoped>
.settings-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.settings-panel {
  background: white;
  border-radius: 1rem;
  padding: 1.5rem;
  width: 90%;
  max-width: 400px;
  max-height: 90vh;
  overflow-y: auto;
}

.settings-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.5rem;
}

.settings-header h2 {
  margin: 0;
  font-size: 1.5rem;
}

.close-btn {
  background: none;
  border: none;
  font-size: 1.5rem;
  cursor: pointer;
  padding: 0.25rem 0.5rem;
}

.settings-section {
  margin-bottom: 1.5rem;
}

.settings-section h3 {
  margin: 0 0 0.75rem;
  font-size: 1rem;
  color: #666;
}

.settings-section input {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 0.5rem;
  font-size: 1rem;
  box-sizing: border-box;
  margin-bottom: 0.75rem;
}

.color-picker {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.color-options {
  display: flex;
  gap: 0.25rem;
  flex-wrap: wrap;
}

.color-btn {
  width: 2rem;
  height: 2rem;
  border: 2px solid transparent;
  border-radius: 50%;
  cursor: pointer;
}

.color-btn.selected {
  border-color: #333;
}

.period-controls {
  display: flex;
  gap: 0.5rem;
}

.period-controls select {
  flex: 1;
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 0.5rem;
  font-size: 1rem;
}

.btn {
  padding: 0.75rem 1.5rem;
  border: none;
  border-radius: 0.5rem;
  font-size: 1rem;
  cursor: pointer;
  font-weight: 600;
}

.btn.secondary {
  background: #e0e0e0;
  color: #333;
}

.btn.danger {
  background: #E63946;
  color: white;
}

.btn:hover {
  opacity: 0.9;
}

.btn:disabled,
.color-btn:disabled,
input:disabled,
select:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
