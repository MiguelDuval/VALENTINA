<template>
  <main class="ops-page">
    <header class="ops-head">
      <div><RouterLink class="ops-link" to="/valentina/leads" data-test="back-to-leads">← Входящие заявки</RouterLink><h1>Источники входящих заявок</h1><p>Единый приёмщик обращений из принадлежащих вам каналов. Каждая страница, сайт и почтовый ящик — отдельное подключение.</p></div>
      <button class="ops-primary" data-test="add-channel" type="button" :disabled="busy || loading || creating" @click="openCreate()">+ Добавить канал</button>
    </header>
    <p v-if="error" class="ops-error" role="alert">{{ error }}</p><p v-if="notice" class="ops-notice" role="status">{{ notice }}</p>
    <div class="ops-metrics">
      <div><small>Каналов</small><strong>{{ channels.length }}</strong></div>
      <div><small>Разрешено (не равно подключено)</small><strong>{{ channels.filter(c=>c.enabled).length }}</strong></div>
      <div><small>Принято заявок</small><strong>{{ channels.reduce((n,c)=>n+c.received_count,0) }}</strong></div>
      <div><small>Опрос</small><strong style="font-size:16px">Вручную</strong><small>Нет фонового расписания</small></div>
    </div>
    <form v-if="creating" class="ops-panel" @submit.prevent="createChannel">
      <h2>Подключение нового канала</h2>
      <fieldset :disabled="busy">
        <div class="ops-grid">
          <label class="ops-field">Тип канала<select v-model="form.kind" data-test="channel-kind" @change="changeKind"><option v-for="k in kinds" :key="k.id" :value="k.id">{{ k.label }}</option></select></label>
          <label class="ops-field">Название<input v-model.trim="form.name" data-test="channel-name" required maxlength="100" placeholder="Например, сайт или Instagram — заявки" /></label>
          <label class="ops-field">{{ form.mode==='telegram_bot'?'Имя бота':form.mode==='imap_poll'?'Адрес почтового ящика':'Идентификатор аккаунта / страницы' }}<input v-model.trim="form.account" data-test="channel-account" required maxlength="240" :placeholder="form.mode==='telegram_bot'?'@your_business_bot':form.mode==='imap_poll'?'orders@example.com':'Домен или ID страницы'" /><small>Не вводите пароль или токен.</small></label>
          <label class="ops-field">Способ получения<select v-model="form.mode" data-test="channel-mode" @change="changeMode"><option v-if="form.kind==='telegram'" value="telegram_bot">Telegram Bot API — напрямую</option><option v-if="form.kind==='email'" value="imap_poll">IMAP TLS — напрямую</option><option value="manual_import">Импорт JSON</option><option value="signed_push">Подписанный приём (webhook)</option><option value="json_poll">Опрос защищённого JSON-адаптера</option></select></label>
        </div>
        <label v-if="form.mode==='json_poll'" class="ops-field">Точный HTTPS URL адаптера<input v-model.trim="form.endpoint" data-test="channel-endpoint" type="url" required placeholder="https://example.com/api/inquiries" /><small>Только ваш доверенный адаптер. Без параметров URL, токенов, переадресации и локальных адресов. Ключ задаётся отдельно после сохранения.</small></label>
        <label v-if="form.mode==='imap_poll'" class="ops-field">IMAP-сервер (TLS, порт 993)<input v-model.trim="form.endpoint" data-test="channel-endpoint" required placeholder="imap.gmail.com" /><small>Только имя сервера без https://, порта, пути или пароля. Используйте отдельный ящик для заявок.</small></label>
        <p class="ops-muted">{{ modeHint(form.mode) }}</p>
        <details v-if="form.mode==='json_poll' && form.kind==='website'"><summary>Формат API сайта</summary><p>Ваш сайт сохраняет заявки и отдаёт их по защищённому HTTPS GET с заголовком Authorization: Bearer. VALENTINA получает следующий пакет из 1–100 событий (пустой массив, если новых нет). Каждый внешний ID должен оставаться стабильным.</p><pre>{{ sampleJSON }}</pre><small>Не вставляйте секрет в код браузера, URL или форму сайта. API должен проверять токен на сервере.</small></details>
        <details v-if="form.mode==='telegram_bot'"><summary>Как получить токен</summary><p>Создайте отдельного бота через <a class="ops-link" href="https://t.me/BotFather" target="_blank" rel="noopener noreferrer">@BotFather</a>, укажите его имя. После сохранения введите токен в настройках. Клиенты должны писать этому боту, а не вашему личному аккаунту. Бот не должен использовать webhook или другой опросчик.</p></details>
        <details v-if="form.mode==='imap_poll'"><summary>Настройка почты</summary><p>Укажите адрес отдельного ящика, IMAP-сервер и пароль приложения, если это требуется провайдером. Например, Gmail: imap.gmail.com, <a class="ops-link" href="https://support.google.com/accounts/answer/185833" target="_blank" rel="noopener noreferrer">пароль приложения Google</a> при доступности этой функции. OAuth и почта с обязательным OAuth пока не поддерживаются.</p></details>
        <p v-if="futureKinds.includes(form.kind)" class="ops-notice">Прямое подключение к API этой платформы ещё не реализовано. Ручной импорт и внешний адаптер уже доступны.</p>
        <label class="ops-check"><input v-model="form.confirm" data-test="channel-confirm" type="checkbox" required /> Я имею право получать обращения из этого аккаунта, обработка ограничена заявками клиентов; сторонние переписки и личные данные без основания не импортируются.</label>
        <div class="ops-actions"><button type="submit" class="ops-primary" data-test="channel-save" :disabled="busy||!form.confirm">Сохранить канал на паузе</button><button type="button" class="ops-button" @click="creating=false">Отмена</button></div>
      </fieldset>
    </form>
    <section v-if="!creating && !loading" class="ops-panel">
      <div class="ops-row"><h2>Подключения</h2><small>Каждый аккаунт — отдельный канал</small></div>
      <div class="ops-grid">
        <article class="ops-item"><span class="ops-tag">Bot API · доступен для настройки</span><h3>Telegram</h3><p class="ops-muted">Личные сообщения отдельному боту. Нужен токен; история аккаунта не читается.</p><button class="ops-primary" type="button" :disabled="busy" @click="openCreate('telegram')">Подключить Telegram</button></article>
        <article class="ops-item"><span class="ops-tag">IMAP TLS · доступен для настройки</span><h3>Электронная почта</h3><p class="ops-muted">Чтение входящих из выделенного ящика без отметки «прочитано».</p><button class="ops-primary" type="button" :disabled="busy" @click="openCreate('email')">Подключить почту</button></article>
        <article class="ops-item"><span class="ops-tag">HTTPS / HMAC</span><h3>Сайт и формы</h3><p class="ops-muted">Опрос защищённого API вашего сайта или приём через доверенный локальный мост.</p><button class="ops-primary" type="button" :disabled="busy" @click="openCreate('website')">Подключить сайт</button></article>
        <article class="ops-item"><span class="ops-tag ops-warn">Прямой API в разработке</span><h3>Facebook · Instagram · WhatsApp</h3><p class="ops-muted">Пока доступны только JSON-импорт, внешний адаптер и подписанный приём. Нет имитации подключения.</p><div class="ops-actions"><button v-for="k in futureKinds" :key="k" class="ops-button" type="button" :disabled="busy" @click="openCreate(k)">{{ kindLabel(k) }}</button></div></article>
      </div>
    </section>
    <section v-if="pollable.length" class="ops-panel">
      <h2>Опрос каналов</h2>
      <p class="ops-muted">Опрос Telegram Bot API, IMAP и защищённых JSON-адаптеров. До 5 каналов за проход, не чаще раза в минуту на канал, до 48 попыток в сутки. Для Telegram и почты — до 30 сообщений за проход. Ответы клиентам не отправляются, обработка заявок остаётся ручной.</p>
      <label v-for="c in pollable" :key="c.channel_id" class="ops-check"><input type="checkbox" data-test="poll-channel" v-model="selectedPoll" :value="c.channel_id" :disabled="busy" /> {{ c.name }} · {{ c.account }}</label>
      <label class="ops-check"><input type="checkbox" data-test="poll-confirm" v-model="pollConfirmed" :disabled="busy" /> Разрешаю сейчас опросить выбранные каналы.</label>
      <button type="button" class="ops-primary" data-test="poll-selected" :disabled="busy||!pollConfirmed||!selectedPoll.length||selectedPoll.length>5" @click="pollSelected">Опросить выбранные ({{ selectedPoll.length }})</button>
      <div v-for="r in pollResults" :key="r.id" class="ops-item"><strong>{{ r.name }}</strong> · {{ r.message }}</div>
    </section>
    <section v-if="channels.length" class="ops-panel">
      <div class="ops-row"><h2>Каналы связи</h2><button class="ops-button" type="button" :disabled="busy||loading" @click="load()">Обновить</button></div>
      <div class="ops-grid">
        <article class="ops-panel" v-for="c in channels" :key="c.channel_id" data-test="channel-card">
          <div class="ops-row"><span class="ops-tag">{{ kindLabel(c.kind) }}</span><span class="ops-tag" :class="c.enabled?'ops-ok':'ops-warn'">{{ c.enabled?'Разрешён':'На паузе' }}</span></div>
          <h3 style="margin-top:12px">{{ c.name }}</h3>
          <small>{{ c.account }}</small><p>{{ modeLabel(c.mode) }}</p>
          <p v-if="isPolling(c.mode)" class="ops-muted">{{ c.endpoint || 'api.telegram.org' }} · {{ c.credential_configured?'Учётные данные сохранены':'Требуются учётные данные' }}</p>
          <p v-if="isPolling(c.mode)&&c.last_poll_status!=='completed'" class="ops-muted">Успешное подключение подтверждается только фактическим опросом.</p>
          <p v-if="c.mode==='signed_push'" class="ops-muted">{{ c.push_configured?'HMAC-приёмник настроен; доставку подтверждает фактическое обращение':'HMAC-приёмник не настроен' }}</p>
          <p><strong>{{ c.received_count }}</strong> заявок · последнее получение: {{ dateLabel(c.last_received_at) }}</p>
          <p v-if="isPolling(c.mode)" class="ops-muted">Последний опрос: {{ dateLabel(c.last_poll_attempt) }} · {{ pollStatus(c.last_poll_status) }}</p>
          <p class="ops-muted">ID: {{ c.channel_id }}</p>
          <div class="ops-actions">
            <button type="button" class="ops-button" :disabled="busy" @click="openSettings(c)">Настройки</button>
            <button type="button" class="ops-button" :disabled="busy||(!c.enabled&&((isPolling(c.mode)&&!c.credential_configured)||(c.mode==='signed_push'&&!c.push_configured)))" @click="toggle(c)">{{ c.enabled?'Приостановить':'Разрешить' }}</button>
            <button v-if="c.mode==='manual_import' && c.enabled" type="button" class="ops-primary" :disabled="busy" @click="openImport(c)">Импортировать</button>
            <a class="ops-link" :href="'#/valentina/leads?channel_id='+encodeURIComponent(c.channel_id)">Заявки канала →</a>
          </div>
          <form v-if="settingsID===c.channel_id" @submit.prevent="saveSettings(c)" class="ops-item">
            <label class="ops-field">Название<input v-model.trim="rename" maxlength="100" required /></label>
            <p class="ops-muted">Аккаунт, способ и URL неизменны, чтобы сохранить происхождение событий. Для другого подключения создайте новый канал и приостановите старый.</p>
            <div class="ops-actions"><button class="ops-button" type="submit" :disabled="busy">Сохранить имя</button><button class="ops-button" type="button" @click="settingsID=''">Закрыть</button></div>
            <template v-if="isPolling(c.mode) && !c.enabled">
              <label class="ops-field">{{ c.mode==='telegram_bot'?'Токен бота':c.mode==='imap_poll'?'Пароль приложения / IMAP':'Ключ адаптера' }}<input v-model="credential" type="password" maxlength="4096" autocomplete="new-password" data-test="channel-token" :placeholder="c.mode==='imap_poll'?'Пароль приложения':c.mode==='telegram_bot'?'Токен BotFather':'Bearer token'" /></label>
              <small>Секрет хранится локально. После сохранения разрешите канал и выполните первый опрос.</small>
              <button type="button" class="ops-button" data-test="save-channel-token" :disabled="busy||credential.length<8" @click="saveCredential(c)">Сохранить в защищённом хранилище</button>
            </template>
            <details v-if="c.mode==='signed_push'"><summary>Подключение через HMAC</summary><p class="ops-muted">Доверенный локальный мост должен POST-ить в /api/v1/valentina/intake с HMAC-v2, timestamp, channel_id={{ c.channel_id }}, inbound_channel={{ c.kind }}, уникальным idempotency_key, подтверждёнными privacy_notice и consent. Секрет задаётся в защищённой локальной среде VALENTINA; не передавайте его в браузер и не публикуйте порт 8421.</p></details>
          </form>
        </article>
      </div>
    </section>
    <section v-if="importChannel" class="ops-panel" ref="importPanel">
      <h2>Импорт: {{ importChannel.name }}</h2>
      <p class="ops-muted">Выберите нормализованный файл или вставьте JSON. В каждой записи нужен стабильный внешний ID и текст заявки. Одинаковый ID с теми же данными не создаст дубль; конфликт отменит весь пакет. До 100 записей и 1 МБ.</p>
      <form @submit.prevent="runImport">
        <fieldset :disabled="busy">
          <label class="ops-field">Файл JSON<input type="file" accept=".json,application/json" @change="readImportFile" /></label>
          <label class="ops-field">JSON-данные<textarea v-model="importText" data-test="import-text" rows="8" required placeholder='{"events":[{"external_id":"event-001","request_summary":"Текст обращения"}]}' /></label>
          <details><summary>Формат событий</summary><pre>{{ sampleJSON }}</pre><p class="ops-muted">Не указывайте согласие, если оно не было получено. Данные не отправляются модели ИИ.</p></details>
          <label class="ops-check"><input type="checkbox" v-model="importConfirmed" data-test="import-confirm" required /> Разрешаю сохранить выбранные обращения в локальной CRM.</label>
          <div class="ops-actions"><button class="ops-primary" data-test="import-submit" type="submit" :disabled="busy||!importConfirmed||!importText.trim()">Импортировать заявки</button><button class="ops-button" type="button" @click="importChannel=null;importText=''">Закрыть</button></div>
        </fieldset>
      </form>
    </section>
    <section class="ops-panel">
      <h2>Интеграции</h2>
      <div class="ops-grid">
        <div><h3>Сайт и формы</h3><p class="ops-muted">Подписанный webhook через доверенный локальный адаптер; существующий приёмник работает только после настройки HMAC.</p></div>
        <div><h3>Почта и Telegram</h3><p class="ops-muted">Прямой ручной опрос работает через IMAP TLS или Bot API. Первый опрос почты получает до 30 последних сообщений, следующие — новые по UID. Telegram получает только сообщения, ещё не подтверждённые ботом. Meta и WhatsApp — пока внешние адаптеры или импорт.</p></div>
        <div><h3>UFO²</h3><p class="ops-muted">Не подключён. Возможный отдельный исполнитель для разрешённого чтения собственного интерфейса, если официальный API недоступен. Не используется для обхода входа или ограничений платформ.</p></div>
      </div>
    </section>
  </main>
</template>
<script setup>
import { ref,computed,onMounted,nextTick } from 'vue'
import { apiFetch } from '../composables/useApi'
const base='/api/v1/valentina/inbound-channels'
const kinds=[{id:'website',label:'Сайт'},{id:'email',label:'Почта'},{id:'facebook',label:'Facebook'},{id:'instagram',label:'Instagram'},{id:'whatsapp',label:'WhatsApp'},{id:'telegram',label:'Telegram'},{id:'other',label:'Другой канал'}]
const kindLabel=k=>kinds.find(x=>x.id===k)?.label||k
const futureKinds=['facebook','instagram','whatsapp']
const isPolling=m=>['json_poll','telegram_bot','imap_poll'].includes(m)
const defaultMode=k=>({telegram:'telegram_bot',email:'imap_poll',website:'json_poll'}[k]||'manual_import')
const modeLabel=m=>({manual_import:'Импорт JSON',signed_push:'Подписанный приём',json_poll:'Опрос JSON-адаптера',telegram_bot:'Telegram Bot API',imap_poll:'IMAP TLS'}[m]||m)
const modeHint=m=>({manual_import:'Вы сами выбираете файл или вставляете нормализованные обращения.',signed_push:'Доверенный адаптер доставляет обращения в существующий HMAC-приёмник. VALENTINA не публикует локальный сервер.',json_poll:'VALENTINA получает обращения из вашего защищённого адаптера. Прямой вход в соцсеть или почту этим способом не выполняется.',telegram_bot:'Выделенный бот для заявок. Только личные сообщения боту с текстом или подписью; без чтения личного аккаунта, групп и вложений. Не используйте бота параллельно в другом приложении.',imap_poll:'Отдельный ящик для заявок, IMAP TLS 993. Первые 30 последних писем, затем новые по UID; без отметки «прочитано», отправки, удаления и вложений.'}[m])
const pollStatus=s=>({running:'выполняется',completed:'успешно',failed:'ошибка',interrupted:'прервано'}[s]||'ещё не опрашивался')
const dateLabel=s=>s?new Date(s).toLocaleString('ru-RU'):'—'
const channels=ref([]),loading=ref(false),busy=ref(false),creating=ref(false),error=ref(''),notice=ref('')
const empty=kind=>({kind:kind||'website',name:'',account:'',mode:defaultMode(kind||'website'),endpoint:'',confirm:false})
const form=ref(empty()),settingsID=ref(''),rename=ref(''),credential=ref('')
const importChannel=ref(null),importText=ref(''),importConfirmed=ref(false),importPanel=ref(null)
const pollable=computed(()=>channels.value.filter(c=>c.enabled&&isPolling(c.mode)&&c.credential_configured))
const selectedPoll=ref([]),pollConfirmed=ref(false),pollResults=ref([])
const sampleJSON=JSON.stringify({events:[{external_id:'sample-001',request_summary:'Пример запроса на ремонт',location:'Valencia',received_at:'2026-01-01T10:00:00Z'}]},null,2)
const post=(path,body)=>apiFetch(base+path,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)})
const msg=e=>({'inbound channel already exists':'Такой аккаунт этого типа уже зарегистрирован.','inbound channel unavailable':'Канал недоступен или приостановлен.','signed intake is not configured':'Сначала настройте локальный HMAC-приёмник.','poll credential required':'Сначала задайте учётные данные в настройках.','valid IMAP hostname and mailbox required':'Укажите адрес отдельного ящика и точное имя IMAP-сервера.','valid Telegram bot username required':'Укажите имя отдельного бота (@имя).','invalid channel credential':'Неверный формат токена или пароля.','Telegram poll failed; check bot token, username and exclusive Bot API access':'Не удалось опросить Telegram. Проверьте имя и токен бота, отключите другой опросчик или webhook.','IMAP poll failed; check mailbox, host, app password and IMAP access':'Не удалось опросить почту. Проверьте адрес, сервер, пароль приложения и доступность IMAP.','event ID already used for different content':'Один из ID уже используется с другим содержимым. Пакет не сохранён.','inbound channel poll quota unavailable':'Интервал или суточный лимит опроса ещё не позволяет запрос.','channel adapter unavailable or invalid response':'Адаптер недоступен или вернул неверный формат. Проверьте URL и ключ.','invalid event batch':'Проверьте формат и ограничения событий.'}[e?.message]||'Операция не выполнена. Проверьте настройки.')
async function load(){
 loading.value=true
 try{const r=await apiFetch(base);channels.value=r.channels||[];selectedPoll.value=selectedPoll.value.filter(id=>pollable.value.some(c=>c.channel_id===id))}
 catch{error.value='Не удалось загрузить каналы.'}finally{loading.value=false}
}
function openCreate(kind='website'){form.value=empty(kind);creating.value=true;error.value='';notice.value='';importChannel.value=null}
function changeKind(){form.value.mode=defaultMode(form.value.kind);form.value.endpoint='';form.value.confirm=false}
function changeMode(){form.value.endpoint='';form.value.confirm=false}
const warningText=s=>({telegram_ack_failed:'Данные сохранены, но подтверждение Telegram не получено. Повторный опрос безопасен.',imap_more_available:'Есть ещё письма. Опросите канал повторно после интервала.',imap_uidvalidity_changed:'Сервер изменил идентификатор ящика; выполнен ограниченный повторный импорт последних писем.'}[s]||'')
async function createChannel(){
 if(busy.value||!form.value.confirm)return
 busy.value=true;error.value='';notice.value=''
 try{const body={...form.value,endpoint:['json_poll','imap_poll'].includes(form.value.mode)?form.value.endpoint:''};const c=await post('',body);if(!c.channel_id)throw Error('missing channel');creating.value=false;notice.value='Канал сохранён. Настройте и разрешите его.';await load();if(c.mode!=='manual_import')openSettings(c)}
 catch(e){error.value=msg(e)}finally{busy.value=false}
}
function openSettings(c){settingsID.value=c.channel_id;rename.value=c.name;credential.value=''}
async function changeChannel(c,enabled,name=''){
 if(busy.value)return
 busy.value=true;error.value='';notice.value=''
 try{await post('/'+encodeURIComponent(c.channel_id)+'/settings',{name,enabled,confirm:enabled});notice.value=enabled?'Канал разрешён.':'Канал на паузе.';await load()}
 catch(e){error.value=msg(e)}finally{busy.value=false}
}
function toggle(c){changeChannel(c,!c.enabled)}
function saveSettings(c){changeChannel(c,c.enabled,rename.value)}
async function saveCredential(c){
 if(busy.value||credential.value.length<8)return
 busy.value=true;error.value='';notice.value=''
 try{await post('/'+encodeURIComponent(c.channel_id)+'/credential',{token:credential.value});notice.value='Учётные данные сохранены. Разрешите канал и выполните опрос для проверки.';await load()}
 catch(e){error.value=msg(e)}finally{credential.value='';busy.value=false}
}
async function openImport(c){importChannel.value=c;importText.value='';importConfirmed.value=false;error.value='';notice.value='';await nextTick();importPanel.value?.scrollIntoView?.({block:'start'})}
async function readImportFile(e){const file=e.target.files?.[0];if(!file)return;if(file.size>1048576){error.value='Файл больше 1 МБ.';return}try{importText.value=await file.text();importConfirmed.value=false}catch{error.value='Не удалось прочитать файл.'}}
async function runImport(){
 if(!importChannel.value||!importConfirmed.value||busy.value)return
 let parsed
 try{if(new TextEncoder().encode(importText.value).length>1048576)throw Error();parsed=JSON.parse(importText.value);if(!Array.isArray(parsed.events)||!parsed.events.length||parsed.events.length>100)throw Error()}
 catch{error.value='Нужен JSON-объект с массивом events (1–100 записей, до 1 МБ).';return}
 busy.value=true;error.value='';notice.value=''
 try{const r=await post('/'+encodeURIComponent(importChannel.value.channel_id)+'/import',{events:parsed.events,confirm:true});notice.value='Импорт завершён. Новых: '+r.created+'; дубликатов: '+r.duplicates+'.';importText.value='';importConfirmed.value=false;await load()}
 catch(e){error.value=msg(e)}finally{busy.value=false}
}
async function pollSelected(){
 if(busy.value||!pollConfirmed.value||!selectedPoll.value.length||selectedPoll.value.length>5)return
 const chosen=pollable.value.filter(c=>selectedPoll.value.includes(c.channel_id))
 busy.value=true;error.value='';notice.value='';pollResults.value=[]
 try{for(const c of chosen){try{const r=await post('/'+encodeURIComponent(c.channel_id)+'/poll',{confirm:true});pollResults.value.push({id:c.channel_id,name:c.name,message:'Новых: '+r.created+', дубликатов: '+r.duplicates+(r.skipped?', пропущено: '+r.skipped:'')+(r.warning?' · '+warningText(r.warning):'')})}catch(e){pollResults.value.push({id:c.channel_id,name:c.name,message:msg(e)})}}
 notice.value='Опрос завершён. Результаты по каждому каналу выше.';pollConfirmed.value=false;await load()
 }finally{busy.value=false}
}
onMounted(load)
</script>
<style scoped src="./operations.css"></style>
<style scoped>
/* The pinned shell exposes Tailwind palette classes, not CSS custom properties.
   Keep the same palette in these scoped form controls. */
.ops-page {
  --valentina-text:#e8f0f5;
  --valentina-muted:#9aaab7;
  --valentina-border:#2a3a47;
  --valentina-bg:#0a1016;
  --valentina-surface:#141f29;
  --valentina-blue:#82aaff;
  --valentina-red:#ff7e88;
}
.ops-primary { background:#49d6c2; border-color:#49d6c2; color:#071511; }
.ops-primary:not(:disabled):hover { background:#80ead9; }
</style>
