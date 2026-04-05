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
        :score-unsynced="awayUnsynced"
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
          <span v-if="hasPending" class="pending-spinner"></span>
          <button class="refresh-btn" @click="refresh" title="Refresh">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M23 4v6h-6M1 20v-6h6"/>
              <path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"/>
            </svg>
          </button>
          <button class="refresh-btn" @click="showQr = true" title="Share QR Code">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <rect x="2" y="2" width="8" height="8" rx="1"/>
              <rect x="14" y="2" width="8" height="8" rx="1"/>
              <rect x="2" y="14" width="8" height="8" rx="1"/>
              <rect x="14" y="14" width="4" height="4" rx="0.5"/>
              <line x1="22" y1="14" x2="22" y2="18"/>
              <line x1="18" y1="22" x2="22" y2="22"/>
            </svg>
          </button>
          <button class="refresh-btn" @click="showExitConfirm = true" title="New Game">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <line x1="12" y1="5" x2="12" y2="19"/>
              <line x1="5" y1="12" x2="19" y2="12"/>
            </svg>
          </button>
        </div>
      </div>

      <TeamScore
        :team="game.homeTeam"
        :is-owner="isOwner"
        :is-final="game.status === 'final'"
        :score-unsynced="homeUnsynced"
        @increment="incrementScore('home')"
        @decrement="decrementScore('home')"
      />

      <!-- Settings Panel -->
      <SettingsPanel
        v-if="showSettings && game"
        :game="game"
        :disabled="hasPending"
        @close="showSettings = false"
        @update-team="updateTeam"
        @set-period="setPeriod"
        @advance-period="advancePeriod"
        @finalize="finalizeGame"
        @reopen="reopenGame"
      />

      <!-- QR Code Overlay -->
      <div v-if="showQr" class="qr-overlay" @click.self="showQr = false">
        <div class="qr-panel">
          <button class="qr-close-btn" @click="showQr = false">X</button>
          <img v-if="qrDataUrl" :src="qrDataUrl" alt="QR Code" class="qr-image" />
          <span class="qr-url">{{ gameUrl }}</span>
        </div>
      </div>

      <!-- Exit Confirm Overlay -->
      <div v-if="showExitConfirm" class="qr-overlay" @click.self="showExitConfirm = false">
        <div class="confirm-panel">
          <p class="confirm-text">Leave this game and create a new one?</p>
          <div class="confirm-actions">
            <button class="confirm-btn cancel-btn" @click="showExitConfirm = false">Cancel</button>
            <button class="confirm-btn new-game-btn" @click="router.push('/')">New Game</button>
          </div>
        </div>
      </div>

      <!-- Error toast -->
      <div v-if="toastMessage" class="toast">
        <span>{{ toastMessage }}</span>
        <button v-if="queuePaused" class="toast-retry" @click="retry(); toastMessage = null">
          Retry
        </button>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import QRCode from 'qrcode'
import TeamScore from '../components/TeamScore.vue'
import PeriodDisplay from '../components/PeriodDisplay.vue'
import SettingsPanel from '../components/SettingsPanel.vue'
import { useGame } from '../composables/useGame'
import { useOwnership } from '../composables/useOwnership'

const route = useRoute()
const router = useRouter()
const gameId = computed(() => route.params.id as string)

const toastMessage = ref<string | null>(null)
let toastTimer: ReturnType<typeof setTimeout> | null = null

const {
  game,
  loading,
  error,
  connected,
  hasPending,
  homeUnsynced,
  awayUnsynced,
  queuePaused,
  incrementScore,
  decrementScore,
  updateTeam,
  advancePeriod,
  setPeriod,
  finalizeGame,
  reopenGame,
  retry,
  refresh
} = useGame(gameId.value, {
  onError: (msg: string) => {
    if (toastTimer !== null) {
      clearTimeout(toastTimer)
      toastTimer = null
    }
    toastMessage.value = msg
    // Score errors: queuePaused stays false — auto-dismiss after 3s
    // Settings queue errors: queuePaused becomes true — toast persists with Retry
    // For settings errors, queuePaused is set to true before this callback fires,
    // so this branch only runs for score errors (which never set queuePaused).
    if (!queuePaused.value) {
      toastTimer = setTimeout(() => {
        toastMessage.value = null
        toastTimer = null
      }, 3000)
    }
  }
})

const { isOwner: checkOwner } = useOwnership()
const isOwner = computed(() => checkOwner(gameId.value))

const showSettings = ref(false)
const showQr = ref(false)
const showExitConfirm = ref(false)
const qrDataUrl = ref('')
const gameUrl = ref('')

watch(showQr, async (visible) => {
  if (visible && !qrDataUrl.value) {
    gameUrl.value = window.location.href
    qrDataUrl.value = await QRCode.toDataURL(gameUrl.value, { width: 256, margin: 2 })
  }
})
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

.qr-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.qr-panel {
  background: white;
  border-radius: 1rem;
  padding: 1.5rem;
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0.75rem;
}

.qr-close-btn {
  position: absolute;
  top: 0.5rem;
  right: 0.75rem;
  background: none;
  border: none;
  font-size: 1.25rem;
  cursor: pointer;
  color: #666;
}

.qr-image {
  display: block;
  width: 256px;
  height: 256px;
}

.qr-url {
  font-size: 0.8rem;
  color: #666;
  word-break: break-all;
  text-align: center;
  max-width: 256px;
}

.confirm-panel {
  background: white;
  border-radius: 1rem;
  padding: 1.5rem;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 1.25rem;
}

.confirm-text {
  margin: 0;
  font-size: 1.1rem;
  color: #333;
  text-align: center;
}

.confirm-actions {
  display: flex;
  gap: 0.75rem;
}

.confirm-btn {
  padding: 0.5rem 1.25rem;
  border-radius: 0.5rem;
  border: none;
  font-size: 1rem;
  cursor: pointer;
}

.cancel-btn {
  background: #e0e0e0;
  color: #333;
}

.cancel-btn:hover {
  background: #d0d0d0;
}

.new-game-btn {
  background: #1D74F5;
  color: white;
}

.new-game-btn:hover {
  background: #1560d4;
}

.pending-spinner {
  width: 1rem;
  height: 1rem;
  border: 2px solid #ccc;
  border-top-color: #555;
  border-radius: 50%;
  animation: spin 0.7s linear infinite;
  display: inline-block;
  flex-shrink: 0;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.toast {
  position: fixed;
  bottom: 1.5rem;
  left: 50%;
  transform: translateX(-50%);
  background: #1a1a1a;
  color: white;
  border-radius: 0.5rem;
  padding: 0.6rem 1.2rem;
  font-size: 0.9rem;
  display: flex;
  align-items: center;
  gap: 0.75rem;
  z-index: 2000;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.4);
  white-space: nowrap;
}

.toast-retry {
  background: rgba(255, 255, 255, 0.15);
  border: 1px solid rgba(255, 255, 255, 0.3);
  color: white;
  border-radius: 0.25rem;
  padding: 0.2rem 0.6rem;
  font-size: 0.85rem;
  cursor: pointer;
}

.toast-retry:hover {
  background: rgba(255, 255, 255, 0.25);
}
</style>
