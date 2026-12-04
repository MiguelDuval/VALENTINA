<template>
  <div class="valentina-page">
    <div class="valentina-page-header">
      <h1 class="valentina-page-title">Компании</h1>
      <p class="valentina-page-subtitle">Организации, издатели и клиенты, связанные с возможностями и заявками</p>
    </div>
    <div class="company-toolbar">
      <button class="company-primary" type="button" data-test="add-company" @click="openForm" :disabled="saving || showForm">Добавить компанию</button>
      <button class="company-button" type="button" @click="load" :disabled="loading || saving">Обновить</button>
      <label class="company-search">Поиск по компаниям<input v-model.trim="search" placeholder="Название, домен, город" /></label>
      <span class="company-muted">{{ filteredCompanies.length }} из {{ companies.length }}</span>
    </div>
    <p v-if="notice" role="status" class="company-notice">{{ notice }}</p>
    <section v-if="showForm" class="company-form-panel">
      <h2>Новая компания</h2>
      <p class="company-muted">Организация для CRM. Её можно выбрать при создании проекта или входящей заявки. Данные не отправляются наружу.</p>
      <form class="company-form" @submit.prevent="saveCompany">
        <label>Название компании *<input v-model.trim="form.name" data-test="company-name" required maxlength="200" /></label>
        <label>Сайт<input v-model.trim="form.website" data-test="company-website" type="url" maxlength="2048" placeholder="https://example.com" /></label>
        <label>Город / муниципалитет<input v-model.trim="form.municipality" data-test="company-city" maxlength="150" /></label>
        <label>Провинция<input v-model.trim="form.province" data-test="company-province" maxlength="150" /></label>
        <label>Страна (код ISO)<input v-model.trim="form.country_code" maxlength="2" placeholder="ES" pattern="[A-Za-z]{2}" /></label>
        <label>Виды деятельности (через запятую)<input v-model.trim="form.tags" data-test="company-tags" maxlength="800" placeholder="Ремонт, строительство" /></label>
        <label class="company-wide">Заметки<textarea v-model.trim="form.notes" data-test="company-notes" maxlength="4000" rows="3" /></label>
        <p v-if="formError" role="alert" class="valentina-error company-wide">{{ formError }}</p>
        <div class="company-actions company-wide">
          <button class="company-primary" type="submit" data-test="save-company" :disabled="saving || !form.name.trim()">{{ saving ? 'Сохранение…' : 'Сохранить компанию' }}</button>
          <button class="company-button" type="button" :disabled="saving" @click="closeForm">Отмена</button>
        </div>
      </form>
    </section>
    <div class="valentina-companies-content">
      <div v-if="error" class="valentina-error" role="alert">{{ error }} <button type="button" @click="load">Повторить</button></div>
      <div v-else-if="loading" class="valentina-loading">Загрузка...</div>
      <div v-else-if="companies.length === 0" class="valentina-empty">Нет компаний. Нажмите «Добавить компанию», чтобы создать первую запись.</div>
      <div v-else-if="filteredCompanies.length === 0" class="valentina-empty">Нет компаний, соответствующих поиску.</div>
      <div v-else class="valentina-list">
        <div v-for="c in filteredCompanies" :key="c.company_id" class="valentina-company-card">
          <div class="valentina-card-title">{{ c.name }}</div>
          <div class="valentina-card-meta">
            <span class="valentina-badge">{{ c.domain || '—' }}</span>
            <span class="valentina-cell-location">{{ [c.location?.municipality, c.location?.province, c.location?.country_code].filter(Boolean).join(', ') || '—' }}</span>
            <a v-if="safeWebsite(c.website)" :href="safeWebsite(c.website)" target="_blank" rel="noopener noreferrer">Открыть сайт ↗</a>
          </div>
          <p v-if="c.notes" class="company-notes">{{ c.notes }}</p>
          <div class="valentina-card-industries">
            <span v-for="(t, i) in c.industry_tags" :key="i" class="valentina-tag">{{ t }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, nextTick } from 'vue'
import { apiFetch } from '../composables/useApi'

const loading = ref(false)
const error = ref(null)
const companies = ref([])
const search = ref('')
const notice = ref('')
const showForm = ref(false)
const saving = ref(false)
const formError = ref('')
const emptyForm = () => ({ name:'', website:'', municipality:'', province:'', country_code:'', tags:'', notes:'' })
const form = ref(emptyForm())
const filteredCompanies = computed(() => {
  const q = search.value.toLocaleLowerCase()
  return companies.value.filter(c => !q || [c.name, c.domain, c.location?.municipality, c.location?.province, ...(c.industry_tags || [])].some(v => String(v || '').toLocaleLowerCase().includes(q)))
})
const safeWebsite = value => {
  try {
    const u = new URL(value)
    return ['https:', 'http:'].includes(u.protocol) && !u.username && !u.password ? u.href : ''
  } catch { return '' }
}
const openForm = async () => {
  form.value = emptyForm(); formError.value = ''; notice.value = ''; showForm.value = true
  await nextTick()
  document.querySelector('[data-test="company-name"]')?.focus()
}
const closeForm = () => { showForm.value = false; formError.value = ''; form.value = emptyForm() }
const saveCompany = async () => {
  if (saving.value || !form.value.name.trim()) return
  const f = form.value
  if (f.website && !safeWebsite(f.website)) { formError.value = 'Укажите корректный адрес сайта HTTP/HTTPS.'; return }
  saving.value = true; formError.value = ''
  try {
    const payload = {
      name:f.name.trim(), ...(f.website ? {website:f.website} : {}),
      location:{...(f.municipality ? {municipality:f.municipality}:{}), ...(f.province ? {province:f.province}:{}), ...(f.country_code ? {country_code:f.country_code.toUpperCase()}:{})},
      industry_tags:[...new Set(f.tags.split(',').map(t=>t.trim()).filter(Boolean))],
      ...(f.notes ? {notes:f.notes}:{}),
    }
    const created = await apiFetch('/api/v1/valentina/companies', {method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify(payload)})
    if (!created?.company_id) throw new Error('company not saved')
    closeForm(); search.value = ''; notice.value = 'Компания добавлена: ' + created.name
    await load()
  } catch (e) {
    formError.value = e?.message === 'company already exists' ? 'Компания с таким названием уже существует. Найдите её в реестре.' : 'Не удалось сохранить компанию: ' + (e?.message || 'ошибка сервера')
  } finally { saving.value = false }
}

const load = async () => {
  loading.value = true
  error.value = null
  try {
    const res = await apiFetch('/api/v1/valentina/companies')
    companies.value = res.companies || []
  } catch (e) {
    error.value = 'Не удалось загрузить компании'
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.valentina-page { width: 100%; height: 100%; min-height: 0; overflow-y: auto; overflow-x: hidden; box-sizing: border-box; overflow-wrap: anywhere;  padding: 24px; max-width: 1000px; margin: 0 auto; }
.company-toolbar { display:flex; flex-wrap:wrap; align-items:center; gap:10px; margin-bottom:16px; }
.company-primary,.company-button { padding:9px 14px; border:1px solid var(--valentina-border); border-radius:7px; cursor:pointer; font-size:14px; }
.company-primary { background:#10b981; border-color:#10b981; color:#061712; font-weight:700; }
.company-button { background:var(--valentina-surface); color:var(--valentina-text); }
.company-primary:disabled,.company-button:disabled { opacity:.5; cursor:not-allowed; }
.company-search { display:flex; align-items:center; gap:8px; flex-wrap:wrap; font-size:13px; color:var(--valentina-muted); }
.company-search input,.company-form input,.company-form textarea { padding:9px; border:1px solid var(--valentina-border); border-radius:6px; background:var(--valentina-bg); color:var(--valentina-text); min-width:0; width:100%; box-sizing:border-box; }
.company-search input {width: min(230px, 100%);}
.company-form-panel { border:1px solid var(--valentina-border); border-radius:9px; padding:16px; margin-bottom:20px; background:var(--valentina-surface); }
.company-form-panel h2 { font-size:18px; font-weight:600; margin-bottom:6px; }
.company-form { display:grid; grid-template-columns:repeat(auto-fit,minmax(min(240px,100%),1fr)); gap:12px; margin-top:14px; }
.company-form label { display:flex; flex-direction:column; gap:5px; font-size:13px; color:var(--valentina-text); }
.company-wide { grid-column:1 / -1; }
.company-actions { display:flex; flex-wrap:wrap; gap:10px; }
.company-muted,.company-notes { color:var(--valentina-muted); font-size:13px; }
.company-notice { padding:10px; margin:0 0 12px; border:1px solid #10b981; border-radius:6px; color:var(--valentina-text); }
.valentina-company-card a { color:var(--valentina-blue); text-decoration:underline; font-size:13px; }
.valentina-page-header { margin-bottom: 24px; }
.valentina-page-title { font-size: 24px; font-weight: 600; margin: 0 0 8px 0; color: var(--valentina-text); }
.valentina-page-subtitle { font-size: 14px; color: var(--valentina-muted); margin: 0; }
.valentina-companies-content { display: flex; flex-direction: column; gap: 16px; }
.valentina-loading { display: flex; align-items: center; justify-content: center; padding: 48px; color: var(--valentina-muted); }
.valentina-empty { display: flex; align-items: center; justify-content: center; padding: 48px; color: var(--valentina-muted); }
.valentina-list { display: flex; flex-direction: column; gap: 12px; }
.valentina-company-card {
  padding: 16px;
  border: 1px solid var(--valentina-border);
  border-radius: 8px;
  background: var(--valentina-surface);
}
.valentina-card-title { font-size: 16px; font-weight: 600; margin: 0 0 8px 0; color: var(--valentina-text); }
.valentina-card-meta { display: flex; gap: 8px; margin-bottom: 8px; flex-wrap: wrap; }
.valentina-card-industries { display: flex; gap: 6px; flex-wrap: wrap; }
.valentina-error { padding: 16px; color: var(--valentina-red); background: rgba(255,126,136,0.1); border-radius: 6px; margin-bottom: 16px; }
.valentina-tag {
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 4px;
  background: var(--valentina-raised);
  color: var(--valentina-text);
}
.valentina-cell-municipality { font-size: 13px; color: var(--valentina-muted); }
</style>
