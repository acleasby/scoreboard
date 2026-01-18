<template>
  <div class="not-found">
    <h1>Game Not Found</h1>
    <RouterLink to="/">Create a new game</RouterLink>
  </div>
</template>

<style scoped>
.not-found {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100vh;
  gap: 1rem;
}
</style>
