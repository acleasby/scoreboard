import { ref, computed } from 'vue'

const STORAGE_KEY = 'scoreboard_owned_games'

function loadOwnedGames(): string[] {
  try {
    const stored = localStorage.getItem(STORAGE_KEY)
    return stored ? JSON.parse(stored) : []
  } catch {
    return []
  }
}

function saveOwnedGames(games: string[]): void {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(games))
}

const ownedGames = ref<string[]>(loadOwnedGames())

export function useOwnership() {
  function addOwnedGame(gameId: string): void {
    if (!ownedGames.value.includes(gameId)) {
      ownedGames.value = [...ownedGames.value, gameId]
      saveOwnedGames(ownedGames.value)
    }
  }

  function isOwner(gameId: string): boolean {
    return ownedGames.value.includes(gameId)
  }

  const isOwnerComputed = (gameId: string) => computed(() => isOwner(gameId))

  return {
    ownedGames,
    addOwnedGame,
    isOwner,
    isOwnerComputed
  }
}
