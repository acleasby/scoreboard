<template>
  <div class="home">
    <h1>Scoreboard</h1>
    <p class="subtitle">Create a game and share the link with others</p>

    <div class="form" v-if="!loading">
      <div class="team-inputs">
        <div class="team-input">
          <label>Away Team</label>
          <div class="saved-teams" v-if="savedTeams.length">
            <button
              v-for="team in savedTeams"
              :key="team.name"
              class="team-chip"
              @click="awayName = team.name; awayColor = team.color"
            >
              <span class="chip-dot" :style="{ backgroundColor: team.color }" />
              {{ team.name }}
            </button>
          </div>
          <input v-model="awayName" placeholder="Team name" maxlength="30" />
          <div class="color-picker">
            <button
              v-for="color in colors"
              :key="color.value"
              class="color-btn"
              :class="{ selected: awayColor === color.value }"
              :style="{ backgroundColor: color.value }"
              @click="awayColor = color.value"
              :title="color.name"
            />
          </div>
        </div>

        <div class="team-input">
          <label>Home Team</label>
          <div class="saved-teams" v-if="savedTeams.length">
            <button
              v-for="team in savedTeams"
              :key="team.name"
              class="team-chip"
              @click="homeName = team.name; homeColor = team.color"
            >
              <span class="chip-dot" :style="{ backgroundColor: team.color }" />
              {{ team.name }}
            </button>
          </div>
          <input v-model="homeName" placeholder="Team name" maxlength="30" />
          <div class="color-picker">
            <button
              v-for="color in colors"
              :key="color.value"
              class="color-btn"
              :class="{ selected: homeColor === color.value }"
              :style="{ backgroundColor: color.value }"
              @click="homeColor = color.value"
              :title="color.name"
            />
          </div>
        </div>
      </div>

      <div class="format-select">
        <label>Game Format</label>
        <select v-model="format">
          <option value="quarters">Quarters</option>
          <option value="halves">Halves</option>
          <option value="periods">Periods (Hockey)</option>
          <option value="innings">Innings</option>
          <option value="sets">Sets</option>
          <option value="none">None</option>
        </select>
      </div>

      <button class="create-btn" @click="handleCreateGame" :disabled="!canCreate">
        Create Game
      </button>

      <p class="error" v-if="error">{{ error }}</p>
    </div>

    <p v-else class="loading">Creating game...</p>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { createGame } from '../api/client'
import { useOwnership } from '../composables/useOwnership'
import { useTeams } from '../composables/useTeams'
import type { GameFormat } from '../types/game'

const router = useRouter()
const { addOwnedGame } = useOwnership()
const { getSavedTeams, saveTeam } = useTeams()

const savedTeams = ref(getSavedTeams())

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

const awayName = ref('Away')
const awayColor = ref('#1D74F5')
const homeName = ref('Home')
const homeColor = ref('#E63946')
const format = ref<GameFormat>('quarters')
const loading = ref(false)
const error = ref<string | null>(null)

const canCreate = computed(() => {
  return awayName.value.trim() && homeName.value.trim()
})

async function handleCreateGame() {
  if (!canCreate.value) return

  loading.value = true
  error.value = null

  try {
    const game = await createGame({
      homeTeam: { name: homeName.value.trim(), color: homeColor.value },
      awayTeam: { name: awayName.value.trim(), color: awayColor.value },
      format: format.value
    })

    addOwnedGame(game.id)
    saveTeam(awayName.value.trim(), awayColor.value)
    saveTeam(homeName.value.trim(), homeColor.value)
    router.push(`/game/${game.id}`)
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Failed to create game'
    loading.value = false
  }
}
</script>

<style scoped>
.home {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  padding: 2rem;
  box-sizing: border-box;
}

h1 {
  font-size: 3rem;
  margin: 0 0 0.5rem;
}

.subtitle {
  color: #666;
  margin: 0 0 2rem;
}

.form {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
  width: 100%;
  max-width: 500px;
}

.team-inputs {
  display: flex;
  gap: 1.5rem;
}

.team-input {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.team-input label {
  font-weight: 600;
  font-size: 0.875rem;
}

.team-input input {
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 0.5rem;
  font-size: 1rem;
}

.saved-teams {
  display: flex;
  gap: 0.375rem;
  flex-wrap: wrap;
}

.team-chip {
  display: flex;
  align-items: center;
  gap: 0.375rem;
  padding: 0.25rem 0.625rem;
  border: 1px solid #ddd;
  border-radius: 1rem;
  background: #f8f8f8;
  font-size: 0.8rem;
  cursor: pointer;
}

.team-chip:hover {
  background: #eee;
  border-color: #bbb;
}

.chip-dot {
  width: 0.625rem;
  height: 0.625rem;
  border-radius: 50%;
  flex-shrink: 0;
}

.color-picker {
  display: flex;
  gap: 0.25rem;
  flex-wrap: wrap;
}

.color-btn {
  width: 1.75rem;
  height: 1.75rem;
  border: 2px solid transparent;
  border-radius: 50%;
  cursor: pointer;
}

.color-btn.selected {
  border-color: #333;
}

.format-select {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.format-select label {
  font-weight: 600;
  font-size: 0.875rem;
}

.format-select select {
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 0.5rem;
  font-size: 1rem;
}

.create-btn {
  padding: 1rem 2rem;
  background: #333;
  color: white;
  border: none;
  border-radius: 0.5rem;
  font-size: 1.25rem;
  font-weight: 600;
  cursor: pointer;
}

.create-btn:hover:not(:disabled) {
  background: #444;
}

.create-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.loading {
  color: #666;
}

.error {
  color: #E63946;
  margin: 0;
}

@media (max-width: 600px) {
  .team-inputs {
    flex-direction: column;
  }
}
</style>
