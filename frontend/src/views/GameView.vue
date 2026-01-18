<template>
  <div class="game-view">
    <!-- Loading State -->
    <div v-if="loading" class="loading">
      <p>Loading game...</p>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="error-state">
      <h1>Game Not Found</h1>
      <p>{{ error }}</p>
      <RouterLink to="/" class="back-link">Create a new game</RouterLink>
    </div>

    <!-- Game State -->
    <template v-else-if="game">
      <TeamScore
        :team="game.awayTeam"
        :is-owner="isOwner"
        :is-final="game.status === 'final'"
        :show-settings="true"
        @increment="incrementScore('away')"
        @decrement="decrementScore('away')"
        @open-settings="showSettings = true"
      />

      <div class="game-info">
        <PeriodDisplay
          :format="game.format"
          :current-period="game.currentPeriod"
          :is-final="game.status === 'final'"
        />
        <div class="status-bar">
          <span v-if="!connected" class="disconnected">Reconnecting...</span>
          <button class="refresh-btn" @click="refresh" title="Refresh">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M23 4v6h-6M1 20v-6h6"/>
              <path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"/>
            </svg>
          </button>
        </div>
      </div>

      <TeamScore
        :team="game.homeTeam"
        :is-owner="isOwner"
        :is-final="game.status === 'final'"
        @increment="incrementScore('home')"
        @decrement="decrementScore('home')"
      />

      <!-- Settings Panel -->
      <SettingsPanel
        v-if="showSettings && game"
        :game="game"
        @close="showSettings = false"
        @update-team="updateTeam"
        @set-period="setPeriod"
        @advance-period="advancePeriod"
        @finalize="finalizeGame"
        @reopen="reopenGame"
      />
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'
import TeamScore from '../components/TeamScore.vue'
import PeriodDisplay from '../components/PeriodDisplay.vue'
import SettingsPanel from '../components/SettingsPanel.vue'
import { useGame } from '../composables/useGame'
import { useOwnership } from '../composables/useOwnership'

const route = useRoute()
const gameId = computed(() => route.params.id as string)

const {
  game,
  loading,
  error,
  connected,
  incrementScore,
  decrementScore,
  updateTeam,
  advancePeriod,
  setPeriod,
  finalizeGame,
  reopenGame,
  refresh
} = useGame(gameId.value)

const { isOwner: checkOwner } = useOwnership()
const isOwner = computed(() => checkOwner(gameId.value))

const showSettings = ref(false)
</script>

<style scoped>
.game-view {
  display: flex;
  flex-direction: column;
  height: 100vh;
  width: 100%;
}

.loading,
.error-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100vh;
  gap: 1rem;
}

.error-state h1 {
  margin: 0;
}

.back-link {
  color: #1D74F5;
  text-decoration: none;
}

.back-link:hover {
  text-decoration: underline;
}

.game-info {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 1rem;
  padding: 0.5rem;
  background: #f5f5f5;
}

.status-bar {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.disconnected {
  color: #E63946;
  font-size: 0.875rem;
  animation: pulse 1.5s infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.5; }
}

.refresh-btn {
  background: none;
  border: none;
  cursor: pointer;
  padding: 0.5rem;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #666;
}

.refresh-btn:hover {
  background: rgba(0, 0, 0, 0.1);
}
</style>
