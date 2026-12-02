<template>
  <main class="h-full overflow-y-auto bg-valentina-bg">
    <div class="mx-auto max-w-5xl px-6 py-8">
      <h1 class="text-2xl font-semibold text-valentina-text">{{ kind === 'ai' ? 'ИИ и автоматизация' : 'Настройки' }}</h1>
      <p class="mt-2 text-sm text-valentina-muted">{{ kind === 'ai' ? 'Настройте помощников для поиска заказов и обработки заявок.' : 'Настройки и обслуживание локальной программы.' }}</p>
      <div class="mt-7 grid grid-cols-1 sm:grid-cols-2 gap-4">
        <RouterLink v-for="item in destinations" :key="item.path" :to="item.path"
          class="rounded-xl border border-valentina-border bg-valentina-surface p-5 hover:border-valentina-accent focus-visible:outline focus-visible:outline-valentina-accent">
          <h2 class="text-sm font-semibold text-valentina-text">{{ item.title }}</h2>
          <p class="mt-2 text-xs leading-5 text-valentina-muted">{{ item.description }}</p>
          <span class="mt-4 inline-block text-xs text-valentina-accent">Открыть →</span>
        </RouterLink>
      </div>
    </div>
  </main>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import { AI_DESTINATIONS, SUPPORT_DESTINATIONS } from '../utils/navLayout'
const props = defineProps<{ kind: 'ai' | 'settings' }>()
const destinations = computed(() => props.kind === 'ai' ? AI_DESTINATIONS : SUPPORT_DESTINATIONS)
</script>
