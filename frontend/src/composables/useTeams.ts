const STORAGE_KEY = 'scoreboard_saved_teams'
const MAX_TEAMS = 5

interface SavedTeam {
  name: string
  color: string
  lastUsed: number
}

function loadTeams(): SavedTeam[] {
  try {
    const stored = localStorage.getItem(STORAGE_KEY)
    return stored ? JSON.parse(stored) : []
  } catch {
    return []
  }
}

function persistTeams(teams: SavedTeam[]): void {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(teams))
}

export function useTeams() {
  function getSavedTeams(): SavedTeam[] {
    return loadTeams().sort((a, b) => b.lastUsed - a.lastUsed)
  }

  function saveTeam(name: string, color: string): void {
    const lower = name.trim().toLowerCase()
    if (lower === 'home' || lower === 'away') return

    const teams = loadTeams()
    const idx = teams.findIndex(t => t.name.toLowerCase() === name.toLowerCase())
    if (idx !== -1) {
      teams[idx] = { name, color, lastUsed: Date.now() }
    } else {
      teams.push({ name, color, lastUsed: Date.now() })
    }
    teams.sort((a, b) => b.lastUsed - a.lastUsed)
    persistTeams(teams.slice(0, MAX_TEAMS))
  }

  function removeTeam(name: string): void {
    const teams = loadTeams().filter(t => t.name.toLowerCase() !== name.toLowerCase())
    persistTeams(teams)
  }

  return { getSavedTeams, saveTeam, removeTeam }
}
