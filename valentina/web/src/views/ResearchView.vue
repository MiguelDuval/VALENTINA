<template>
  <div class="valentina-page">
    <div class="valentina-page-header">
      <h1 class="valentina-page-title">Поиск заказов</h1>
      <p class="valentina-page-subtitle">Поисковый разведчик: ИИ планирует запросы, подключённые источники возвращают наблюдения, CRM хранит результаты.</p>
      <a href="#/valentina/research/pipeline" class="scout-link" data-test="pipeline-link" style="display:inline-block;margin-top:10px">Рабочая цепочка: поиск → первоисточник → аудит → оценка</a>
    </div>

    <section class="scout-settings">
      <div class="scout-heading"><strong>Задание разведчику</strong><a href="#/valentina/sources" class="scout-link">Настроить источники →</a></div>
      <label>Агент-разведчик <select v-model="agentName" :disabled="running">
        <option value="">Встроенный поисковый разведчик (основная модель)</option>
        <option v-for="a in scoutAgents" :key="a.name" :value="a.name">{{ a.label }} · {{ a.model }}</option>
      </select></label>
      <p class="valentina-toolbar-count"><a class="scout-link" href="#/agents/workbench">Создать и настроить рабочего агента →</a> <span v-if="agentName">Выбранный агент формирует запросы к FreeSerp, Brave и GDELT. TED и RSS работают без ИИ.</span></p>
      <p v-if="agentName && !hasAIIndex" class="valentina-error">Выберите хотя бы один разрешённый веб-индекс FreeSerp, Brave или GDELT.</p>
      <label>Что искать <input v-model="services" maxlength="200" placeholder="Ремонт, отделка и небольшое строительство" /></label>
      <label>География <select v-model="region"><option value="valencia">Провинция Валенсия</option><option value="comunitat">Валенсийское сообщество</option><option value="spain">Испания</option></select></label>
      <p class="valentina-toolbar-count">Параметры передаются поисковому ИИ и индексам. Не вводите личные данные клиентов. TED применяет географию и класс работ; обычные RSS/Atom-ленты не фильтруются этим заданием автоматически.</p>
      <div v-if="scoutStatus.model" class="valentina-toolbar-count">Модель: {{ scoutStatus.model }}. Brave Search: {{ scoutStatus.brave_configured ? 'ключ настроен' : 'ключ не настроен' }}.</div>
      <div v-if="sources.length" class="scout-sources">
        <label v-for="source in sources" :key="source.source_id" class="scout-source">
          <input type="checkbox" v-model="selected" :value="source.source_id" :disabled="running || !source.manual_run_allowed" />
          <span>{{ source.name }} <small v-if="!source.manual_run_allowed">{{ source.manual_run_reason || 'Не разрешён' }}</small></span>
        </label>
      </div>
      <p class="valentina-toolbar-count">Для поиска по веб-индексу подключите Brave; GDELT ищет в новостях, TED — в тендерах. Можно запускать отдельно, не ожидая недоступный источник.</p>
    </section>
    <div class="valentina-toolbar">
      <button type="button" class="valentina-btn" @click="startRun" :disabled="loading || running || !hasApprovedSources || (Boolean(agentName) && !hasAIIndex)">{{ running ? 'Исследование выполняется…' : 'Запустить исследование' }}</button>
      <button type="button" class="valentina-btn" @click="refresh" :disabled="loading">Обновить</button>
      <span v-if="!hasApprovedSources" class="valentina-toolbar-count" style="color: var(--valentina-red)">Нет разрешённых источников — <a href="#/valentina/sources" class="text-valentina-accent underline">Добавить источник поиска →</a></span>
      <span v-else class="valentina-toolbar-count">Ручной запуск утверждённых источников. Результаты требуют ручной проверки.</span>
    </div>
    <p v-if="hasApprovedSources" class="valentina-toolbar-count">Выбрано источников: {{ selected.length }}. ИИ планирует запросы к поисковым индексам; ленты и TED работают независимо.</p>
    <p v-for="s in sources.filter(s => !s.manual_run_allowed)" :key="s.source_id" class="valentina-toolbar-count">{{ s.name }}: {{ s.manual_run_reason || 'Запуск не разрешён сервером' }}</p>
    <p class="valentina-toolbar-count">Наблюдение в ленте или индексе — не подтверждённый заказ. Оригинальный URL, время наблюдения и выдержки доступны в карточке кандидата: <a href="#/valentina/opportunities">Открыть кандидатов</a>.</p>

    <p v-if="notice" role="status">{{ notice }}</p>
    <div v-if="error" role="alert" class="valentina-error">{{ error }}</div>
    <div class="valentina-research-content">
      <div v-if="loading" class="valentina-loading">Загрузка...</div>
      <div v-else-if="runs.length === 0" class="valentina-empty">Запусков пока нет. <a v-if="!hasApprovedSources" href="#/valentina/sources" class="text-valentina-accent underline">Настроить первый источник</a><span v-else>Нажмите «Запустить исследование» выше.</span></div>
      <div v-else class="valentina-list">
        <div v-for="r in runs" :key="r.run_id" class="valentina-run-card">
          <div class="valentina-card-title">Исследование {{ r.run_id.slice(-8) }}</div>
          <div class="valentina-card-meta">
            <span class="valentina-badge" :class="`valentina-run-status-${r.status}`">{{ statusLabel(r.status) }}</span>
            <span class="valentina-cell-date">{{ formatDate(r.started_at) }}</span>
            <span v-if="r.completed_at">Завершено: {{ formatDate(r.completed_at) }}</span>
          </div>
          <div class="valentina-run-stats">
            <span class="valentina-stat"><strong>{{ r.candidate_count }}</strong> кандидатов</span>
            <span class="valentina-stat"><strong>{{ r.verified_count }}</strong> проверено</span>
            <span class="valentina-stat"><strong>{{ r.duplicate_count }}</strong> дубликатов</span>
            <span class="valentina-stat"><strong>{{ r.accepted_count }}</strong> принято</span>
            <span class="valentina-stat"><strong>{{ r.rejected_count }}</strong> отклонено</span>
          </div>
          <div v-if="r.status === 'running'" class="valentina-run-actions">
            <button type="button" class="valentina-btn valentina-btn-danger" @click="cancelRun(r.run_id)">Отмена</button>
          </div>
          <div v-else-if="r.status === 'completed' || r.status === 'failed'" class="valentina-run-actions">
            <button type="button" class="valentina-btn" @click="startRun" :disabled="loading || running || !hasApprovedSources || (Boolean(agentName) && !hasAIIndex)">Новый запуск</button>
          </div>
          <div v-if="r.notes" class="valentina-card-notes">{{ r.notes }}</div><a v-if="r.status === 'completed' && r.candidate_count" href="#/valentina/opportunities" class="scout-link">Открыть найденные заказы →</a>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { apiFetch } from '../composables/useApi'

const loading = ref(false)
const error = ref(null)
const runs = ref([])
const sources = ref([])
const running = ref(false)
const notice = ref(null)
const selected = ref([])
const services = ref('reformas, rehabilitación, albañilería, pintura, instalaciones y pequeñas obras')
const region = ref('valencia')
const scoutStatus = ref({})
const scoutAgents = ref([])
const agentName = ref('')
const hasAIIndex = computed(() => sources.value.some(s => s.manual_run_allowed === true && selected.value.includes(s.source_id) && ['freeserp_search','brave_search','gdelt_search'].includes(s.retrieval_method)))
const loadScoutAgents = async () => {
  try {
    const data = await apiFetch('/api/v1/valentina/business-agents')
    scoutAgents.value = (Array.isArray(data.agents) ? data.agents : []).filter(a=>a.role==='scout' && a.ready)
    const requested = new URLSearchParams((window.location.hash.split('?')[1] || '')).get('agent')
    if (requested && scoutAgents.value.some(a=>a.name===requested)) {
      agentName.value=requested
      selected.value=sources.value.filter(s=>s.manual_run_allowed && ['freeserp_search','brave_search','gdelt_search'].includes(s.retrieval_method)).map(s=>s.source_id)
    }
  } catch { scoutAgents.value=[] }
}
let initializedSources = false
const hasApprovedSources = computed(() => sources.value.some(s => s.manual_run_allowed === true && selected.value.includes(s.source_id)))

const load = async (preserveError = false) => {
  loading.value = true
  if (!preserveError) error.value = null
  try {
    const res = await apiFetch('/api/v1/valentina/research-runs')
    runs.value = res.runs || []
  } catch (e) {
    error.value = 'Не удалось загрузить исследования'
  } finally {
    loading.value = false
  }
}

const loadSources = async () => {
  try {
    const res = await apiFetch('/api/v1/valentina/sources')
    sources.value = res.sources || []
    const eligible = sources.value.filter(s=>s.manual_run_allowed===true).map(s=>s.source_id)
    selected.value = initializedSources ? selected.value.filter(id=>eligible.includes(id)) : eligible
    initializedSources = true
  } catch (e) {
    sources.value = []
    error.value = 'Не удалось загрузить разрешения источников'
  }
}

onMounted(async () => {
  await load()
  await loadSources()
  await loadScoutAgents()
  try { scoutStatus.value = await apiFetch('/api/v1/valentina/scout/status') } catch { /* optional status must not prevent existing feed use */ }
})

const refresh = async () => { await load(); await loadSources() }
const statusLabel = status => ({ running: 'Выполняется', completed: 'Завершено', failed: 'Ошибка / прервано', cancelled: 'Отменено' }[status] || status)
const runError = e => ({
  'research source busy': 'Источник уже используется. Дождитесь завершения и обновите историю.',
  'research quota unavailable': 'Достигнут дневной лимит или ещё не прошёл минимальный интервал. Повторите вручную позже.',
  'research run is not active': 'Запуск уже завершён или не выполняется. Обновите историю.',
  'research policy invalid': 'Проверьте утверждение и ограничения источников.',
  'search agent unavailable': 'Выбранный разведчик недоступен. Проверьте настройки агента.',
  'search agent requires an AI search index': 'Выберите разрешённый веб-индекс для агента.',
}[e?.message] || 'Не удалось запустить исследование')

const startRun = async () => {
  if (loading.value || running.value || !hasApprovedSources.value || (agentName.value && !hasAIIndex.value)) return
  running.value = true
  error.value = null
  notice.value = null
  try {
    const approvedSourceIds = sources.value
      .filter(s => s.manual_run_allowed === true && selected.value.includes(s.source_id))
      .map(s => s.source_id)
    const res = await apiFetch('/api/v1/valentina/research-runs', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ source_ids: approvedSourceIds, services: services.value, region: region.value, ...(agentName.value ? {agent_name:agentName.value} : {}), notes: 'Manual research run' })
    })
    if (res.error && res.status === 'blocked') {
      error.value = 'Исследование заблокировано: проверьте разрешения источников'
      return
    }
    await load()
    if (res.run?.status === 'completed') notice.value = 'Поиск завершён. Кандидатов: ' + res.run.candidate_count + '. Откройте найденные заказы для проверки.'
    else if (res.run?.status === 'failed') error.value = 'Не удалось получить данные источника. Проверьте адрес, доступность ленты и подробности запуска ниже.'
  } catch (e) {
    error.value = runError(e)
    await load(true)
  } finally {
    running.value = false
    await loadSources()
  }
}

const cancelRun = async (runID) => {
  loading.value = true
  error.value = null
  try {
    await apiFetch('/api/v1/valentina/research-runs/' + encodeURIComponent(runID) + '/cancel', {
      method: 'POST'
    })
    notice.value = 'Отмена запрошена. Источник остаётся занят до остановки; обновите историю.'
    await load()
  } catch (e) {
    error.value = e?.message === 'research run is not active' ? runError(e) : 'Не удалось отменить исследование'
    await load(true)
  } finally {
    loading.value = false
  }
}

const formatDate = (d) => d ? new Date(d).toLocaleString('ru-RU') : '—'
</script>

<style scoped>
.valentina-page { padding: 24px; max-width: 1000px; margin: 0 auto; height: 100%; overflow-y: auto; }
.valentina-page-header { margin-bottom: 24px; }
.scout-settings {display:flex;flex-direction:column;gap:10px;padding:16px;margin-bottom:16px;border:1px solid var(--valentina-border);border-radius:10px;background:var(--valentina-surface);}
.scout-heading {display:flex;justify-content:space-between;align-items:center;gap:10px;}
.scout-settings > label {display:flex;flex-direction:column;gap:4px;font-size:13px;}
.scout-settings > label input,.scout-settings select {padding:8px;border:1px solid var(--valentina-border);border-radius:6px;background:var(--valentina-bg);color:var(--valentina-text);}
.scout-source {display:flex;align-items:center;gap:8px;padding:6px 0;font-size:13px;}
.scout-source small {display:block;color:var(--valentina-muted);}
.scout-link {color:#10b981;font-weight:600;text-decoration:underline;}

.valentina-page-title { font-size: 24px; font-weight: 600; margin: 0 0 8px 0; color: var(--valentina-text); }
.valentina-page-subtitle { font-size: 14px; color: var(--valentina-muted); margin: 0; }
.valentina-research-content { display: flex; flex-direction: column; gap: 16px; }
.valentina-loading { display: flex; align-items: center; justify-content: center; padding: 48px; color: var(--valentina-muted); }
.valentina-empty { display: flex; align-items: center; justify-content: center; padding: 48px; color: var(--valentina-muted); }
.valentina-list { display: flex; flex-direction: column; gap: 12px; }
.valentina-run-card {
  padding: 16px;
  border: 1px solid var(--valentina-border);
  border-radius: 8px;
  background: var(--valentina-surface);
}
.valentina-card-title { font-size: 16px; font-weight: 600; margin: 0 0 8px 0; color: var(--valentina-text); }
.valentina-card-meta { display: flex; gap: 8px; margin-bottom: 12px; flex-wrap: wrap; }
.valentina-card-notes { font-size: 13px; color: var(--valentina-text); margin-top: 12px; }
.valentina-run-stats { display: flex; gap: 16px; margin-top: 12px; }
.valentina-stat { font-size: 13px; color: var(--valentina-text); }
.valentina-badge {
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 4px;
  text-transform: uppercase;
}
.valentina-run-status-running { background: var(--valentina-blue); color: #ffffff; }
.valentina-run-status-completed { background: var(--valentina-green); color: #001a14; }
.valentina-run-status-failed { background: var(--valentina-red); color: #ffffff; }
.valentina-error { padding: 16px; color: var(--valentina-red); background: rgba(255,126,136,0.1); border-radius: 6px; margin-bottom: 16px; }
.valentina-toolbar { display: flex; align-items: center; gap: 10px; margin-bottom: 18px; flex-wrap: wrap; }
.valentina-toolbar-count { color: var(--valentina-muted); font-size: 13px; }
.valentina-run-actions { display: flex; gap: 8px; margin-top: 12px; }
.valentina-btn-danger { background: var(--valentina-red); color: #ffffff; }
</style>
