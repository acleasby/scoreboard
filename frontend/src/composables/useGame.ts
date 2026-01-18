import { ref, onMounted, onUnmounted } from 'vue'
import type { Game } from '../types/game'
import { getGame, subscribeToGame, updateScore as apiUpdateScore, updateGame as apiUpdateGame } from '../api/client'

export function useGame(gameId: string) {
  const game = ref<Game | null>(null)
  const loading = ref(true)
  const error = ref<string | null>(null)
  const connected = ref(false)

  let unsubscribe: (() => void) | null = null

  async function loadGame() {
    try {
      loading.value = true
      error.value = null
      game.value = await getGame(gameId)
      connected.value = true
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to load game'
      connected.value = false
    } finally {
      loading.value = false
    }
  }

  function subscribe() {
    unsubscribe = subscribeToGame(gameId, (updatedGame) => {
      game.value = updatedGame
      connected.value = true
    })
  }

  async function incrementScore(team: 'home' | 'away') {
    if (!game.value || game.value.status === 'final') return
    try {
      game.value = await apiUpdateScore(gameId, { team, delta: 1 })
    } catch (e) {
      console.error('Failed to update score:', e)
    }
  }

  async function decrementScore(team: 'home' | 'away') {
    if (!game.value || game.value.status === 'final') return
    try {
      game.value = await apiUpdateScore(gameId, { team, delta: -1 })
    } catch (e) {
      console.error('Failed to update score:', e)
    }
  }

  async function updateTeam(team: 'home' | 'away', name: string, color: string) {
    if (!game.value) return
    try {
      const update = team === 'home'
        ? { homeTeam: { name, color, score: game.value.homeTeam.score } }
        : { awayTeam: { name, color, score: game.value.awayTeam.score } }
      game.value = await apiUpdateGame(gameId, update)
    } catch (e) {
      console.error('Failed to update team:', e)
    }
  }

  async function advancePeriod() {
    if (!game.value) return
    try {
      game.value = await apiUpdateGame(gameId, {
        currentPeriod: game.value.currentPeriod + 1
      })
    } catch (e) {
      console.error('Failed to advance period:', e)
    }
  }

  async function setPeriod(period: number) {
    if (!game.value || period < 1) return
    try {
      game.value = await apiUpdateGame(gameId, { currentPeriod: period })
    } catch (e) {
      console.error('Failed to set period:', e)
    }
  }

  async function finalizeGame() {
    if (!game.value) return
    try {
      game.value = await apiUpdateGame(gameId, { status: 'final' })
    } catch (e) {
      console.error('Failed to finalize game:', e)
    }
  }

  async function reopenGame() {
    if (!game.value) return
    try {
      game.value = await apiUpdateGame(gameId, { status: 'active' })
    } catch (e) {
      console.error('Failed to reopen game:', e)
    }
  }

  async function refresh() {
    await loadGame()
  }

  onMounted(() => {
    loadGame()
    subscribe()
  })

  onUnmounted(() => {
    if (unsubscribe) {
      unsubscribe()
    }
  })

  return {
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
  }
}
