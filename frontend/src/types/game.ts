export type GameFormat = 'halves' | 'quarters' | 'periods' | 'innings' | 'sets' | 'none'
export type GameStatus = 'active' | 'final'

export interface Team {
  name: string
  color: string
  score: number
}

export interface Game {
  id: string
  homeTeam: Team
  awayTeam: Team
  format: GameFormat
  currentPeriod: number
  status: GameStatus
  createdAt: string
  updatedAt: string
}

export interface CreateGameRequest {
  homeTeam: { name: string; color: string }
  awayTeam: { name: string; color: string }
  format: GameFormat
}

export interface UpdateGameRequest {
  homeTeam?: { name: string; color: string; score: number }
  awayTeam?: { name: string; color: string; score: number }
  currentPeriod?: number
  status?: GameStatus
}

export interface UpdateScoreRequest {
  team: 'home' | 'away'
  delta: 1 | -1
}

export interface SetScoreRequest {
  team: 'home' | 'away'
  score: number
}
