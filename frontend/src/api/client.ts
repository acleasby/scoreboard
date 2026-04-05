import type { Game, CreateGameRequest, UpdateGameRequest, UpdateScoreRequest, SetScoreRequest } from '../types/game'

const API_BASE = '/api'

async function handleResponse<T>(response: Response): Promise<T> {
  if (!response.ok) {
    const error = await response.json().catch(() => ({ error: 'Unknown error' }))
    throw new Error(error.error || 'Request failed')
  }
  return response.json()
}

export async function createGame(request: CreateGameRequest): Promise<Game> {
  const response = await fetch(`${API_BASE}/games`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(request)
  })
  return handleResponse<Game>(response)
}

export async function getGame(id: string): Promise<Game> {
  const response = await fetch(`${API_BASE}/games/${id}`)
  return handleResponse<Game>(response)
}

export async function listGames(): Promise<Game[]> {
  const response = await fetch(`${API_BASE}/games`)
  return handleResponse<Game[]>(response)
}

export async function updateGame(id: string, request: UpdateGameRequest): Promise<Game> {
  const response = await fetch(`${API_BASE}/games/${id}`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(request)
  })
  return handleResponse<Game>(response)
}

export async function updateScore(id: string, request: UpdateScoreRequest): Promise<Game> {
  const response = await fetch(`${API_BASE}/games/${id}/score`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(request)
  })
  return handleResponse<Game>(response)
}

export async function setScore(id: string, request: SetScoreRequest): Promise<Game> {
  const response = await fetch(`${API_BASE}/games/${id}/score`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(request)
  })
  return handleResponse<Game>(response)
}

export function subscribeToGame(id: string, onUpdate: (game: Game) => void): () => void {
  const eventSource = new EventSource(`${API_BASE}/games/${id}/events`)

  eventSource.addEventListener('update', (event) => {
    const game = JSON.parse(event.data) as Game
    onUpdate(game)
  })

  eventSource.addEventListener('error', () => {
    // EventSource will auto-reconnect
    console.warn('SSE connection error, reconnecting...')
  })

  return () => eventSource.close()
}
