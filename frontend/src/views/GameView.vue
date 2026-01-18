<template>
  <div class="game">
    <p>Game: {{ route.params.id }}</p>
  </div>
</template>

<script setup lang="ts">
import { useRoute } from 'vue-router'

const route = useRoute()
</script>

<style scoped>
.game {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
