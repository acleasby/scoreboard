import { ref, computed, onMounted, onUnmounted } from 'vue'
import type { Game } from '../types/game'
import {
  getGame,
  subscribeToGame,
  setScore as apiSetScore,
  updateGame as apiUpdateGame
} from '../api/client'

interface QueueItem {
  execute: () => Promise<Game>
  rollback: () => void
}

export function useGame(gameId: string, options?: { onError?: (msg: string) => void }) {
  const game = ref<Game | null>(null)
  const loading = ref(true)
  const error = ref<string | null>(null)
  const connected = ref(false)

  // Last scores confirmed by the server
  const serverHomeScore = ref(0)
  const serverAwayScore = ref(0)

  // Whether a score sync fetch is currently in-flight or waiting for network
  const pendingHomeSync = ref(false)
  const pendingAwaySync = ref(false)

  const homeUnsynced = computed(
    () => game.value !== null && game.value.homeTeam.score !== serverHomeScore.value
  )
  const awayUnsynced = computed(
    () => game.value !== null && game.value.awayTeam.score !== serverAwayScore.value
  )

  // Settings queue — plain array to avoid Vue reactifying functions
  const settingsQueue: QueueItem[] = []
  const settingsQueueLength = ref(0)
  const draining = ref(false)
  const queuePaused = ref(false)

  // hasPending covers settings queue only — score sync pending state is surfaced
  // via homeUnsynced/awayUnsynced (NOT SYNCED badge), not the status bar spinner.
  const hasPending = computed(() => settingsQueueLength.value > 0 || draining.value)

  let unsubscribe: (() => void) | null = null

  // Merge server state into local state, preserving optimistic scores when a sync is in-flight
  function mergeServerState(serverGame: Game) {
    if (!game.value) {
      game.value = serverGame
      serverHomeScore.value = serverGame.homeTeam.score
      serverAwayScore.value = serverGame.awayTeam.score
      return
    }
    serverHomeScore.value = serverGame.homeTeam.score
    serverAwayScore.value = serverGame.awayTeam.score
    // Non-score fields always update from server
    game.value.homeTeam.name = serverGame.homeTeam.name
    game.value.homeTeam.color = serverGame.homeTeam.color
    game.value.awayTeam.name = serverGame.awayTeam.name
    game.value.awayTeam.color = serverGame.awayTeam.color
    game.value.currentPeriod = serverGame.currentPeriod
    game.value.status = serverGame.status
    game.value.updatedAt = serverGame.updatedAt
    // Score: only update if no in-flight sync (otherwise keep optimistic value)
    if (!pendingHomeSync.value) game.value.homeTeam.score = serverGame.homeTeam.score
    if (!pendingAwaySync.value) game.value.awayTeam.score = serverGame.awayTeam.score
  }

  async function loadGame() {
    try {
      loading.value = true
      error.value = null
      const g = await getGame(gameId)
      game.value = g
      serverHomeScore.value = g.homeTeam.score
      serverAwayScore.value = g.awayTeam.score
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
      mergeServerState(updatedGame)
      connected.value = true
    })
  }

  // --- Score sync (independent of settings queue) ---

  async function syncScore(team: 'home' | 'away') {
    if (!navigator.onLine || !game.value) return

    const scoreSent = team === 'home' ? game.value.homeTeam.score : game.value.awayTeam.score

    try {
      const result = await apiSetScore(gameId, { team, score: scoreSent })

      const scoreAfter = team === 'home' ? game.value?.homeTeam.score : game.value?.awayTeam.score
      const userTappedDuring = scoreAfter !== undefined && scoreAfter !== scoreSent

      serverHomeScore.value = result.homeTeam.score
      serverAwayScore.value = result.awayTeam.score

      if (userTappedDuring) {
        // Keep pendingSync true; fire another sync with the new score
        syncScore(team)
      } else {
        if (team === 'home') pendingHomeSync.value = false
        else pendingAwaySync.value = false
        mergeServerState(result)
      }
    } catch (e) {
      if (e instanceof TypeError) {
        // Network error — pendingSync stays true; handleOnline will retry when back online
      } else {
        // Server error — roll back to last confirmed score
        if (game.value) {
          if (team === 'home') {
            game.value.homeTeam.score = serverHomeScore.value
            pendingHomeSync.value = false
          } else {
            game.value.awayTeam.score = serverAwayScore.value
            pendingAwaySync.value = false
          }
        }
        options?.onError?.('Score update failed')
      }
    }
  }

  function updateScoreOptimistic(team: 'home' | 'away', delta: 1 | -1) {
    if (!game.value || game.value.status === 'final') return
    const current = team === 'home' ? game.value.homeTeam.score : game.value.awayTeam.score
    const next = current + delta
    if (next < 0) return

    if (team === 'home') game.value.homeTeam.score = next
    else game.value.awayTeam.score = next

    const alreadyPending = team === 'home' ? pendingHomeSync.value : pendingAwaySync.value
    if (!alreadyPending) {
      if (team === 'home') pendingHomeSync.value = true
      else pendingAwaySync.value = true
      syncScore(team)
    }
    // If already pending: the in-flight or queued sync will detect the new score
    // via the userTappedDuring check and re-fire automatically
  }

  // --- Settings queue ---

  async function drainSettingsQueue() {
    if (draining.value || queuePaused.value || settingsQueue.length === 0) return
    if (!navigator.onLine) return

    draining.value = true
    const item = settingsQueue[0]!

    try {
      const result = await item.execute()
      settingsQueue.shift()
      settingsQueueLength.value--
      mergeServerState(result)
      draining.value = false
      drainSettingsQueue()
    } catch (e) {
      draining.value = false
      if (e instanceof TypeError) {
        // Network error — handleOnline will resume
      } else {
        // Server error — roll back and pause
        item.rollback()
        settingsQueue.shift()
        settingsQueueLength.value--
        queuePaused.value = true
        options?.onError?.('Update failed')
      }
    }
  }

  function enqueueSettingsOp(execute: () => Promise<Game>, rollback: () => void) {
    settingsQueue.push({ execute, rollback })
    settingsQueueLength.value++
    if (!navigator.onLine) return
    drainSettingsQueue()
  }

  // --- Public mutations ---

  function incrementScore(team: 'home' | 'away') {
    updateScoreOptimistic(team, 1)
  }

  function decrementScore(team: 'home' | 'away') {
    updateScoreOptimistic(team, -1)
  }

  function updateTeam(team: 'home' | 'away', name: string, color: string) {
    if (!game.value) return
    const prevName = team === 'home' ? game.value.homeTeam.name : game.value.awayTeam.name
    const prevColor = team === 'home' ? game.value.homeTeam.color : game.value.awayTeam.color

    if (team === 'home') { game.value.homeTeam.name = name; game.value.homeTeam.color = color }
    else { game.value.awayTeam.name = name; game.value.awayTeam.color = color }

    const update = team === 'home'
      ? { homeTeam: { name, color, score: game.value.homeTeam.score } }
      : { awayTeam: { name, color, score: game.value.awayTeam.score } }

    enqueueSettingsOp(
      () => apiUpdateGame(gameId, update),
      () => {
        if (!game.value) return
        if (team === 'home') { game.value.homeTeam.name = prevName; game.value.homeTeam.color = prevColor }
        else { game.value.awayTeam.name = prevName; game.value.awayTeam.color = prevColor }
      }
    )
  }

  function advancePeriod() {
    if (!game.value) return
    const prevPeriod = game.value.currentPeriod
    const nextPeriod = prevPeriod + 1
    game.value.currentPeriod = nextPeriod
    enqueueSettingsOp(
      () => apiUpdateGame(gameId, { currentPeriod: nextPeriod }),
      () => { if (game.value) game.value.currentPeriod = prevPeriod }
    )
  }

  function setPeriod(period: number) {
    if (!game.value || period < 1) return
    const prevPeriod = game.value.currentPeriod
    game.value.currentPeriod = period
    enqueueSettingsOp(
      () => apiUpdateGame(gameId, { currentPeriod: period }),
      () => { if (game.value) game.value.currentPeriod = prevPeriod }
    )
  }

  function finalizeGame() {
    if (!game.value) return
    const prevStatus = game.value.status
    game.value.status = 'final'
    enqueueSettingsOp(
      () => apiUpdateGame(gameId, { status: 'final' }),
      () => { if (game.value) game.value.status = prevStatus }
    )
  }

  function reopenGame() {
    if (!game.value) return
    const prevStatus = game.value.status
    game.value.status = 'active'
    enqueueSettingsOp(
      () => apiUpdateGame(gameId, { status: 'active' }),
      () => { if (game.value) game.value.status = prevStatus }
    )
  }

  function retry() {
    queuePaused.value = false
    drainSettingsQueue()
  }

  async function refresh() {
    await loadGame()
  }

  function handleOnline() {
    if (pendingHomeSync.value) syncScore('home')
    if (pendingAwaySync.value) syncScore('away')
    if (!queuePaused.value) drainSettingsQueue()
  }

  onMounted(() => {
    loadGame()
    subscribe()
    window.addEventListener('online', handleOnline)
  })

  onUnmounted(() => {
    if (unsubscribe) unsubscribe()
    window.removeEventListener('online', handleOnline)
  })

  return {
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
  }
}
