<template>
  <main class="ops-page">
    <header class="ops-head"><div><a class="ops-link" href="#/valentina/research">← Поиск заказов</a><h1>Рабочая цепочка заказов</h1><p>От поискового наблюдения до обоснованного решения оператора. Использует выбранных рабочих агентов и существующую CRM.</p></div><a class="ops-button" href="#/agents/workbench">Настроить агентов</a></header>
    <div class="ops-stage">
      <div><small>01 · Разведка</small><strong>Найти</strong><small>Разрешённые индексы</small></div>
      <div><small>02 · Источник</small><strong>Получить оригинал</strong><small>Только точный разрешённый URL</small></div>
      <div><small>03 · Аудит</small><strong>Проверить факты</strong><small>Наблюдения и пробелы</small></div>
      <div><small>04 · Оценка</small><strong>Оценить</strong><small>Рекомендация, не решение</small></div>
      <div><small>05 · CRM</small><strong>Ручная проверка</strong><small>Статус не меняется автоматически</small></div>
    </div>
    <p v-if="error" class="ops-error" role="alert">{{ error }}</p><p v-if="notice" class="ops-notice" role="status">{{ notice }}</p>
    <section class="ops-panel">
      <h2>Запустить рабочий процесс</h2>
      <form @submit.prevent="runPipeline">
        <fieldset :disabled="busy||loading">
          <legend>Режим</legend>
          <div class="ops-actions"><label class="ops-check"><input type="radio" v-model="mode" value="discovery" /> Найти новые заказы</label><label class="ops-check"><input type="radio" v-model="mode" value="candidate" /> Проверить сохранённый заказ</label></div>
          <div class="ops-grid">
            <label v-if="mode==='discovery'" class="ops-field">Разведчик<select v-model="form.scout" data-test="pipeline-scout" required><option value="">Выберите</option><option v-for="a in roleAgents('scout')" :key="a.name" :value="a.name">{{ a.label }} · {{ a.model }}</option></select></label>
            <label class="ops-field">Аудитор<select v-model="form.auditor" data-test="pipeline-auditor" required><option value="">Выберите</option><option v-for="a in roleAgents('auditor')" :key="a.name" :value="a.name">{{ a.label }} · {{ a.model }}</option></select></label>
            <label class="ops-field">Оценщик<select v-model="form.assessor" data-test="pipeline-assessor" required><option value="">Выберите</option><option v-for="a in roleAgents('assessor')" :key="a.name" :value="a.name">{{ a.label }} · {{ a.model }}</option></select></label>
          </div>
          <p v-if="!roleAgents('auditor').length||!roleAgents('assessor').length||(mode==='discovery'&&!roleAgents('scout').length)" class="ops-warn">Создайте недостающих рабочих агентов в <a class="ops-link" href="#/agents/workbench">конструкторе</a>.</p>
          <template v-if="mode==='discovery'">
            <legend>Выбранные источники (до 3)</legend>
            <label class="ops-check" v-for="s in sources" :key="s.source_id"><input type="checkbox" v-model="form.source_ids" :value="s.source_id" /> {{ s.name }}</label>
            <p v-if="!sources.length" class="ops-warn">Нет разрешённых ИИ-индексов. <a href="#/valentina/sources" class="ops-link">Настроить источники</a>.</p>
            <label class="ops-field">Сколько новых кандидатов передать аудитору и оценщику<select v-model.number="form.limit" data-test="pipeline-limit"><option :value="1">1</option><option :value="2">2</option><option :value="3">3</option></select><small>Все новые находки сохраняются; обработка по цепочке ограничена выбранным числом.</small></label>
          </template>
          <template v-else>
            <label class="ops-field">Сохранённое наблюдение<select v-model="form.opportunity_id" data-test="pipeline-candidate" required><option value="">Выберите</option><option v-for="o in opportunities" :key="o.opportunity_id" :value="o.opportunity_id">{{ o.title }}</option></select></label>
            <button v-if="moreOrders" class="ops-button" type="button" :disabled="loadingOrders" @click="loadOrders(true)">Загрузить ещё</button>
          </template>
          <div class="ops-grid">
            <label class="ops-field">Критерии работ<input v-model.trim="form.services" maxlength="200" required /></label>
            <label class="ops-field">География<select v-model="form.region"><option value="valencia">Провинция Валенсия</option><option value="comunitat">Валенсийское сообщество</option><option value="spain">Испания</option></select></label>
          </div>
          <p class="ops-muted">Если первоисточник не разрешён, он не открывается. Аудит и оценка выполняются по сохранённым данным с явной пометкой, что оригинал не получен. Никаких заявок от вашего имени, автоматической квалификации или доступа к частным входящим обращениям.</p>
          <label class="ops-check"><input type="checkbox" v-model="form.confirm" data-test="pipeline-confirm" required /> Разрешаю вручную запустить выбранных агентов и передать указанную публичную информацию настроенным моделям.</label>
          <button type="submit" class="ops-primary" data-test="pipeline-run" :disabled="!canRun">Выполнить цепочку</button>
        </fieldset>
        <div v-if="busy" class="ops-actions" role="status">Рабочая цепочка выполняется. Этапы сохраняются в журнале. <button class="ops-button" type="button" @click="controller?.abort()">Прервать</button><button class="ops-button" type="button" @click="loadRuns()">Обновить этапы</button></div>
      </form>
    </section>
    <section class="ops-panel">
      <div class="ops-row"><h2>История рабочих цепочек</h2><button class="ops-button" type="button" :disabled="loadingRuns" @click="loadRuns()">Обновить</button></div>
      <p v-if="historyError" class="ops-error">{{ historyError }}</p>
      <p v-else-if="!runs.length" class="ops-muted">Запусков пока нет.</p>
      <article v-for="r in runs" :key="r.run_id" class="ops-item" data-test="pipeline-history">
        <div class="ops-row"><h3>{{ new Date(r.started_at).toLocaleString('ru-RU') }} · {{ r.services }}</h3><span class="ops-tag" :class="r.status==='completed'?'ops-ok':'ops-warn'">{{ label(r.status) }}</span></div>
        <p class="ops-muted">Разведка: {{ label(r.discovery_status) }} · новых кандидатов: {{ r.discovered_count }} · обработано в цепочке: {{ r.items?.length||0 }}</p>
        <p v-if="r.research_run_id" class="ops-muted">Исследование {{ r.research_run_id }} · <a class="ops-link" href="#/valentina/research">История поиска</a></p>
        <details v-if="r.note"><summary>Сведения запуска</summary><pre>{{ r.note }}</pre></details>
        <article v-for="item in r.items" :key="item.opportunity_id" class="ops-item">
          <h3>{{ item.title }}</h3>
          <div class="ops-stage"><div>Первоисточник<strong>{{ label(item.original_status) }}</strong></div><div>Аудит<strong>{{ label(item.audit_status) }}</strong></div><div>Оценка<strong>{{ label(item.assessment_status) }}</strong></div></div>
          <p v-if="item.original_status!=='retrieved'" class="ops-warn">Оригинал не получен в этом запуске. Результаты анализа не подтверждают заказ.</p>
          <p v-else class="ops-muted">Получено наблюдение {{ item.original_evidence_id }}. Актуальность и реальный спрос требуют проверки.</p>
          <div class="ops-actions">
            <a v-if="safeURL(item.original_url)" :href="safeURL(item.original_url)" target="_blank" rel="noopener noreferrer" class="ops-link">Открыть оригинал ↗</a>
            <a v-if="item.original_status==='blocked'&&safeURL(item.original_url)" class="ops-button" :href="'#/valentina/sources?publisher_url='+encodeURIComponent(item.original_url)">Настроить разрешение URL</a>
            <a class="ops-button" :href="'#/valentina/opportunities/'+encodeURIComponent(item.opportunity_id)">Карточка заказа →</a>
            <button type="button" class="ops-button" :disabled="busy" @click="chooseCandidate(item.opportunity_id)">Повторить анализ</button>
          </div>
          <details v-if="item.audit_result"><summary>Результат аудитора · {{ r.auditor_model }}</summary><pre>{{ item.audit_result }}</pre></details>
          <details v-if="item.assessment_result"><summary>Результат оценщика · {{ r.assessor_model }}</summary><pre>{{ item.assessment_result }}</pre></details>
        </article>
      </article>
      <button v-if="moreRuns" class="ops-button" type="button" :disabled="loadingRuns" @click="loadRuns(true)">Загрузить ещё</button>
    </section>
    <section class="ops-panel"><h2>Инструменты</h2><p class="ops-muted">Рабочие этапы используют существующие профили и модельный движок VALENTINA; исходный HTML/текст загружается только разрешённым серверным адаптером. UFO² пока не подключён, как и фоновые расписания. Результаты сохраняются локально.</p></section>
  </main>
</template>
<script setup>
import { ref,computed,onMounted,onBeforeUnmount } from 'vue'
import { useRoute } from 'vue-router'
import { apiFetch } from '../composables/useApi'
const route=useRoute(),base='/api/v1/valentina/pipeline-runs'
const mode=ref('discovery'),form=ref({scout:'',auditor:'',assessor:'',source_ids:[],opportunity_id:'',services:'reformas, rehabilitación, albañilería, pintura, instalaciones y pequeñas obras',region:'valencia',limit:1,confirm:false})
const agents=ref([]),sources=ref([]),opportunities=ref([]),orderOffset=ref(0),moreOrders=ref(false),loadingOrders=ref(false)
const runs=ref([]),runOffset=ref(0),moreRuns=ref(false),loadingRuns=ref(false),historyError=ref('')
const loading=ref(false),busy=ref(false),error=ref(''),notice=ref(''),controller=ref(null)
const roleAgents=role=>agents.value.filter(a=>a.role===role&&a.ready)
const canRun=computed(()=>!busy.value&&!loading.value&&form.value.confirm&&form.value.services&&form.value.auditor&&form.value.assessor&&(mode.value==='candidate'?Boolean(form.value.opportunity_id):Boolean(form.value.scout&&form.value.source_ids.length&&form.value.source_ids.length<=3)))
const label=s=>({pending:'Ожидает',running:'Выполняется',completed:'Завершено',failed:'Ошибка',partial:'Частично выполнено',interrupted:'Прервано',retrieved:'Получен',blocked:'Нет разрешения / лимит',skipped:'Пропущено'}[s]||s)
const safeURL=s=>{try{const u=new URL(s);return u.protocol==='https:'&&!u.username&&!u.password?u.href:''}catch{return ''}}
const publicCandidate=o=>!o.company_id&&o.source_evidence_ids?.length&&['unverified_search_hit','unverified_news_signal','unverified_ted_notice','unverified_feed_notice'].includes(o.opportunity_type)
async function loadOrders(append=false){
 if(loadingOrders.value)return
 loadingOrders.value=true
 try{const offset=append?orderOffset.value:0;const r=await apiFetch('/api/v1/valentina/opportunities?limit=50&offset='+offset);const current=append?opportunities.value:opportunities.value.filter(o=>o.opportunity_id===form.value.opportunity_id);opportunities.value=[...new Map([...current,...(r.opportunities||[]).filter(publicCandidate)].map(o=>[o.opportunity_id,o])).values()];orderOffset.value=offset+50;moreOrders.value=Boolean(r.has_more)}
 catch{error.value='Не удалось загрузить найденные заказы.'}finally{loadingOrders.value=false}
}
async function chooseCandidate(id){
 mode.value='candidate';form.value.confirm=false
 try{if(!opportunities.value.some(o=>o.opportunity_id===id)){const o=await apiFetch('/api/v1/valentina/opportunities/'+encodeURIComponent(id));if(!publicCandidate(o))throw Error();opportunities.value.unshift(o)}
 form.value.opportunity_id=id
 }catch{error.value='Выбранное наблюдение недоступно.'}
}
async function loadRuns(append=false){
 if(loadingRuns.value)return
 loadingRuns.value=true;historyError.value=''
 try{const offset=append?runOffset.value:0;const r=await apiFetch(base+'?limit=10&offset='+offset);runs.value=append?[...runs.value,...(r.runs||[])]:r.runs||[];runOffset.value=offset+10;moreRuns.value=Boolean(r.has_more)}
 catch{historyError.value='Не удалось загрузить историю рабочих цепочек.'}finally{loadingRuns.value=false}
}
async function loadConfig(){
 loading.value=true
 try{const [a,s]=await Promise.all([apiFetch('/api/v1/valentina/business-agents'),apiFetch('/api/v1/valentina/sources')]);agents.value=a.agents||[];sources.value=(s.sources||[]).filter(x=>x.manual_run_allowed&&['freeserp_search','brave_search','gdelt_search'].includes(x.retrieval_method));for(const role of ['scout','auditor','assessor'])form.value[role]=roleAgents(role)[0]?.name||'';form.value.source_ids=sources.value.slice(0,1).map(x=>x.source_id)}
 catch{error.value='Не удалось получить настройки агентов и источников.'}finally{loading.value=false}
}
async function runPipeline(){
 if(!canRun.value)return
 busy.value=true;error.value='';notice.value='';controller.value=new AbortController()
 const b={auditor:form.value.auditor,assessor:form.value.assessor,services:form.value.services,region:form.value.region,limit:form.value.limit,confirm:true,...(mode.value==='candidate'?{opportunity_id:form.value.opportunity_id}:{scout:form.value.scout,source_ids:form.value.source_ids})}
 try{const r=await apiFetch(base,{method:'POST',signal:controller.value.signal,headers:{'Content-Type':'application/json'},body:JSON.stringify(b)});notice.value='Рабочая цепочка: '+label(r.run.status)+'. Результаты в журнале.';form.value.confirm=false;await loadRuns();await loadOrders()}
 catch(e){error.value=controller.value?.signal.aborted?'Запрос прерван. Обновите журнал для сохранённых этапов.':({'another business agent task is running':'Уже выполняется другая задача.','approved AI index required':'Выбранный индекс недоступен.','public candidate with evidence required':'Нужен публичный кандидат с доказательствами.'}[e?.message]||'Цепочку не удалось запустить. Проверьте настройки.');await loadRuns()}
 finally{busy.value=false;controller.value=null}
}
onMounted(async()=>{await Promise.all([loadConfig(),loadRuns(),loadOrders()]);if(typeof route?.query?.opportunity==='string')await chooseCandidate(route.query.opportunity)})
onBeforeUnmount(()=>controller.value?.abort())
</script>
<style scoped src="./operations.css"></style>
