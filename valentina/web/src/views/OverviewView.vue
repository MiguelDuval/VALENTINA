<template>
  <main class="h-full overflow-y-auto bg-valentina-bg">
    <div class="mx-auto max-w-5xl px-6 py-8 space-y-6">
      <header>
        <p class="text-xs tracking-widest font-semibold text-valentina-accent">VALENTINA · РЕМОНТ И СТРОИТЕЛЬСТВО</p>
        <h1 class="mt-2 text-3xl font-semibold text-valentina-text">Рабочий центр</h1>
        <p class="mt-2 text-sm text-valentina-muted">Поиск заказов, входящие заявки и управление проектами.</p>
      </header>
      <section class="rounded-2xl border border-valentina-accent/30 bg-valentina-surface p-5">
        <h2 class="text-lg font-semibold text-valentina-text">Найти новые заказы</h2>
        <p class="mt-2 text-sm text-valentina-muted">Запуск поиска по утверждённым источникам. Найденные объявления требуют проверки.</p>
        <div class="mt-4 flex flex-wrap gap-3">
          <RouterLink to="/valentina/research" class="rounded-xl bg-valentina-accent px-4 py-2.5 text-sm font-semibold text-[#071511]">Открыть поиск →</RouterLink>
          <RouterLink to="/valentina/sources" class="rounded-xl border border-valentina-border px-4 py-2.5 text-sm text-valentina-text">Настроить источники</RouterLink>
        </div>
        <p data-testid="research-summary" class="mt-3 text-xs text-valentina-muted">{{ summary.research }}</p>
      </section>
      <section class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <RouterLink v-for="item in cards" :key="item.path" :to="item.path"
          class="rounded-xl border border-valentina-border bg-valentina-surface p-5 hover:border-valentina-accent">
          <h2 class="text-base font-semibold text-valentina-text">{{ item.title }}</h2>
          <p class="mt-2 text-sm text-valentina-muted">{{ item.description }}</p>
          <p v-if="item.key" :data-testid="item.key + '-summary'" class="mt-3 text-xs text-valentina-accent">{{ summary[item.key] }}</p>
        </RouterLink>
      </section>
      <button type="button" class="text-xs text-valentina-accent hover:underline disabled:opacity-50" :disabled="loading" @click="refresh">Обновить состояние</button>
    </div>
  </main>
</template>
<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { apiFetch } from '../composables/useApi'
type SummaryKey = 'opportunities' | 'leads' | 'research'
const summary = reactive<Record<SummaryKey,string>>({ opportunities: 'Загрузка…', leads: 'Загрузка…', research: 'Загрузка…' })
const cards: { path: string; title: string; description: string; key?: SummaryKey }[] = [
  { path: '/valentina/opportunities', title: 'Найденные заказы', description: 'Проверка объявлений, доказательств и соответствия вашим услугам.', key: 'opportunities' },
  { path: '/valentina/leads', title: 'Входящие заявки', description: 'Обращения клиентов, ручная регистрация и обработка.', key: 'leads' },
  { path: '/valentina/projects', title: 'Проекты и сметы', description: 'Работы, версии смет и документы.' },
  { path: '/valentina/companies', title: 'Компании', description: 'Организации и связанные коммерческие возможности.' },
]
const loading = ref(false)
async function loadList(key: 'opportunities' | 'leads') {
  try {
    const data = await apiFetch('/api/v1/valentina/' + key + '?limit=1&offset=0')
    if (!data || typeof data !== 'object') throw new Error('Invalid response')
    const response = data as Record<string, unknown>
    const items = response[key] === null && response.count === 0 ? [] : response[key]
    if (!Array.isArray(items)) throw new Error('Invalid list')
    summary[key] = items.length ? 'Есть сохранённые записи' : 'Пока нет записей'
  } catch { summary[key] = 'Не удалось загрузить данные' }
}
async function loadResearch() {
  try {
    const data = await apiFetch('/api/v1/valentina/research-runs')
    if (!data || typeof data !== 'object') throw new Error('Invalid response')
    const response = data as Record<string, unknown>
    const runs = response.runs === null && response.count === 0 ? [] : response.runs
    if (!Array.isArray(runs)) throw new Error('Invalid runs')
    summary.research = runs.some((run: {status: string}) => run.status === 'running') ? 'Поиск выполняется' : runs.length ? 'Есть история запусков' : 'Поиск ещё не запускался'
  } catch { summary.research = 'Не удалось загрузить состояние поиска' }
}
async function refresh() {
  if (loading.value) return
  loading.value = true
  try { await Promise.all([loadList('opportunities'), loadList('leads'), loadResearch()]) }
  finally { loading.value = false }
}
onMounted(refresh)
</script>
