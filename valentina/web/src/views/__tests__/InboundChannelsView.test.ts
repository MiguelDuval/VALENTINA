import {describe,it,expect,vi,beforeEach} from 'vitest'
import {mount,flushPromises} from '@vue/test-utils'
import InboundChannelsView from '../InboundChannelsView.vue'
import {apiFetch} from '../../composables/useApi'
vi.mock('../../composables/useApi',()=>({apiFetch:vi.fn()}))
const api=vi.mocked(apiFetch)
describe('inbound channels',()=>{
 beforeEach(()=>{api.mockReset()})
 it('creates paused owned channel and imports only after explicit enable and consent',async()=>{
  let channel:any=null
  api.mockImplementation(async(path,options)=>{
   if(!path)return {}
   const body=options?.body?JSON.parse(String(options.body)):null
   if(path.endsWith('/settings')){channel={...channel,enabled:body.enabled};return channel}
   if(path.endsWith('/import')){expect(body.confirm).toBe(true);expect(body.events[0].external_id).toBe('synthetic-1');channel={...channel,received_count:1};return {created:1,duplicates:0,results:[]}}
   if(options?.method==='POST'){expect(body.kind).toBe('instagram');expect(body.confirm).toBe(true);channel={channel_id:'fixture-channel',name:body.name,kind:body.kind,account:body.account,mode:body.mode,enabled:false,received_count:0};return channel}
   return {channels:channel?[channel]:[]}
  })
  const w=mount(InboundChannelsView);await flushPromises()
  await w.get('[data-test="add-channel"]').trigger('click')
  await w.get('[data-test="channel-kind"]').setValue('instagram')
  await w.get('[data-test="channel-name"]').setValue('Synthetic page')
  await w.get('[data-test="channel-account"]').setValue('fixture-page')
  expect(w.get('[data-test="channel-save"]').attributes('disabled')).toBeDefined()
  await w.get('[data-test="channel-confirm"]').setValue(true)
  await w.get('form').trigger('submit');await flushPromises()
  expect(w.text()).toContain('На паузе')
  await w.get('[data-test="channel-card"]').findAll('button').find(b=>b.text()==='Разрешить')!.trigger('click');await flushPromises()
  await w.get('[data-test="channel-card"]').findAll('button').find(b=>b.text()==='Импортировать')!.trigger('click');await flushPromises()
  await w.get('[data-test="import-text"]').setValue(JSON.stringify({events:[{external_id:'synthetic-1',request_summary:'Synthetic request'}]}))
  expect(w.get('[data-test="import-submit"]').attributes('disabled')).toBeDefined()
  await w.get('[data-test="import-confirm"]').setValue(true)
  await w.get('form').trigger('submit');await flushPromises()
  expect(w.text()).toContain('Импорт завершён. Новых: 1')
  w.unmount()
 })
})

describe('native inbound connectors',()=>{
 beforeEach(()=>{api.mockReset()})
 it('configures a mailbox, stores the secret separately and runs an explicit poll',async()=>{
  let channel:any=null
  api.mockImplementation(async(path,options)=>{
   if(!path)return {}
   const body=options?.body?JSON.parse(String(options.body)):null
   if(path.endsWith('/credential')){
    expect(body).toEqual({token:'synthetic-app-password'})
    channel={...channel,credential_configured:true}
    return {credential_configured:true}
   }
   if(path.endsWith('/settings')){
    expect(body.confirm).toBe(true)
    channel={...channel,enabled:body.enabled};return channel
   }
   if(path.endsWith('/poll')){
    expect(body).toEqual({confirm:true})
    channel={...channel,received_count:2,last_poll_status:'completed',last_poll_attempt:'2026-01-01T10:00:00Z'}
    return {created:2,duplicates:0,skipped:0,warning:'imap_more_available',results:[]}
   }
   if(options?.method==='POST'){
    expect(body.kind).toBe('email')
    expect(body.mode).toBe('imap_poll')
    expect(body.endpoint).toBe('imap.example.test')
    expect(body.account).toBe('orders@example.test')
    expect(body.token).toBeUndefined()
    channel={channel_id:'fixture-mail',name:body.name,kind:body.kind,account:body.account,endpoint:body.endpoint,mode:body.mode,enabled:false,received_count:0,credential_configured:false}
    return channel
   }
   return {channels:channel?[channel]:[]}
  })
  const w=mount(InboundChannelsView);await flushPromises()
  await w.get('[data-test="add-channel"]').trigger('click')
  await w.get('[data-test="channel-kind"]').setValue('email')
  expect((w.get('[data-test="channel-mode"]').element as HTMLSelectElement).value).toBe('imap_poll')
  await w.get('[data-test="channel-name"]').setValue('Synthetic inbox')
  await w.get('[data-test="channel-account"]').setValue('orders@example.test')
  await w.get('[data-test="channel-endpoint"]').setValue('imap.example.test')
  await w.get('[data-test="channel-confirm"]').setValue(true)
  await w.get('form').trigger('submit');await flushPromises()
  const card=w.get('[data-test="channel-card"]')
  expect(card.findAll('button').find(b=>b.text()==='Разрешить')!.attributes('disabled')).toBeDefined()
  expect((w.get('[data-test="channel-token"]').element as HTMLInputElement).type).toBe('password')
  await w.get('[data-test="channel-token"]').setValue('synthetic-app-password')
  await w.get('[data-test="save-channel-token"]').trigger('click');await flushPromises()
  expect((w.get('[data-test="channel-token"]').element as HTMLInputElement).value).toBe('')
  await card.findAll('button').find(b=>b.text()==='Разрешить')!.trigger('click');await flushPromises()
  expect(w.get('[data-test="poll-selected"]').attributes('disabled')).toBeDefined()
  await w.get('[data-test="poll-channel"]').setValue(true)
  await w.get('[data-test="poll-confirm"]').setValue(true)
  await w.get('[data-test="poll-selected"]').trigger('click');await flushPromises()
  expect(w.text()).toContain('Новых: 2')
  expect(w.text()).toContain('Есть ещё письма')
  expect(w.text()).not.toContain('synthetic-app-password')
  w.unmount()
 })
 it('offers Telegram directly and never presents the Meta placeholders as connected',async()=>{
  api.mockResolvedValue({channels:[]})
  const w=mount(InboundChannelsView);await flushPromises()
  await w.get('[data-test="add-channel"]').trigger('click')
  expect((w.get('[data-test="channel-mode"]').element as HTMLSelectElement).value).toBe('json_poll')
  await w.get('[data-test="channel-kind"]').setValue('telegram')
  expect((w.get('[data-test="channel-mode"]').element as HTMLSelectElement).value).toBe('telegram_bot')
  expect(w.find('[data-test="channel-endpoint"]').exists()).toBe(false)
  await w.get('[data-test="channel-kind"]').setValue('whatsapp')
  expect((w.get('[data-test="channel-mode"]').element as HTMLSelectElement).value).toBe('manual_import')
  expect(w.text()).toContain('Прямое подключение к API этой платформы ещё не реализовано')
  expect(w.get('[data-test="channel-mode"]').text()).not.toContain('Telegram Bot API')
  w.unmount()
 })
})
