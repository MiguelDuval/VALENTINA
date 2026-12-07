import {describe,it,expect,vi,beforeEach} from 'vitest'
import {mount,flushPromises} from '@vue/test-utils'
import {createRouter,createMemoryHistory} from 'vue-router'
import PipelineView from '../PipelineView.vue'
import {apiFetch} from '../../composables/useApi'
vi.mock('../../composables/useApi',()=>({apiFetch:vi.fn()}))
const api=vi.mocked(apiFetch)
describe('business pipeline',()=>{
 beforeEach(()=>{api.mockReset()})
 it('selects only approved AI index and shows blocked original without marking it verified',async()=>{
  let done=false
  const run={run_id:'fixture',status:'partial',started_at:'2026-01-01T10:00:00Z',services:'Synthetic work',discovery_status:'completed',discovered_count:1,items:[{opportunity_id:'fixture-opp',title:'Synthetic opportunity',original_status:'blocked',original_url:'https://example.test/public/a',audit_status:'completed',assessment_status:'completed',audit_result:'Synthetic audit',assessment_result:'Synthetic fit'}]}
  api.mockImplementation(async(path,options)=>{
   if(!path)return {}
   if(path.includes('/business-agents'))return {agents:['scout','auditor','assessor'].map(role=>({name:'fixture-'+role,role,label:role,model:'fixture',ready:true}))}
   if(path.endsWith('/sources'))return {sources:[{source_id:'fixture-index',name:'Allowed index',retrieval_method:'freeserp_search',manual_run_allowed:true},{source_id:'rss',name:'RSS source',retrieval_method:'rss',manual_run_allowed:true},{source_id:'pending',name:'Pending index',retrieval_method:'brave_search',manual_run_allowed:false}]}
   if(path.includes('/opportunities'))return {opportunities:[]}
   if(options?.method==='POST'){expect(JSON.parse(String(options.body))).toMatchObject({scout:'fixture-scout',auditor:'fixture-auditor',assessor:'fixture-assessor',source_ids:['fixture-index'],confirm:true});done=true;return {run}}
   return {runs:done?[run]:[]}
  })
  const router=createRouter({history:createMemoryHistory(),routes:[{path:'/valentina/research/pipeline',component:PipelineView}]})
  await router.push('/valentina/research/pipeline');await router.isReady()
  const w=mount(PipelineView,{global:{plugins:[router]}});await flushPromises()
  expect(w.text()).toContain('Allowed index');expect(w.text()).not.toContain('RSS source');expect(w.text()).not.toContain('Pending index')
  expect(w.get('[data-test="pipeline-run"]').attributes('disabled')).toBeDefined()
  await w.get('[data-test="pipeline-confirm"]').setValue(true)
  await w.get('form').trigger('submit');await flushPromises()
  expect(w.text()).toContain('Частично выполнено');expect(w.text()).toContain('Оригинал не получен');expect(w.text()).toContain('Synthetic audit');expect(w.text()).toContain('Synthetic fit')
  expect(w.get('a[href*="publisher_url="]').exists()).toBe(true)
  w.unmount()
 })
})
