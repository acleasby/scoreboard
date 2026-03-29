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

      <template v-if="recentGames.length">
        <div class="games-divider">
          <span class="divider-line" />
          <span class="divider-label">or join an ongoing game</span>
          <span class="divider-line" />
        </div>

        <div class="game-list">
          <button
            v-for="row in recentGameRows"
            :key="row.game.id"
            class="game-row"
            @click="router.push(`/game/${row.game.id}`)"
          >
            <span class="game-row-left">
              <span class="game-dot" :style="{ backgroundColor: row.game.awayTeam.color }" />
              <strong>{{ row.game.awayTeam.name }}</strong>
              <span class="vs">vs</span>
              <strong>{{ row.game.homeTeam.name }}</strong>
            </span>
            <span class="game-row-right">
              <span class="game-score">{{ row.game.awayTeam.score }} – {{ row.game.homeTeam.score }}</span>
              <span class="game-meta" v-if="row.meta">{{ row.meta }}</span>
              <span
                class="game-status"
                :class="row.game.status === 'active' ? 'status-live' : 'status-final'"
              >
                {{ row.game.status === 'active' ? 'Live' : 'Final' }}
              </span>
            </span>
          </button>
        </div>
      </template>
    </div>

    <p v-else class="loading">Creating game...</p>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { createGame, listGames } from '../api/client'
import { useOwnership } from '../composables/useOwnership'
import { useTeams } from '../composables/useTeams'
import type { GameFormat, Game } from '../types/game'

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
const recentGames = ref<Game[]>([])

const canCreate = computed(() => {
  return awayName.value.trim() && homeName.value.trim()
})

const recentGameRows = computed(() =>
  recentGames.value.map(g => ({ game: g, meta: gameMeta(g) }))
)

onMounted(async () => {
  try {
    recentGames.value = await listGames()
  } catch {
    // best-effort — silently ignore
  }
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

function periodLabel(game: Game): string {
  const p = game.currentPeriod
  switch (game.format) {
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
}

function gameMeta(game: Game): string {
  const period = periodLabel(game)
  const fmt = game.format !== 'none'
    ? game.format.charAt(0).toUpperCase() + game.format.slice(1)
    : ''
  if (period && fmt) return `${period} · ${fmt}`
  if (fmt) return fmt
  return ''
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

.games-divider {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.divider-line {
  flex: 1;
  height: 1px;
  background: #e5e5e5;
}

.divider-label {
  font-size: 0.75rem;
  color: #999;
  white-space: nowrap;
}

.game-list {
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
}

.game-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0.6rem 0.875rem;
  background: #f8f8f8;
  border: 1px solid #e5e5e5;
  border-radius: 0.5rem;
  cursor: pointer;
  font-size: 0.82rem;
  color: #333;
  text-align: left;
  width: 100%;
}

.game-row:hover {
  background: #f0f0f0;
  border-color: #ccc;
}

.game-row-left {
  display: flex;
  align-items: center;
  gap: 0.45rem;
}

.game-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.vs {
  color: #aaa;
}

.game-row-right {
  display: flex;
  align-items: center;
  gap: 0.6rem;
}

.game-score {
  font-size: 0.95rem;
  font-weight: 700;
  color: #111;
  letter-spacing: 0.03em;
}

.game-meta {
  color: #999;
  font-size: 0.72rem;
}

.game-status {
  border-radius: 4px;
  padding: 0.1rem 0.35rem;
  font-size: 0.68rem;
  font-weight: 600;
  text-transform: uppercase;
}

.status-live {
  background: rgba(42, 157, 143, 0.1);
  color: #2A9D8F;
}

.status-final {
  background: rgba(102, 102, 102, 0.1);
  color: #888;
}
</style>
