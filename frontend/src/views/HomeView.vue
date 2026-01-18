<template>
  <div class="home">
    <h1>Scoreboard</h1>
    <button @click="createGame">Create Game</button>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'

const router = useRouter()

function createGame() {
  // TODO: implement
  router.push('/game/test')
}
</script>

<style scoped>
.home {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100vh;
  gap: 1rem;
}
</style>
