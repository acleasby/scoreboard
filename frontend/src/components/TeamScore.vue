<template>
  <div class="team-score" :style="{ backgroundColor: team.color }">
    <div class="team-header">
      <span class="team-name">{{ team.name }}</span>
      <button v-if="isOwner && showSettings" class="settings-btn" @click="$emit('openSettings')">
        <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="12" cy="12" r="3"/>
          <path d="M12 1v4M12 19v4M4.22 4.22l2.83 2.83M16.95 16.95l2.83 2.83M1 12h4M19 12h4M4.22 19.78l2.83-2.83M16.95 7.05l2.83-2.83"/>
        </svg>
      </button>
    </div>

    <div class="score-container">
      <button
        v-if="isOwner && !isFinal"
        class="score-btn decrement"
        @click="$emit('decrement')"
      >-</button>

      <span class="score">{{ team.score }}</span>

      <button
        v-if="isOwner && !isFinal"
        class="score-btn increment"
        @click="$emit('increment')"
      >+</button>
    </div>

    <div v-if="scoreUnsynced" class="unsynced-badge">
      <span class="unsynced-dot"></span>
      NOT SYNCED
    </div>
  </div>
</template>

<script setup lang="ts">
import type { Team } from '../types/game'

defineProps<{
  team: Team
  isOwner: boolean
  isFinal: boolean
  showSettings?: boolean
  scoreUnsynced?: boolean
}>()

defineEmits<{
  increment: []
  decrement: []
  openSettings: []
}>()
</script>

<style scoped>
.team-score {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  flex: 1;
  padding: 1rem;
  color: white;
  position: relative;
}

.team-header {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin-bottom: 1rem;
}

.team-name {
  font-size: 2rem;
  font-weight: bold;
  text-shadow: 0 2px 4px rgba(0, 0, 0, 0.3);
}

.settings-btn {
  background: rgba(255, 255, 255, 0.2);
  border: none;
  border-radius: 50%;
  padding: 0.5rem;
  cursor: pointer;
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
}

.settings-btn:hover {
  background: rgba(255, 255, 255, 0.3);
}

.score-container {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.score {
  font-size: 8rem;
  font-weight: bold;
  line-height: 1;
  text-shadow: 0 4px 8px rgba(0, 0, 0, 0.3);
  min-width: 3ch;
  text-align: center;
}

.score-btn {
  width: 3rem;
  height: 3rem;
  border-radius: 50%;
  border: 3px solid white;
  background: rgba(255, 255, 255, 0.2);
  color: white;
  font-size: 2rem;
  font-weight: bold;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
}

.score-btn:hover {
  background: rgba(255, 255, 255, 0.4);
}

.score-btn:active {
  transform: scale(0.95);
}

.unsynced-badge {
  display: flex;
  align-items: center;
  gap: 0.35rem;
  background: rgba(0, 0, 0, 0.35);
  border-radius: 1rem;
  padding: 0.2rem 0.65rem;
  font-size: 0.7rem;
  font-weight: 600;
  letter-spacing: 0.04em;
  color: rgba(255, 255, 255, 0.9);
  margin-top: 0.5rem;
}

.unsynced-dot {
  width: 0.45rem;
  height: 0.45rem;
  border-radius: 50%;
  background: #FFD700;
  flex-shrink: 0;
}
</style>
