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
