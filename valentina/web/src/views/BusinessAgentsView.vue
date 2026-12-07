<template>
  <main class="agent-workbench">
    <header class="agent-head">
      <div>
        <RouterLink class="agent-link" to="/ai">← ИИ и автоматизация</RouterLink>
        <h1>Рабочие агенты</h1>
        <p>Создавайте специализированных помощников, назначайте задания и проверяйте результаты.</p>
        <RouterLink class="agent-link" to="/valentina/research/pipeline">Запустить цепочку разведки, аудита и оценки →</RouterLink>
      </div>
      <button class="primary" data-test="create-agent" type="button" @click="openCreate()" :disabled="busy || loading || creating">+ Создать агента</button>
    </header>
    <div v-if="error" class="error" role="alert">{{ error }}</div>
    <p v-if="notice" class="notice" role="status">{{ notice }}</p>
    <section class="agent-summary">
      <div><small>Рабочие агенты</small><strong>{{ agents.length }}</strong></div>
      <div><small>Основная модель</small><strong class="model">{{ defaults.default_model || 'Не настроена' }}</strong><RouterLink class="agent-link" to="/models">Настроить модели</RouterLink></div>
      <div><small>Режим выполнения</small><strong class="model">Ручной, ограниченный</strong><small>Без внешних действий</small></div>
    </section>
    <section v-if="creating" class="panel">
      <h2>Конструктор агента</h2>
      <p class="muted">Выберите назначение. Агент будет сохранён в общем реестре VALENTINA; ничего не запустится автоматически.</p>
      <form class="editor" @submit.prevent="saveAgent">
        <fieldset :disabled="busy">
          <legend>Роль</legend>
          <div class="role-grid">
            <label v-for="role in roles" :key="role.key" :class="['role-card',{'chosen':form.role===role.key}]">
              <input type="radio" name="agent-role" :value="role.key" v-model="form.role" @change="applyRole" />
              <div><strong>{{ role.title }}</strong><small>{{ role.description }}</small></div>
            </label>
          </div>
          <div class="form-grid">
            <label>Имя (латиница, цифры, дефис)<input v-model.trim="form.label" data-test="agent-label" required maxlength="40" pattern="[A-Za-z0-9][A-Za-z0-9_-]{0,39}" placeholder="Valencia-Scout" /></label>
            <label>Модель текущего провайдера<input v-model.trim="form.model" data-test="agent-model" maxlength="240" :placeholder="defaults.default_model || 'Идентификатор модели'" /><small>Пустое поле — модель из настроек при создании. Другие провайдеры доступны в расширенном редакторе.</small></label>
            <label class="wide">Задача и правила агента<textarea v-model="form.instructions" data-test="agent-instructions" rows="5" maxlength="4000" :required="form.role==='custom'" placeholder="Что именно должен делать агент" /></label>
          </div>
          <p class="muted">Мастер создаёт профиль без локальных инструментов, внешних подключений, памяти и расписания. В рабочем режиме используются только фиксированные возможности выбранной роли.</p>
          <div class="actions"><button type="submit" class="primary" data-test="save-agent" :disabled="busy || !form.label || !form.instructions.trim()">Сохранить агента</button><button type="button" class="secondary" @click="creating=false">Отмена</button></div>
        </fieldset>
      </form>
    </section>
    <section v-else-if="!agents.length && !loading" class="panel empty">
      <h2>Создайте первого рабочего агента</h2>
      <p>Начните с разведчика или оценщика. Обычные агенты из старого реестра остаются доступны в расширенном редакторе.</p>
      <div class="role-grid">
        <button v-for="role in roles" :key="role.key" class="role-card preset" type="button" @click="openCreate(role.key)"><strong>{{ role.title }}</strong><small>{{ role.description }}</small></button>
      </div>
    </section>
    <section v-if="agents.length" class="agent-grid">
      <article v-for="agent in agents" :key="agent.name" class="panel agent-card" :data-test="'agent-card-'+agent.role">
        <div class="agent-card-top"><span class="role-label">{{ agent.role_title }}</span><span class="muted">{{ agent.ready ? 'Настроен' : 'Нет модели' }}</span></div>
        <h2>{{ agent.label }}</h2>
        <p class="model">{{ agent.model }}</p>
        <details><summary>Задача агента</summary><p class="prompt">{{ agent.instructions }}</p></details>
        <div class="actions">
          <RouterLink v-if="agent.role==='scout'" class="primary" :to="{path:'/valentina/research',query:{agent:agent.name}}">Запустить поиск</RouterLink>
          <button v-else class="primary" type="button" :disabled="busy || !agent.ready" @click="openTask(agent)">Назначить задачу</button>
          <RouterLink class="secondary" :to="'/agents/'+encodeURIComponent(agent.name)">Настройки</RouterLink>
        </div>
      </article>
    </section>
    <section v-if="selectedAgent" class="panel" ref="taskPanel">
      <h2>Задание: {{ selectedAgent.label }}</h2>
      <form class="editor" @submit.prevent="runTask">
        <fieldset :disabled="busy">
          <template v-if="selectedAgent.role!=='custom'">
            <label>Найденный заказ<select v-model="opportunityID" data-test="task-opportunity" required>
              <option value="" disabled>Выберите запись</option>
              <option v-for="o in opportunities" :key="o.opportunity_id" :value="o.opportunity_id">{{ o.title }}</option>
            </select></label>
            <div class="actions" v-if="moreOpportunities"><button class="secondary" type="button" :disabled="loadingOrders" @click="loadOrders(true)">Загрузить ещё заказы</button></div>
            <p class="muted">Используются только сохранённые наблюдения. Аудитор не посещает сайт; оценщик не присваивает статус заказу.</p>
          </template>
          <label>{{ selectedAgent.role==='custom' ? 'Текстовое задание' : 'Критерии / что проверить' }}<textarea v-model="task" data-test="agent-task" maxlength="2500" required rows="5" /></label>
          <label class="confirm"><input type="checkbox" v-model="confirmed" data-test="task-confirm" required /> Разрешаю передать текст задания{{ selectedAgent.role==='custom' ? '' : ' и выбранные сохранённые наблюдения' }} настроенному провайдеру модели. Не включаю секреты или данные частных клиентов.</label>
          <p class="muted">Результат сохранится в локальном журнале. Это рекомендация ИИ, не доказанный факт и не решение оператора.</p>
          <div class="actions"><button type="submit" class="primary" data-test="run-agent" :disabled="busy || !confirmed || !task.trim() || (selectedAgent.role!=='custom' && !opportunityID)">Выполнить</button><button type="button" class="secondary" @click="selectedAgent=null">Закрыть</button></div>
        </fieldset>
        <div v-if="busy" class="actions" role="status">Модель выполняет задание… <button type="button" class="secondary" @click="cancelTask">Прервать</button></div>
      </form>
    </section>
    <section class="panel">
      <div class="section-head"><h2>Журнал задач</h2><button class="secondary" type="button" @click="loadHistory()" :disabled="busy || loadingHistory">Обновить</button></div>
      <p class="muted">Поисковые запуски разведчиков — в <RouterLink class="agent-link" to="/valentina/research">истории поиска</RouterLink>. Здесь хранятся текстовые задачи, аудит и оценка.</p>
      <p v-if="historyError" class="error" role="alert">{{ historyError }}</p>
      <p v-else-if="!history.length" class="muted">Пока нет выполненных задач.</p>
      <article v-for="run in history" :key="run.run_id" class="run-record">
        <div class="agent-card-top"><strong>{{ roles.find(r=>r.key===run.role)?.title || run.role }} · {{ run.agent_name }}</strong><span :class="['run-status',run.status]">{{ statusLabel(run.status) }}</span></div>
        <small>{{ new Date(run.completed_at).toLocaleString('ru-RU') }} · {{ run.model }}</small>
        <p class="prompt">{{ run.task }}</p>
        <RouterLink v-if="run.opportunity_id" class="agent-link" :to="'/valentina/opportunities/'+encodeURIComponent(run.opportunity_id)">Открыть заказ →</RouterLink>
        <details :open="run.run_id===recentRun"><summary>Результат</summary><pre>{{ run.result }}</pre></details>
      </article>
      <button v-if="moreHistory" type="button" class="secondary" :disabled="loadingHistory" @click="loadHistory(true)">Загрузить ещё</button>
    </section>
    <section class="panel integration-panel">
      <div><h2>Инструменты и интеграции</h2><p class="muted">Обычные агенты и их индивидуальные разрешения сохранены ({{ defaults.other_count || 0 }}). Рабочие задачи не используют произвольные инструменты расширенного редактора.</p><RouterLink class="agent-link" to="/agents">Открыть полный реестр агентов →</RouterLink></div>
      <div><h2>UFO² — исполнитель Windows</h2><p class="muted">Не подключён. Для него будет выделена отдельная проверяемая операция через локальный MCP/CLI с разрешением пользователя. Сейчас рабочие агенты не имеют доступа к управлению рабочим столом.</p><RouterLink class="agent-link" to="/connections">Открыть интеграции →</RouterLink></div>
    </section>
  </main>
</template>
<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import { apiFetch } from '../composables/useApi'
const base='/api/v1/valentina/business-agents'
type RoleKey='scout'|'auditor'|'assessor'|'custom'
interface BusinessAgent { name:string;label:string;role:RoleKey;role_title:string;model:string;provider?:string;instructions:string;ready:boolean }
interface AgentList {agents:BusinessAgent[];other_count:number;default_model:string;default_provider:string;desktop_executor_available:boolean}
interface Opportunity {opportunity_id:string;title:string;source_evidence_ids?:string[]}
interface TaskRun {run_id:string;agent_name:string;role:RoleKey;model:string;opportunity_id?:string;task:string;status:string;result:string;completed_at:string}
const roles:{key:RoleKey;title:string;description:string;prompt:string;label:string}[]=[
 {key:'scout',title:'Разведчик',description:'Ищет реальные возможности через разрешённые веб-индексы и сохраняет находки в CRM.',prompt:'Ищи запросы на ремонт, отделку, небольшое строительство и субподряд в заданном регионе. Отличай спрос от рекламы и новостей.',label:'Valencia-Scout'},
 {key:'auditor',title:'Аудитор источников',description:'Анализирует сохранённые свидетельства, противоречия и пробелы без открытия сайта.',prompt:'Выдели факты и отсутствующие данные. Назови идентификаторы доказательств, вопросы для проверки оригинала и возможные противоречия.',label:'Evidence-Audit'},
 {key:'assessor',title:'Оценщик заказов',description:'Сопоставляет наблюдения с бизнес-критериями и рекомендует приоритет.',prompt:'Оцени соответствие ремонтным и отделочным работам. Укажи регион, тип спроса, сроки, риски, недостающие данные и приоритет ручной проверки.',label:'Order-Assessor'},
 {key:'custom',title:'Своя роль',description:'Любая аналитическая задача по предоставленному тексту. Без инструментов и внешних действий.',prompt:'',label:'My-Specialist'},
]
const route=useRoute()
const agents=ref<BusinessAgent[]>([])
const defaults=ref<Partial<AgentList>>({})
const loading=ref(false), busy=ref(false), creating=ref(false), error=ref(''),notice=ref('')
const form=ref({role:'scout' as RoleKey,label:'',model:'',instructions:''})
const selectedAgent=ref<BusinessAgent|null>(null), taskPanel=ref<HTMLElement|null>(null)
const task=ref(''),opportunityID=ref(''),confirmed=ref(false)
const opportunities=ref<Opportunity[]>([]),orderOffset=ref(0),moreOpportunities=ref(false),loadingOrders=ref(false)
const history=ref<TaskRun[]>([]),historyOffset=ref(0),moreHistory=ref(false),loadingHistory=ref(false),historyError=ref(''),recentRun=ref('')
let controller:AbortController|null=null
const statusLabel=(s:string)=>(({completed:'Выполнено',failed:'Ошибка',cancelled:'Прервано'} as Record<string,string>)[s]||s)
const friendly=(e:unknown)=>{const m=e instanceof Error?e.message:String(e);return ({
 'business agent already exists':'Агент с таким именем и ролью уже существует.',
 'agent model required':'Укажите модель в настройках или в форме.',
 'agent registry unavailable':'Не удалось прочитать реестр агентов.',
 'agent model unavailable':'Модель недоступна.',
 'selected opportunity with stored evidence required':'У выбранного заказа нет сохранённых доказательств.',
 'another business agent task is running':'Уже выполняется другая задача.',
 'task result could not be saved':'Не удалось сохранить результат задачи.',
 } as Record<string,string>)[m]||'Операция не выполнена. Проверьте конфигурацию агента и модели.'}
async function loadAgents(){
 loading.value=true
 try{const data=await apiFetch<AgentList>(base);agents.value=data.agents||[];defaults.value=data}
 catch(e){error.value=friendly(e)}
 finally{loading.value=false}
}
function applyRole(){
 const preset=roles.find(r=>r.key===form.value.role)!
 form.value.label=preset.label;form.value.instructions=preset.prompt
}
function openCreate(role:RoleKey='scout'){
 error.value='';notice.value='';creating.value=true;selectedAgent.value=null
 form.value={role,label:'',model:'',instructions:''};applyRole()
}
async function saveAgent(){
 if(busy.value||!form.value.label||!form.value.instructions.trim())return
 busy.value=true;error.value='';notice.value=''
 try{
  const a=await apiFetch<BusinessAgent>(base,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(form.value)})
  if(!a?.name)throw Error('save failed')
  creating.value=false;notice.value='Агент создан: '+a.label
  await loadAgents()
  const requested=typeof route.query.opportunity==='string'?route.query.opportunity:''
  if(requested && (a.role==='assessor' || a.role==='auditor')) await openTask(a,requested,true)
 }catch(e){error.value=friendly(e)}
 finally{busy.value=false}
}
async function loadOrders(append=false){
 if(loadingOrders.value)return
 loadingOrders.value=true
 try{
  const offset=append?orderOffset.value:0
  const response=await apiFetch<{opportunities:Opportunity[];has_more:boolean}>('/api/v1/valentina/opportunities?limit=50&offset='+offset)
  const rows=(response.opportunities||[]).filter(o=>o.source_evidence_ids?.length)
  const current=append?opportunities.value:opportunities.value.filter(o=>o.opportunity_id===opportunityID.value)
  opportunities.value=[...new Map([...current,...rows].map(o=>[o.opportunity_id,o])).values()]
  moreOpportunities.value=Boolean(response.has_more);orderOffset.value=offset+50
 }catch(e){error.value='Не удалось загрузить заказы.'}
 finally{loadingOrders.value=false}
}
async function openTask(agent:BusinessAgent,requestedID='',afterSave=false){
 if(busy.value&&!afterSave)return
 selectedAgent.value=agent;creating.value=false;error.value='';notice.value='';confirmed.value=false
 task.value=agent.role==='custom'?'':agent.role==='auditor'?'Проверь, какие факты подтверждены сохранёнными наблюдениями, что неизвестно и что нужно проверить в оригинале.':'Оцени возможность для ремонта, отделки и небольшого строительства в провинции Валенсия. Укажи соответствие работ, географию, сроки, риски и приоритет проверки.'
 opportunityID.value='';opportunities.value=[]
 if(agent.role!=='custom'){
  if(requestedID){
   try{const o=await apiFetch<Opportunity>('/api/v1/valentina/opportunities/'+encodeURIComponent(requestedID));if(o.source_evidence_ids?.length){opportunities.value=[o];opportunityID.value=o.opportunity_id}}catch{error.value='Не удалось загрузить выбранный заказ.'}
  }
  await loadOrders()
 }
 await nextTick();taskPanel.value?.scrollIntoView?.({block:'start'})
}
async function loadHistory(append=false){
 if(loadingHistory.value)return
 loadingHistory.value=true;historyError.value=''
 try{
  const offset=append?historyOffset.value:0
  const response=await apiFetch<{runs:TaskRun[];has_more:boolean}>(base+'/runs?limit=20&offset='+offset)
  history.value=append?[...history.value,...(response.runs||[])]:response.runs||[]
  moreHistory.value=Boolean(response.has_more);historyOffset.value=offset+20
 }catch{historyError.value='Не удалось загрузить журнал задач.'}
 finally{loadingHistory.value=false}
}
async function runTask(){
 const a=selectedAgent.value
 if(!a||busy.value||!confirmed.value||!task.value.trim()||(a.role!=='custom'&&!opportunityID.value))return
 busy.value=true;error.value='';notice.value='';controller=new AbortController()
 try{
  const response=await apiFetch<{run:TaskRun}>(base+'/run',{method:'POST',signal:controller.signal,headers:{'Content-Type':'application/json'},body:JSON.stringify({agent_name:a.name,opportunity_id:a.role==='custom'?'':opportunityID.value,task:task.value,confirm:true})})
  recentRun.value=response.run.run_id
  notice.value=response.run.status==='completed'?'Задача выполнена. Результат в журнале.':'Задача завершилась без результата. Подробности в журнале.'
  confirmed.value=false;await loadHistory()
 }catch(e){
  error.value=controller?.signal.aborted?'Запрос прерван. Обновите журнал для проверки сохранённого состояния.':friendly(e)
  await loadHistory()
 }finally{busy.value=false;controller=null}
}
function cancelTask(){controller?.abort()}
onBeforeUnmount(()=>controller?.abort())
onMounted(async()=>{
 await Promise.all([loadAgents(),loadHistory()])
 const requested=typeof route.query.opportunity==='string'?route.query.opportunity:''
 if(requested){
  const wanted=route.query.role==='auditor'?'auditor':'assessor'
  const a=agents.value.find(agent=>agent.role===wanted&&agent.ready)
  if(a)await openTask(a,requested);else openCreate(wanted)
 }
})
</script>
<style scoped>
.agent-workbench { width:100%;height:100%;min-height:0;box-sizing:border-box;overflow-y:auto;overflow-x:hidden;max-width:1180px;margin:0 auto;padding:24px;color:var(--valentina-text);overflow-wrap:anywhere; }
.agent-head,.section-head,.agent-card-top {display:flex;align-items:flex-start;justify-content:space-between;gap:12px;flex-wrap:wrap}
h1 {font-size:26px;font-weight:650;margin:10px 0 6px}
h2 {font-size:17px;font-weight:650;margin:0 0 8px}
p {margin:6px 0;font-size:14px;line-height:1.55}
.muted,small {color:var(--valentina-muted);font-size:12px;line-height:1.5}
.agent-link {color:var(--valentina-blue);font-size:13px;text-decoration:underline}
.agent-summary {display:grid;grid-template-columns:repeat(auto-fit,minmax(210px,1fr));gap:10px;margin:22px 0}
.agent-summary>div {display:flex;flex-direction:column;gap:4px;padding:14px;border:1px solid var(--valentina-border);background:var(--valentina-surface);border-radius:8px}
.agent-summary strong {font-size:23px}
.agent-summary strong.model,.model {font-size:13px;overflow-wrap:anywhere;color:var(--valentina-text)}
.panel {padding:16px;border:1px solid var(--valentina-border);border-radius:9px;background:var(--valentina-surface);margin:14px 0}
.agent-grid,.role-grid {display:grid;grid-template-columns:repeat(auto-fit,minmax(min(240px,100%),1fr));gap:12px}
.agent-card {display:flex;flex-direction:column;gap:8px;margin:0}
.agent-card h2 {margin-top:5px}
.agent-card .actions {margin-top:auto}
.role-label {background:var(--valentina-raised);border-radius:4px;padding:4px 8px;font-size:12px;color:var(--valentina-text)}
.role-card {display:flex;gap:9px;align-items:flex-start;padding:12px;border:1px solid var(--valentina-border);border-radius:8px;text-align:left;background:var(--valentina-bg);color:var(--valentina-text);cursor:pointer}
.role-card strong,.role-card small {display:block}
.role-card small {margin-top:5px}
.role-card.chosen {border-color:#10b981}
.role-card.preset {flex-direction:column}
.editor fieldset {border:0;padding:0;min-width:0;margin:0}
.editor legend {font-size:13px;margin:12px 0 6px}
.form-grid {display:grid;grid-template-columns:repeat(auto-fit,minmax(min(240px,100%),1fr));gap:12px;margin:12px 0}
.wide {grid-column:1/-1}
.editor label:not(.role-card) {display:flex;flex-direction:column;gap:6px;margin:10px 0;font-size:13px}
.editor label.confirm {flex-direction:row;align-items:flex-start}
.editor input:not([type=radio]):not([type=checkbox]),.editor textarea,.editor select {width:100%;min-width:0;box-sizing:border-box;padding:9px;border:1px solid var(--valentina-border);border-radius:6px;color:var(--valentina-text);background:var(--valentina-bg);font-size:14px}
.actions {display:flex;align-items:center;gap:9px;flex-wrap:wrap;margin-top:12px}
.primary,.secondary {display:inline-flex;align-items:center;justify-content:center;min-height:35px;padding:8px 13px;border-radius:6px;border:1px solid var(--valentina-border);font-size:13px;line-height:1.2;font-weight:600;cursor:pointer;text-decoration:none}
.primary {background:#10b981;border-color:#10b981;color:#06251b}
.secondary {background:var(--valentina-bg);color:var(--valentina-text)}
button:disabled,fieldset:disabled {opacity:.6;cursor:not-allowed}
.error,.notice {padding:10px;border:1px solid var(--valentina-red);border-radius:6px;margin:10px 0}
.notice {border-color:#10b981}
.prompt,pre {white-space:pre-wrap;overflow-wrap:anywhere;line-height:1.5}
pre {font-family:inherit;font-size:13px;background:var(--valentina-bg);padding:12px;border-radius:6px;max-height:420px;overflow:auto}
details summary {cursor:pointer;color:var(--valentina-blue);font-size:13px}
.run-record {border-top:1px solid var(--valentina-border);padding:14px 0}
.run-status {font-size:12px;color:var(--valentina-muted)}
.run-status.completed {color:#10b981}
.run-status.failed {color:var(--valentina-red)}
.integration-panel {display:grid;grid-template-columns:repeat(auto-fit,minmax(min(260px,100%),1fr));gap:16px}
</style>
