<template>
  <div class="valentina-page">
    <header class="mb-5">
      <h1 class="text-2xl font-semibold text-valentina-text">Источники поиска</h1>
      <p class="mt-2 text-sm text-valentina-muted">Реестр публичных источников. Добавьте ленту, проверьте условия и разрешите поиск.</p>
    </header>
    <p v-if="error" role="alert" class="rounded-lg p-3 mb-4 text-red-400 bg-red-500/10">{{ error }}</p>
    <p v-if="notice" role="status" class="mb-4 text-valentina-accent">{{ notice }}</p>
    <div class="flex flex-wrap gap-3 mb-4">
      <button type="button" class="btn primary" data-test="add-source" @click="openForm(false)" :disabled="busy">Добавить источник</button>
      <button type="button" class="btn" @click="load()" :disabled="loading || busy">Обновить</button>
      <a v-if="readyCount" href="#/valentina/research" class="btn">Перейти к поиску ({{ readyCount }}) →</a>
    </div>
    <section v-if="!showForm" class="panel mb-4">
      <h2 class="heading">Каталог источников и поисковых систем</h2>
      <p class="mt-2 text-sm">Выберите готовое подключение или добавьте собственную публичную RSS/Atom-ленту. Реестр остаётся доступным после подключения.</p>
      <div class="catalog-grid mt-3">
        <article class="catalog-item" v-for="entry in catalog" :key="entry.id">
          <strong>{{ entry.title }}</strong>
          <p class="hint">{{ entry.description }}</p>
          <button type="button" class="btn" :data-test="entry.id" :disabled="busy || sources.some(s => s.base_url === entry.profile.base_url)" @click="openForm(entry.id)">{{ sources.some(s => s.base_url === entry.profile.base_url) ? 'Уже в реестре' : entry.button }}</button>
        </article>
      </div>
      <div class="mt-4">
        <button type="button" class="btn" @click="showBraveKey = !showBraveKey">Настроить ключ Brave Search</button>
        <p class="hint mt-2">Brave — общий индекс веб-страниц, включая частные и коммерческие площадки. Требует отдельного ключа. Ключ NVIDIA не является поисковым ключом. Условия и доступность площадок проверяются отдельно.</p>
        <form v-if="showBraveKey" @submit.prevent="saveBraveKey" class="space-y-2 mt-3">
          <label class="field">API-ключ Brave <input v-model.trim="braveKey" type="password" autocomplete="off" required /></label>
          <button type="submit" class="btn primary" :disabled="busy || !braveKey">Сохранить в защищённом хранилище</button>
          <a href="https://brave.com/search/api/" target="_blank" rel="noopener noreferrer" class="btn">Получить ключ / условия</a>
        </form>
      </div>
      <p class="hint mt-3">Разведчик ИИ выбирает запросы для подключённых индексов, а TED ищет по географии и классу строительных работ. Результаты индексов не заменяют проверку оригинала.</p>
    </section>
    <form v-if="showForm" @submit.prevent="createSource" class="panel mb-4 space-y-3" data-test="source-form">
      <h2 class="heading">Новый источник</h2>
      <label class="field">Название <input v-model.trim="form.name" required maxlength="200" data-test="source-name" placeholder="Например, закупки и ремонт" /></label>
      <label class="field">Издатель <input v-model.trim="form.publisher" required maxlength="200" data-test="source-publisher" placeholder="Организация или площадка" /></label>
      <label class="field">Адрес источника (HTTPS) <input v-model.trim="form.base_url" :readonly="isSearch(form.source_type)" type="url" required data-test="source-url" placeholder="https://example.com/feed.xml" /></label>
      <label class="field">Формат <select v-model="form.source_type" :disabled="isSearch(form.source_type)" data-test="source-type"><option value="rss">RSS</option><option value="atom">Atom</option><option value="publisher_page">Точный первоисточник (HTML/текст)</option><option value="ted_search" v-if="isSearch(form.source_type)">TED API</option><option value="gdelt_search" v-if="isSearch(form.source_type)">GDELT News</option><option value="freeserp_search" v-if="isSearch(form.source_type)">FreeSerp Web Search</option><option value="brave_search" v-if="isSearch(form.source_type)">Brave Web Search</option></select></label>
      <label class="field">Условия использования / документация источника <input v-model.trim="form.terms_url" type="url" required data-test="source-terms" placeholder="https://example.com/terms" /></label>
      <a v-if="safeURL(form.terms_url)" :href="safeURL(form.terms_url)" target="_blank" rel="noopener noreferrer" class="text-valentina-accent">Открыть условия в новой вкладке ↗</a>
      <p class="hint">Не вводите пароли и токены в адреса. Для первоисточника разрешается только точный URL без перенаправлений, публичный HTML/текст до 512 КБ. Интервал 15 минут, 4 попытки в сутки, таймаут 30 секунд; один запрос одновременно.</p>
      <label class="flex items-start gap-2"><input v-model="form.reviewed" type="checkbox" data-test="source-reviewed" /> <span>Я проверил условия доступа и разрешаю получать публичные результаты из этого источника в указанных пределах.</span></label>
      <label v-if="form.reviewed" class="field">Основание разрешения <input v-model.trim="form.reason" required maxlength="500" data-test="source-reason" placeholder="Например, разрешённая публичная RSS-лента" /></label>
      <div class="flex flex-wrap gap-2">
        <button type="submit" class="btn primary" data-test="source-save" :disabled="busy">{{ form.reviewed ? 'Добавить и разрешить поиск' : 'Добавить на проверку' }}</button>
        <button type="button" class="btn" @click="showForm = false" :disabled="busy">Отмена</button>
      </div>
    </form>
    <div v-if="loading" class="hint py-6">Загрузка...</div>
    <p v-else-if="!sources.length" class="hint py-4">Источников пока нет. Добавьте свой источник или выберите готовый шаблон.</p>
    <section v-else class="space-y-3">
      <article v-for="s in sources" :key="s.source_id" class="panel" data-test="source-card">
        <h2 class="heading">{{ s.name }}</h2>
        <div class="flex flex-wrap gap-2 mt-2">
          <span class="tag">{{ typeLabel(s.retrieval_method || s.source_type) }}</span>
          <span class="tag" :class="(s.manual_run_allowed || s.verification_allowed) ? 'text-valentina-accent' : 'text-amber-400'">{{ approvalLabel(s.approval_status) }}</span>
          <span class="hint break-all">{{ s.base_url }}</span>
        </div>
        <p class="hint mt-1">{{ s.publisher }}</p>
        <p v-if="s.verification_allowed" class="mt-2 text-sm text-valentina-accent">Разрешён только для проверки точного URL в рабочей цепочке.</p>
        <p v-else-if="!s.manual_run_allowed" class="hint mt-2">{{ s.manual_run_reason || 'Запуск не разрешён сервером' }}</p>
        <p v-else class="mt-2 text-sm text-valentina-accent">Разрешён для ручного поиска: <a href="#/valentina/research" class="underline">перейти к поиску</a>. Кандидаты требуют ручной проверки.</p>
        <p v-if="s.approval_reason" class="hint mt-2">Основание решения: {{ s.approval_reason }}</p>
        <div class="hint mt-2 flex flex-wrap gap-x-3 gap-y-1">
          <span v-if="s.terms_reviewed_at">Условия проверены: {{ s.terms_reviewed_at }}</span>
          <span>Не более одного активного ручного запуска на источник</span>
          <span v-if="s.rate_limits">Минимальный интервал: {{ s.rate_limits.minimum_interval_seconds }}с</span>
          <span v-if="s.rate_limits?.daily_request_limit != null">Лимит попыток в день (UTC): {{ s.rate_limits.daily_request_limit }}</span>
          <span v-if="s.rate_limits">Таймаут: {{ s.rate_limits.timeout_seconds }}с</span>
        </div>
        <div class="flex flex-wrap gap-2 mt-3">
          <button v-if="s.approval_status !== 'blocked' && !s.manual_run_allowed && !s.verification_allowed" type="button" class="btn primary" :disabled="busy" @click="openReview(s)">Проверить условия и разрешить</button>
          <button v-if="s.approval_status === 'approved'" type="button" class="btn" @click="pauseSource(s.source_id)" :disabled="busy">Пауза</button>
          <button type="button" class="btn" @click="testSource(s.source_id)" :disabled="busy || !s.manual_run_allowed">Проверить разрешение</button>
        </div>
        <form v-if="reviewID === s.source_id" @submit.prevent="submitReview" class="mt-4 space-y-3" data-test="review-form">
          <a v-if="safeURL(s.terms_url)" :href="safeURL(s.terms_url)" target="_blank" rel="noopener noreferrer" class="text-valentina-accent">Открыть условия ↗</a>
          <p v-else class="hint">Проверьте опубликованные условия доступа к этому источнику перед разрешением.</p>
          <label class="flex items-start gap-2"><input v-model="reviewed" type="checkbox" required data-test="review-confirm" /> Я проверил условия доступа и разрешаю ручное получение публичных объявлений.</label>
          <label class="field">Основание разрешения <input v-model.trim="reviewReason" required maxlength="500" data-test="review-reason" /></label>
          <button type="submit" class="btn primary" :disabled="busy || !reviewed || !reviewReason" data-test="review-save">Разрешить поиск</button>
          <button type="button" class="btn ml-2" @click="reviewID = null" :disabled="busy">Отмена</button>
        </form>
      </article>
    </section>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { apiFetch } from '../composables/useApi'

const root = '/api/v1/valentina/sources'
const loading = ref(false)
const busy = ref(false)
const error = ref(null)
const notice = ref(null)
const sources = ref([])
const readyCount = computed(() => sources.value.filter(s => s.manual_run_allowed === true).length)
const showForm = ref(false)
const reviewID = ref(null)
const reviewed = ref(false)
const reviewReason = ref('')
const emptyForm = () => ({ name: '', publisher: '', base_url: '', terms_url: '', source_type: 'rss', reviewed: false, reason: '' })
const starter = {
  name: 'Испания — открытые данные о государственных закупках',
  publisher: 'Plataforma de Contratación del Sector Público',
  base_url: 'https://contrataciondelsectorpublico.gob.es/sindicacion/sindicacion_643/licitacionesPerfilesContratanteCompleto3.atom',
  terms_url: 'https://www.hacienda.gob.es/es-ES/GobiernoAbierto/Datos%20Abiertos/Paginas/licitaciones_plataforma_contratacion.aspx',
  source_type: 'atom',
  reason: 'Открытые данные PLACSP; разрешение оператора после проверки условий.',
}
const catalog = [
  { id: 'starter-source', title: 'PLACSP — закупки Испании', description: 'Публикации национальной платформы. Объявления требуют проверки актуальности.', button: 'Использовать шаблон закупок Испании', profile: starter },
  { id: 'regional-source', title: 'PLACSP — региональные закупки', description: 'Региональные и муниципальные объявления.', button: 'Подключить региональные закупки', profile: { ...starter, name:'PLACSP — региональные и муниципальные тендеры', base_url:'https://contrataciondelsectorpublico.gob.es/sindicacion/sindicacion_1044/PlataformasAgregadasSinMenores.atom' } },
  { id: 'ted-source', title: 'TED — поиск тендеров ЕС', description: 'Официальный API без ключа. Фильтры открытых строительных объявлений, включая провинцию Валенсия.', button: 'Подключить TED', profile: {name:'TED — европейские строительные тендеры', publisher:'Tenders Electronic Daily (TED)', base_url:'https://api.ted.europa.eu/v3/notices/search', terms_url:'https://ted.europa.eu/en/simap/developers-corner-for-reusers', source_type:'ted_search', reason:'Документированный публичный API TED; разрешение после проверки условий.'} },
  { id: 'gdelt-source', title: 'GDELT — разведка новостей', description: 'ИИ подбирает запрос к международному индексу новостей и ищет ранние сигналы спроса; не подтверждённые заявки.', button: 'Подключить GDELT', profile:{name:'GDELT — публичные новости и сигналы проектов',publisher:'The GDELT Project (https://www.gdeltproject.org/)',base_url:'https://api.gdeltproject.org/api/v2/doc/doc',terms_url:'https://www.gdeltproject.org/about.html',source_type:'gdelt_search',reason:'Открытые данные GDELT с атрибуцией; разрешение после проверки условий.'} },
  { id: 'freeserp-source', title: 'FreeSerp — поиск по интернету', description: 'Публичный веб-индекс без ключа. ИИ подбирает запрос; результаты требуют проверки первоисточника.', button: 'Подключить FreeSerp', profile:{name:'FreeSerp — веб-поиск',publisher:'FreeSerp',base_url:'https://freeserp.ai/api.php',terms_url:'https://freeserp.ai/docs.php',source_type:'freeserp_search',reason:'Публичный API для агентов; ограниченные запросы с атрибуцией.'} },
  { id: 'brave-source', title: 'Brave — поиск по интернету', description: 'ИИ сам выбирает поисковый запрос, включая поиск по площадкам и объявлениям. Требуется отдельный API-ключ.', button:'Подключить Brave', profile:{name:'Brave Search — открытый веб-поиск',publisher:'Brave Search',base_url:'https://api.search.brave.com/res/v1/web/search',terms_url:'https://brave.com/search/api/',source_type:'brave_search',reason:'Разрешённый поисковый API; условия аккаунта проверены оператором.'} },
]
const typeLabel = type => ({ted_search:'TED API',gdelt_search:'GDELT News',brave_search:'Brave Web Search',freeserp_search:'FreeSerp Web Search',rss:'RSS',atom:'Atom',publisher_page:'Точный первоисточник'}[type] || type)
const isSearch = type => ['ted_search','gdelt_search','brave_search','freeserp_search'].includes(type)
const showBraveKey = ref(false)
const braveKey = ref('')
const saveBraveKey = async () => {
  if (busy.value || !braveKey.value) return
  busy.value = true; error.value = null
  try {
    await apiFetch('/api/v1/secrets/brave',{method:'PUT',headers:{'Content-Type':'application/json'},body:JSON.stringify({value:braveKey.value})})
    braveKey.value='';showBraveKey.value=false
    await load()
    notice.value='Ключ Brave сохранён. Зарегистрируйте и разрешите источник Brave Search.'
  } catch {error.value='Не удалось сохранить ключ Brave. Проверьте конфигурацию.'}
  finally {braveKey.value='';busy.value=false}
}
const form = ref(emptyForm())
const openForm = (preset = false) => {
  const profile = catalog.find(entry=>entry.id===preset)?.profile || (preset===true?starter:{})
  form.value = { ...emptyForm(), ...profile }
  error.value = null
  notice.value = null
  showForm.value = true
}
const safeURL = value => {
  try {
    const u = new URL(value)
    return u.protocol === 'https:' && !u.username && !u.password ? u.href : ''
  } catch { return '' }
}
const approvalLabel = status => ({ approved: 'Утверждён', pending_review: 'На проверке', paused: 'Приостановлен', blocked: 'Заблокирован' }[status] || status)
const post = (url, body) => apiFetch(url, { method: 'POST', headers: { 'Content-Type': 'application/json' }, ...(body ? { body: JSON.stringify(body) } : {}) })
const sourcePath = id => root + '/' + encodeURIComponent(id)

const load = async () => {
  loading.value = true
  error.value = null
  try {
    const res = await apiFetch(root)
    sources.value = res.sources || []
    return true
  } catch {
    error.value = 'Не удалось загрузить источники'
    return false
  } finally { loading.value = false }
}
const approve = (id, reason) => post(sourcePath(id) + '/approve', {
  approval_status: 'approved', approval_reason: reason.trim(), terms_reviewed_at: new Date().toISOString(),
})
const createSource = async () => {
  if (busy.value) return
  const f = { ...form.value }
  if (!f.name || !f.publisher || !safeURL(f.base_url) || !safeURL(f.terms_url) || (f.reviewed && !f.reason)) {
    error.value = 'Заполните название, издателя, HTTPS-адреса и основание разрешения.'
    return
  }
  if (sources.value.some(s => s.base_url === f.base_url && s.retrieval_method === f.source_type)) {
    error.value = 'Этот адрес уже есть в реестре. Проверьте существующий источник ниже.'
    return
  }
  busy.value = true
  error.value = null
  notice.value = null
  let created = false
  try {
    const result = await post(root, {
      name: f.name, publisher: f.publisher, base_url: f.base_url, terms_url: f.terms_url,
      source_type: isSearch(f.source_type) ? 'official_api' : f.source_type==='publisher_page' ? 'html' : f.source_type, retrieval_method: f.source_type, approval_status: 'pending_review',
      rate_limits: { minimum_interval_seconds: 900, max_parallel_requests: 1, daily_request_limit: 4, timeout_seconds: 30, max_response_bytes: isSearch(f.source_type) ? 8388608 : 16777216 },
    })
    if (!result?.source_id) throw new Error('Missing source ID')
    created = true
    showForm.value = false
    form.value = emptyForm()
    if (f.reviewed) {
      await approve(result.source_id, f.reason)
      if (await load()) notice.value = sources.value.some(s => s.source_id === result.source_id && s.manual_run_allowed) ?
        'Источник добавлен и разрешён. Можно перейти к поиску.' : 'Источник добавлен, но запуск пока недоступен. Проверьте причину в карточке.'
    } else {
      if (await load()) notice.value = 'Источник добавлен. Проверьте условия и разрешите поиск в карточке.'
    }
  } catch {
    if (created) {
      await load()
      error.value = 'Источник сохранён, но разрешение не удалось. Повторите проверку условий в карточке.'
    } else {
      error.value = 'Не удалось добавить источник. Проверьте публичные HTTPS-адреса (без паролей и токенов), формат и название.'
    }
  } finally { busy.value = false }
}
const openReview = s => {
  reviewID.value = s.source_id
  reviewed.value = false
  reviewReason.value = ''
  notice.value = null
  error.value = null
}
const submitReview = async () => {
  if (busy.value || !reviewID.value || !reviewed.value || !reviewReason.value.trim()) return
  const id = reviewID.value
  busy.value = true
  error.value = null
  try {
    await approve(id, reviewReason.value)
    reviewID.value = null
    if (await load()) notice.value = sources.value.some(s => s.source_id === id && s.manual_run_allowed) ?
      'Источник разрешён. Можно перейти к поиску.' : 'Разрешение записано, но запуск недоступен. Проверьте причину в карточке.'
  } catch { error.value = 'Не удалось утвердить источник. Проверьте условия и статус.' }
  finally { busy.value = false }
}
const pauseSource = async id => {
  if (busy.value) return
  busy.value = true
  error.value = null
  notice.value = null
  try {
    await post(sourcePath(id) + '/pause', { approval_status: 'paused', approval_reason: 'Приостановлено оператором VALENTINA' })
    if (await load()) notice.value = 'Источник приостановлен.'
  } catch { error.value = 'Не удалось приостановить источник' }
  finally { busy.value = false }
}
const testSource = async id => {
  if (busy.value) return
  busy.value = true
  error.value = null
  notice.value = null
  try {
    await post(sourcePath(id) + '/test')
    notice.value = 'Разрешение на ручной поиск проверено. Доступность ленты проверяется при фактическом запуске.'
  } catch { error.value = 'Источник не прошёл проверку разрешения' }
  finally { busy.value = false }
}
onMounted(async()=>{
  await load()
  const requested=new URLSearchParams(window.location.hash.split('?')[1]||'').get('publisher_url')
  if(requested && safeURL(requested)){
    const existing=sources.value.find(s=>s.base_url===requested&&s.retrieval_method==='publisher_page')
    if(existing){if(!existing.verification_allowed && existing.approval_status!=='blocked')openReview(existing)}
    else{openForm();form.value.source_type='publisher_page';form.value.base_url=requested;form.value.publisher=new URL(requested).hostname;form.value.name='Проверка — '+form.value.publisher}
  }
})
</script>

<style scoped>
.valentina-page { padding: 24px; max-width: 1000px; margin: 0 auto; height: 100%; overflow-y: auto; }
.panel { padding: 16px; border: 1px solid var(--valentina-border); border-radius: 10px; background: var(--valentina-surface); }
.heading { font-size: 16px; font-weight: 600; color: var(--valentina-text); }
.hint { color: var(--valentina-muted); font-size: 12px; }
.field { display: flex; flex-direction: column; gap: 5px; font-size: 13px; }
.field input, .field select { border: 1px solid var(--valentina-border); border-radius: 6px; background: var(--valentina-bg); color: var(--valentina-text); padding: 9px; width: 100%; }
.btn { display: inline-flex; align-items: center; padding: 8px 12px; border: 1px solid var(--valentina-border); border-radius: 7px; color: var(--valentina-text); background: var(--valentina-bg); font-size: 13px; }
.btn:hover:not(:disabled) { border-color: var(--valentina-accent); }
.btn:disabled { opacity: .5; cursor: not-allowed; }
.primary { background: #10b981; color: #061712; border-color:#10b981; font-size:14px; font-weight:700; padding:10px 16px; }
.catalog-grid {display:grid;grid-template-columns:repeat(auto-fit,minmax(230px,1fr));gap:10px;}
.catalog-item {display:flex;flex-direction:column;align-items:flex-start;gap:8px;padding:12px;border:1px solid var(--valentina-border);border-radius:8px;}
.catalog-item button {margin-top:auto;}
.catalog-item strong {color:var(--valentina-text);}

.tag { border-radius: 5px; border: 1px solid var(--valentina-border); padding: 2px 6px; font-size: 11px; }
</style>
