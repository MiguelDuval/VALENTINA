// Optional local acceptance using the pinned web test dependency and installed Chrome or Edge.
// Usage: node scripts/test-projects-browser.mjs <VALENTINA.exe> <prepared-web-root>
// No dependencies are installed; all records and the isolated profile are synthetic.
import { createRequire } from 'node:module'
import { spawn } from 'node:child_process'
import { mkdtemp, mkdir, writeFile, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { resolve, join } from 'node:path'
import { createServer } from 'node:net'
import { createServer as createModelServer } from 'node:http'
import assert from 'node:assert/strict'

const [executable, webRoot] = process.argv.slice(2)
if (!executable || !webRoot) throw new Error('Expected executable and prepared web root')
const require = createRequire(join(resolve(webRoot), 'package.json'))
const { chromium } = require('@playwright/test')
const profile = await mkdtemp(join(tmpdir(), 'valentina-project-browser-'))
const portProbe = createServer()
await new Promise(resolve => portProbe.listen(0, '127.0.0.1', resolve))
const port = portProbe.address().port
await new Promise(resolve => portProbe.close(resolve))
const base = `http://127.0.0.1:${port}`
// Isolated deterministic inference server. No real API key, network provider
// or owner profile is used. It exercises the compiled runtime's native cache
// and SSE parser, rather than mocking the browser API.
const modelRequests=[]
const modelServer=createModelServer(async(req,res)=>{
  if(req.method==='POST' && req.url.endsWith('/chat/completions')){
    let input=''
    for await(const chunk of req) input+=chunk
    const body=JSON.parse(input);modelRequests.push(body)
    const result='Synthetic model recommendation (fixture only).'
    res.writeHead(200,{'Content-Type':'text/event-stream','Cache-Control':'no-cache'})
    res.write('data: '+JSON.stringify({choices:[{delta:{content:result}}]})+'\n\n')
    res.write('data: '+JSON.stringify({choices:[{delta:{},finish_reason:'stop'}]})+'\n\n')
    res.end('data: [DONE]\n\n')
  }else if(req.method==='GET'){
    res.writeHead(200,{'Content-Type':'application/json'})
    res.end(JSON.stringify({data:[{id:'synthetic-model',object:'model'}],models:[]}))
  }else{res.writeHead(404);res.end()}
})
await new Promise(resolve=>modelServer.listen(0,'127.0.0.1',resolve))
const modelEndpoint='http://127.0.0.1:'+modelServer.address().port+'/v1'
await mkdir(join(profile, '.huginn'))
await mkdir(join(profile, 'roaming'))
await mkdir(join(profile, 'local'))
await writeFile(join(profile, '.huginn/config.json'), JSON.stringify({version:13,reasoner_model:'synthetic-model',backend:{type:'external',provider:'custom',endpoint:modelEndpoint},web_ui:{enabled:true,port,auto_open:false,bind:'127.0.0.1'},scheduler_enabled:false,tools_enabled:false,git_stage_on_write:false,mcp_servers:[]}))
const server = spawn(resolve(executable), ['-no-tray','serve','--foreground'], {
  cwd:profile, windowsHide:true, stdio:'ignore',
  env:{...process.env,USERPROFILE:profile,HOME:profile,HUGINN_HOME:profile,APPDATA:join(profile,'roaming'),LOCALAPPDATA:join(profile,'local'),NVIDIA_NIM_API_KEY:'',VALENTINA_INTAKE_HMAC_SECRET:''},
})
let browser
try {
  let ready=false
  for(let attempt=0;attempt<40;attempt++) {
    try { ready=(await fetch(base+'/api/v1/valentina/health')).ok } catch {}
    if(ready) break
    if(server.exitCode !== null) throw new Error('Test runtime exited')
    await new Promise(resolve=>setTimeout(resolve,250))
  }
  assert(ready,'runtime ready')
  const {token}=await (await fetch(base+'/api/v1/token')).json()
  const api=async(path,body)=>{
    const response=await fetch(base+'/api/v1/valentina'+path,{method:body?'POST':'GET',headers:{Authorization:`Bearer ${token}`,'Content-Type':'application/json'},body:body?JSON.stringify(body):undefined})
    assert(response.ok,`synthetic API request failed: ${path}, ${response.status}`)
    return response.json()
  }
  let lead
  browser=await chromium.launch({channel:process.env.VALENTINA_BROWSER_CHANNEL || 'msedge',headless:true})
  const page=await browser.newPage({viewport:{width:1440,height:1000}})
  const pageErrors=[]
  page.on('pageerror',error=>pageErrors.push(error.message))
  await page.route('**/*',route=>new URL(route.request().url()).origin===base?route.continue():route.abort())
  await page.goto(base+'/#/')
  await page.getByRole('heading',{name:'Рабочий центр',exact:true}).waitFor()
  const nav = page.locator('[data-testid="icon-rail"] button[data-testid^="rail-"]')
  assert.deepEqual(await nav.evaluateAll(items=>items.map(x=>x.getAttribute('aria-label'))), [
    'Главная','Поиск заказов','Найденные заказы','Входящие заявки','Проекты и сметы','Компании','Источники поиска','ИИ и автоматизация','Настройки'
  ])
  await page.getByRole('link',{name:'Настроить источники',exact:true}).click()
  await page.getByText('Источников пока нет.',{exact:false}).waitFor()
  await page.locator('[data-test="starter-source"]').click()
  assert.match(await page.locator('[data-test="source-url"]').inputValue(),/\.atom$/)
  assert.equal(await page.locator('[data-test="source-reviewed"]').isChecked(),false)
  await page.getByRole('button',{name:'Отмена',exact:true}).click()
  await page.locator('[data-test="add-source"]').click()
  for (const [field,value] of Object.entries({name:'Synthetic browser feed',publisher:'Example',url:'https://example.com/feed.xml',terms:'https://example.com/terms'})) {
    await page.locator('[data-test="source-'+field+'"]').fill(value)
  }
  await page.locator('[data-test="source-reviewed"]').check()
  await page.locator('[data-test="source-reason"]').fill('Synthetic explicit public feed review')
  await page.locator('[data-test="source-save"]').click()
  await page.getByRole('status').filter({hasText:'Источник добавлен и разрешён'}).waitFor()
  await page.reload()
  await page.locator('[data-test="source-card"]').filter({hasText:'Synthetic browser feed'}).waitFor()
  const sourceRegistry=await api('/sources')
  assert.equal(sourceRegistry.count,1)
  assert.equal(sourceRegistry.sources[0].manual_run_allowed,true)
  await page.getByRole('link',{name:/Перейти к поиску \(1\)/}).click()
  await page.getByRole('heading',{name:'Поиск заказов',exact:true}).waitFor()
  const start=page.getByRole('button',{name:'Запустить исследование',exact:true})
  await start.waitFor()
  await page.waitForFunction(()=>Array.from(document.querySelectorAll('button')).some(x=>x.textContent.trim()==='Запустить исследование' && !x.disabled))
  console.log('VALENTINA_FIRST_SOURCE_BROWSER=PASS (empty registry, starter preview, custom form, approval, persistence, search enabled; no external fetch)')
  await page.getByRole('button',{name:'ИИ и автоматизация',exact:true}).click()
  for (const route of ['/chat','/agents/workbench','/agents','/models','/workflows','/connections','/skills/installed','/memory','/inbox']) {
    assert.equal(await page.locator('a[href="#'+route+'"]').count(),1,'AI destination '+route)
  }
  await page.getByRole('button',{name:'Настройки',exact:true}).click()
  await page.getByRole('link',{name:/Резервная копия и лицензии/}).waitFor()
  console.log('VALENTINA_TASK_FIRST_BROWSER=PASS (nine business-first destinations, AI and settings hubs)')
  // Native persisted profiles, not simulated business cards.
  await page.getByRole('button',{name:'ИИ и автоматизация',exact:true}).click()
  await page.locator('a[href="#/agents/workbench"]').click()
  await page.getByRole('heading',{name:'Рабочие агенты',exact:true}).waitFor()
  await page.locator('[data-test="create-agent"]').click()
  await page.locator('[data-test="agent-label"]').fill('Synthetic-Scout')
  await page.locator('[data-test="agent-model"]').fill('synthetic-model')
  await page.locator('[data-test="agent-instructions"]').fill('Synthetic scope for fixture only.')
  await page.locator('[data-test="save-agent"]').click()
  await page.getByRole('status').filter({hasText:'Агент создан'}).waitFor()
  const profile=(await api('/business-agents')).agents[0]
  assert.equal(profile.role,'scout')
  assert.equal(profile.model,'synthetic-model')
  const nativeResponse=await fetch(base+'/api/v1/agents/'+encodeURIComponent(profile.name),{headers:{Authorization:'Bearer '+token}})
  assert(nativeResponse.ok)
  const native=await nativeResponse.json()
  assert.equal(native.system_prompt,'Synthetic scope for fixture only.')
  assert.equal((native.local_tools||[]).length,0)
  assert.equal((native.toolbelt||[]).length,0)
  assert.equal(native.memory_enabled,false)
  assert.equal(Boolean(native.heartbeat_enabled),false)
  await page.reload()
  await page.locator('[data-test="agent-card-scout"]').waitFor()
  await page.locator('[data-test="agent-card-scout"] a').filter({hasText:'Запустить поиск'}).click()
  await page.getByRole('heading',{name:'Поиск заказов',exact:true}).waitFor()
  await page.waitForFunction(()=>document.querySelector('select')?.value.startsWith('VALENTINA-Scout-'))
  assert(await page.getByRole('button',{name:'Запустить исследование',exact:true}).isDisabled(),'scout cannot claim AI run with only RSS')
  await page.goto(base+'/#/agents/workbench')
  await page.locator('[data-test="create-agent"]').click()
  await page.locator('input[value="custom"]').check()
  await page.locator('[data-test="agent-label"]').fill('Synthetic-Analyst')
  await page.locator('[data-test="agent-instructions"]').fill('Synthetic analysis only')
  await page.locator('[data-test="save-agent"]').click()
  await page.getByRole('status').filter({hasText:'Агент создан: Synthetic-Analyst'}).waitFor()
  await page.locator('[data-test="agent-card-custom"] button').click()
  await page.locator('[data-test="agent-task"]').fill('Synthetic task: draft a scope')
  assert(await page.locator('[data-test="run-agent"]').isDisabled())
  await page.locator('[data-test="task-confirm"]').check()
  await page.locator('[data-test="run-agent"]').click()
  await page.getByRole('status').filter({hasText:'Задача выполнена'}).waitFor()
  const runs=await api('/business-agents/runs')
  assert.equal(runs.runs.length,1)
  assert.equal(runs.runs[0].result,'Synthetic model recommendation (fixture only).')
  const call=modelRequests.find(r=>JSON.stringify(r.messages).includes('Synthetic task: draft a scope'))
  assert(call,'real compiled executor must invoke the fixture model')
  assert.equal(call.model,'synthetic-model')
  assert.equal((call.tools||[]).length,0,'business execution must expose no model tools')
  assert(JSON.stringify(call.messages).includes('Synthetic analysis only'))
  await page.reload()
  await page.getByText('Synthetic task: draft a scope',{exact:true}).waitFor()
  for(const [method,path] of [['GET','/business-agents'],['POST','/business-agents'],['POST','/business-agents/run'],['GET','/business-agents/runs']]){
    const unauth=await fetch(base+'/api/v1/valentina'+path,{method,headers:{'Content-Type':'application/json'},...(method==='POST'?{body:'{}'}:{})})
    assert.equal(unauth.status,401,'new agent route requires local auth')
  }
  console.log('VALENTINA_BUSINESS_AGENT_BROWSER=PASS (native profile creation/readback, no tool grants, reload, named scout selection, deterministic-source guard, custom task via local SSE model, consent, persisted task history, auth)')

  // Isolated browser acceptance: real persisted company, duplicate rejection,
  // multi-page data, wheel scrolling and reachability in a laptop-sized viewport.
  await page.setViewportSize({width:1366,height:650})
  await page.getByRole('button',{name:'Компании',exact:true}).click()
  await page.locator('[data-test="add-company"]').click()
  await page.locator('[data-test="company-name"]').fill('Synthetic browser company')
  await page.locator('[data-test="company-website"]').fill('https://example.com')
  await page.locator('[data-test="company-city"]').fill('Valencia')
  await page.locator('[data-test="company-tags"]').fill('Renovation, painting')
  await page.locator('[data-test="company-notes"]').fill('Synthetic company notes')
  await page.locator('[data-test="save-company"]').click()
  await page.getByRole('status').filter({hasText:'Компания добавлена'}).waitFor()
  await page.reload()
  await page.getByText('Synthetic browser company',{exact:true}).waitFor()
  const registry=await api('/companies')
  assert.equal(registry.count,1)
  const company=registry.companies[0]
  assert.equal(company.domain,'example.com')
  await page.locator('[data-test="add-company"]').click()
  await page.locator('[data-test="company-name"]').fill('synthetic browser company')
  await page.locator('[data-test="save-company"]').click()
  await page.getByRole('alert').filter({hasText:'уже существует'}).waitFor()
  await page.getByRole('button',{name:'Отмена',exact:true}).click()
  assert.equal((await api('/companies')).count,1)
  for(let i=0;i<27;i++) {
    await api('/opportunities',{title:'Synthetic opportunity '+i,summary:'Synthetic fixture only; no actual public source or order.',opportunity_type:'direct_request',status:'candidate',demand_evidence_type:'unknown',source_evidence_ids:['synthetic-evidence-'+i]})
    await api('/leads',{request_summary:'Synthetic page lead '+i,inbound_channel:'manual',privacy_notice:true})
  }
  async function wheelScroll(root){
    await root.waitFor()
    const before=await root.evaluate(x=>({client:x.clientHeight,scroll:x.scrollHeight,overflow:getComputedStyle(x).overflowY}))
    assert(before.scroll>before.client,'test requires content larger than viewport')
    assert(['auto','scroll'].includes(before.overflow),'page must support vertical scrolling')
    const bounds=await root.boundingBox()
    await page.mouse.move(bounds.x+bounds.width/2,bounds.y+bounds.height/2)
    await page.mouse.wheel(0,2000)
    await page.waitForFunction(()=>document.querySelector('.valentina-page')?.scrollTop>0)
  }
  await page.getByRole('button',{name:'Найденные заказы',exact:true}).click()
  await page.locator('.valentina-opportunity-card').first().waitFor()
  assert.equal(await page.locator('.valentina-opportunity-card').count(),25)
  await wheelScroll(page.locator('.valentina-page'))
  await page.getByRole('button',{name:'Далее',exact:true}).last().click()
  await page.waitForFunction(()=>document.querySelectorAll('.valentina-opportunity-card').length===2)
  assert.equal(await page.locator('.valentina-page').evaluate(x=>x.scrollTop),0)
  await page.getByRole('button',{name:'Назад',exact:true}).first().click()
  await page.waitForFunction(()=>document.querySelectorAll('.valentina-opportunity-card').length===25)
  await page.locator('.valentina-opportunity-card').first().click()
  await page.getByRole('heading',{name:'Доказательства и первоисточники'}).waitFor()
  await wheelScroll(page.locator('.valentina-page'))
  await page.getByRole('button',{name:'Входящие заявки',exact:true}).click()
  await page.locator('.valentina-lead-card').first().waitFor()
  assert.equal(await page.locator('.valentina-lead-card').count(),25)
  await wheelScroll(page.locator('.valentina-page'))
  await page.getByRole('button',{name:'Далее',exact:true}).last().click()
  await page.waitForFunction(()=>document.querySelectorAll('.valentina-lead-card').length===2)
  await page.getByRole('button',{name:'Добавить заявку',exact:true}).click()
  await page.locator('#lead-summary').fill('Synthetic browser renovation')
  await page.locator('#lead-channel').fill('manual')
  await page.locator('#lead-company').selectOption(company.company_id)
  await page.locator('#lead-consent').check()
  await page.getByRole('button',{name:'Создать заявку',exact:true}).click()
  await page.getByText('Заявка "Synthetic browser renovation" создана.',{exact:true}).waitFor()
  lead=(await api('/leads?limit=100')).leads.find(l=>l.request_summary==='Synthetic browser renovation')
  assert(lead && lead.company_id===company.company_id,'manual lead must retain company')
  for(const status of ['triage','qualified']) await api('/review-decisions',{entity_type:'inbound_lead',entity_id:lead.lead_id,new_status:status,decision_reason:'Synthetic human browser acceptance'})
  // Companies are also scrollable with a full registry.
  for(let i=0;i<15;i++) await api('/companies',{name:'Synthetic company '+i})
  await page.getByRole('button',{name:'Компании',exact:true}).click()
  await page.getByText('Synthetic company 14',{exact:true}).waitFor()
  await wheelScroll(page.locator('.valentina-page'))
  await page.setViewportSize({width:1440,height:1000})
  console.log('VALENTINA_CRM_USABILITY=PASS (company create, reload, duplicate, list scroll, opportunities scroll and pagination, detail scroll, lead scroll and pagination, lead-company link)')
  await page.goto(base+'/#/valentina/leads?lead='+lead.lead_id)
  await page.getByRole('link',{name:'Создать проект из заявки'}).click()
  await page.locator('[data-test="project-title"]').fill('Synthetic browser project')
  assert.equal(await page.getByLabel('Компания (необязательно)').inputValue(),company.company_id,'lead company copied to project form')
  await page.getByRole('button',{name:'Создать проект',exact:true}).click()
  await page.getByRole('heading',{name:'Synthetic browser project',exact:true}).waitFor()
  const projectID=new URL(page.url()).hash.split('/').pop()
  assert.equal((await api('/projects/'+projectID)).company_id,company.company_id)
  await page.getByRole('button',{name:'В работе',exact:true}).click()
  await page.getByRole('heading',{name:'Состояние: В работе'}).waitFor()
  await page.locator('[data-test="line-name"]').fill('Synthetic labor')
  await page.getByLabel('Количество',{exact:true}).fill('1,500')
  await page.locator('[data-test="line-price"]').fill('1,01')
  await page.getByLabel('IVA в процентах').fill('21')
  await page.locator('[data-test="add-line"]').click()
  await page.getByLabel('Вид позиции').nth(1).selectOption('material')
  await page.locator('[data-test="line-name"]').nth(1).fill('Synthetic material')
  await page.locator('[data-test="line-price"]').nth(1).fill('1')
  await page.getByLabel('IVA в процентах').nth(1).fill('10')
  await page.locator('[data-test="preview-estimate"]').click()
  await page.getByText('Итого:',{exact:false}).waitFor()
  assert((await page.locator('.totals').textContent()).includes('2,94'))
  await page.getByRole('button',{name:'Сохранить ревизию 1',exact:true}).click()
  await page.getByText('Ревизия 1 · Черновик · 2,94 €',{exact:true}).click()
  await page.getByRole('button',{name:'Утвердить эту ревизию'}).click()
  await page.getByText('Ревизия 1 · Утверждена · 2,94 €',{exact:true}).waitFor()
  await page.getByRole('button',{name:'Взять за основу'}).click()
  await page.locator('[data-test="line-price"]').first().fill('2')
  await page.locator('[data-test="preview-estimate"]').click()
  await page.getByRole('button',{name:'Сохранить ревизию 2',exact:true}).click()
  await page.getByText('Ревизия 2 · Черновик · 4,73 €',{exact:true}).waitFor()
  await page.locator('[data-test="document-name"]').fill('Synthetic estimate record')
  await page.getByLabel('Ревизия сметы',{exact:true}).selectOption({label:'Ревизия 1'})
  await page.getByRole('button',{name:'Добавить запись',exact:true}).click()
  await page.getByText('Synthetic estimate record',{exact:true}).waitFor()
  await page.reload()
  await page.getByText('Synthetic estimate record',{exact:true}).waitFor()
  const history=await api('/projects/'+projectID+'/estimates')
  assert.equal(history.estimates.length,2)
  assert.equal(history.estimates[1].total_cents,294)
  assert.equal(history.estimates[1].status,'approved')
  const original=await api('/leads/'+lead.lead_id)
  assert.equal((original.lead||original).status,'qualified')
  await page.getByRole('link',{name:lead.lead_id,exact:true}).click()
  await page.getByRole('link',{name:'Открыть проект',exact:true}).waitFor()
  await page.getByRole('button',{name:'Настройки',exact:true}).click()
  await page.getByRole('link',{name:/Резервная копия и лицензии/}).click()
  await page.getByRole('heading',{name:'Лицензии',exact:true}).waitFor()
  await page.locator('pre').filter({hasText:'Business Source License'}).waitFor()
  await page.locator('[data-test="third-party-inventory"]').click()
  const noticeReport=page.locator('[data-test="third-party-notices"]')
  await noticeReport.filter({hasText:'DEPENDENCY INDEX'}).waitFor()
  assert.match(await noticeReport.textContent(), /ENTRIES=\d+ REVIEW_REQUIRED=\d+ UNIQUE_NOTICE_TEXTS=\d+/)
  const backupButton=page.getByRole('button',{name:'Скачать копию CRM',exact:true})
  assert.equal(await backupButton.isDisabled(),true)
  await page.getByRole('checkbox').check()
  const downloadPromise=page.waitForEvent('download')
  await backupButton.click()
  const download=await downloadPromise
  assert.equal(download.suggestedFilename(),'VALENTINA-CRM.sqlite')
  await page.getByRole('status').filter({hasText:'Копия подготовлена'}).waitFor()
  // Enter the connector hub via the actual leads-page CTA, not a deep link.
  await page.goto(base+'/#/valentina/leads')
  const sourcesCTA=page.locator('[data-test="inbound-channels-link"]')
  await sourcesCTA.waitFor({state:'visible'})
  const colors=await sourcesCTA.evaluate(el=>{
    const style=getComputedStyle(el)
    const luminance=color=>{
      const channels=color.match(/[\d.]+/g).slice(0,3).map(Number).map(v=>{v/=255;return v<=0.04045?v/12.92:((v+0.055)/1.055)**2.4})
      return channels[0]*0.2126+channels[1]*0.7152+channels[2]*0.0722
    }
    const a=luminance(style.color),b=luminance(style.backgroundColor)
    return {bg:style.backgroundColor,ratio:(Math.max(a,b)+0.05)/(Math.min(a,b)+0.05),height:el.getBoundingClientRect().height}
  })
  assert.notEqual(colors.bg,'rgba(0, 0, 0, 0)')
  assert(colors.ratio>=4.5 && colors.height>=44,'source settings CTA must have readable contrast and a sufficient target')
  await sourcesCTA.click()
  await page.getByRole('heading',{name:'Источники входящих заявок',exact:true}).waitFor()
  await page.locator('[data-test="back-to-leads"]').click()
  await sourcesCTA.waitFor()
  await sourcesCTA.click()
  await page.locator('[data-test="add-channel"]').waitFor()
  console.log('VALENTINA_INBOUND_NAVIGATION=PASS (visible contrast, click, return, reopen)')
  await page.locator('[data-test="add-channel"]').click()
  await page.locator('[data-test="channel-kind"]').selectOption('instagram')
  await page.locator('[data-test="channel-name"]').fill('Synthetic inbound account')
  await page.locator('[data-test="channel-account"]').fill('fixture-account')
  assert(await page.locator('[data-test="channel-save"]').isDisabled())
  await page.locator('[data-test="channel-confirm"]').check()
  await page.locator('[data-test="channel-save"]').click()
  const card=page.locator('[data-test="channel-card"]').filter({hasText:'Synthetic inbound account'})
  await card.getByText('На паузе',{exact:true}).waitFor()
  await card.getByRole('button',{name:'Разрешить',exact:true}).click()
  await card.getByText('Разрешён',{exact:true}).waitFor()
  const envelope={events:[{external_id:'browser-fixture-001',request_summary:'Synthetic inbound repair request'}]}
  for(const [created,duplicates] of [[1,0],[0,1]]){
    await card.getByRole('button',{name:'Импортировать',exact:true}).click()
    await page.locator('[data-test="import-text"]').fill(JSON.stringify(envelope))
    await page.locator('[data-test="import-confirm"]').check()
    await page.locator('[data-test="import-submit"]').click()
    await page.getByRole('status').filter({hasText:'Новых: '+created+'; дубликатов: '+duplicates}).waitFor()
  }
  await page.reload()
  await card.getByText('Synthetic inbound account',{exact:true}).waitFor()
  const channel=(await api('/inbound-channels')).channels.find(c=>c.account==='fixture-account')
  assert.equal(channel.received_count,1)
  await card.getByRole('link',{name:'Заявки канала →'}).click()
  await page.locator('.valentina-lead-card').filter({hasText:'Synthetic inbound repair request'}).waitFor()
  assert.equal(await page.locator('.valentina-lead-card').count(),1)
  assert.equal((await api('/leads?channel_id='+channel.channel_id)).leads.length,1)
  // Native connector setup through compiled UI/API, without real credentials,
  // keychain writes, outbound connections or access to the owner's profile.
  await page.goto(base+'/#/valentina/leads/channels')
  for(const [kind,mode,name,account,endpoint,button] of [
    ['telegram','telegram_bot','Synthetic bot','@fixture_inquiries_bot','','Подключить Telegram'],
    ['email','imap_poll','Synthetic mail','inquiries@example.invalid','imap.example.invalid','Подключить почту'],
    ['website','json_poll','Synthetic site','example.invalid','https://example.invalid/inquiries','Подключить сайт']
  ]){
    await page.getByRole('button',{name:button,exact:true}).click()
    assert.equal(await page.locator('[data-test="channel-kind"]').inputValue(),kind)
    assert.equal(await page.locator('[data-test="channel-mode"]').inputValue(),mode)
    await page.locator('[data-test="channel-name"]').fill(name)
    await page.locator('[data-test="channel-account"]').fill(account)
    if(endpoint) await page.locator('[data-test="channel-endpoint"]').fill(endpoint)
    await page.locator('[data-test="channel-confirm"]').check()
    await page.locator('[data-test="channel-save"]').click()
    const native=page.locator('[data-test="channel-card"]').filter({hasText:name})
    await native.getByText('На паузе',{exact:true}).waitFor()
    assert(await native.getByRole('button',{name:'Разрешить',exact:true}).isDisabled())
    assert.equal(await native.locator('[data-test="channel-token"]').getAttribute('type'),'password')
    const persisted=(await api('/inbound-channels')).channels.find(c=>c.account===account)
    assert.equal(persisted.mode,mode)
    assert.equal(persisted.enabled,false)
    assert.equal(persisted.credential_configured,false)
  }
  await page.reload()
  await page.getByRole('heading',{name:'Synthetic mail',exact:true}).waitFor()
  assert.equal((await api('/inbound-channels')).channels.length,4)
  console.log('VALENTINA_NATIVE_CHANNEL_SETUP_BROWSER=PASS (Telegram/IMAP/website creation, pause, credential gate, reload; no live account)')
  await page.goto(base+'/#/valentina/research/pipeline')
  await page.getByRole('heading',{name:'Рабочая цепочка заказов',exact:true}).waitFor()
  assert(await page.locator('[data-test="pipeline-run"]').isDisabled())
  assert.equal((await api('/pipeline-runs')).runs.length,0)
  for(const path of ['/pipeline-runs','/inbound-channels']){
    assert.equal((await fetch(base+'/api/v1/valentina'+path)).status,401)
  }
  console.log('VALENTINA_CHANNEL_PIPELINE_BROWSER=PASS (channel setup, enable, import, durable duplicate prevention, reload, filter, pipeline page, auth)')
  assert.deepEqual(pageErrors,[],'no browser JavaScript errors')
  console.log('VALENTINA_PROJECT_BROWSER=PASS (lead link, create, status, two-line cents/VAT, approve, revise, metadata, reload, original lead, no page errors)')
} finally {
  await browser?.close()
  modelServer.closeAllConnections();await new Promise(resolve=>modelServer.close(resolve))
  if(server.exitCode===null) { server.kill(); await new Promise(resolve=>server.once('exit',resolve)) }
  // Only the unique synthetic profile created by mkdtemp above is removed.
  await rm(profile,{recursive:true,force:true,maxRetries:5,retryDelay:200})
}
