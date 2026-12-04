import { describe,it,expect,vi,beforeEach } from 'vitest'
import { mount,flushPromises } from '@vue/test-utils'
import { createRouter,createMemoryHistory } from 'vue-router'
import BusinessAgentsView from '../BusinessAgentsView.vue'
import { apiFetch } from '../../composables/useApi'
vi.mock('../../composables/useApi',()=>({apiFetch:vi.fn()}))
const api=vi.mocked(apiFetch)
const fixture={name:'VALENTINA-Custom-Estimator-123456abcdef',label:'Estimator',role:'custom',role_title:'Своя роль',model:'fixture-model',instructions:'Draft a scope',ready:true}
async function render(){
 const router=createRouter({history:createMemoryHistory(),routes:[{path:'/agents/workbench',component:BusinessAgentsView},{path:'/:pathMatch(.*)*',component:{template:'<div/>'}}]})
 await router.push('/agents/workbench');await router.isReady()
 const w=mount(BusinessAgentsView,{global:{plugins:[router]}});await flushPromises();return w
}
describe('business agent workbench',()=>{
 beforeEach(()=>{api.mockReset()})
 it('creates a native profile from an explicit role and preserves the advanced registry link',async()=>{
  let saved=false
  api.mockImplementation(async(path,options)=>{
   if(path?.includes('/runs'))return {runs:[]}
   if(options?.method==='POST'){
    const body=JSON.parse(String(options.body))
    expect(body.role).toBe('custom');expect(body.label).toBe('Estimator');expect(body.instructions).toBe('Draft a scope');expect(body.local_tools).toBeUndefined()
    saved=true;return fixture
   }
   return {agents:saved?[fixture]:[],default_model:'fixture-model',other_count:2}
  })
  const w=await render()
  await w.get('[data-test="create-agent"]').trigger('click')
  await w.get('input[value="custom"]').setValue(true)
  await w.get('[data-test="agent-label"]').setValue('Estimator')
  await w.get('[data-test="agent-instructions"]').setValue('Draft a scope')
  await w.get('form').trigger('submit');await flushPromises()
  expect(w.text()).toContain('Агент создан: Estimator')
  expect(w.get('[data-test="agent-card-custom"]').text()).toContain('fixture-model')
  expect(w.get('a[href="/agents"]').exists()).toBe(true)
  w.unmount()
 })
 it('requires explicit consent and saves a returned task result in history',async()=>{
  let done=false
  const run={run_id:'fixture-run',agent_name:fixture.name,role:'custom',model:'fixture-model',task:'Synthetic task',status:'completed',result:'Synthetic output',completed_at:'2026-12-04T10:00:00Z'}
  api.mockImplementation(async(path,options)=>{
   if(path?.endsWith('/run')){
    expect(JSON.parse(String(options?.body))).toMatchObject({agent_name:fixture.name,task:'Synthetic task',confirm:true})
    done=true;return {run}
   }
   if(path?.includes('/runs'))return {runs:done?[run]:[]}
   return {agents:[fixture],default_model:'fixture-model',other_count:2}
  })
  const w=await render()
  await w.get('[data-test="agent-card-custom"] button').trigger('click');await flushPromises()
  await w.get('[data-test="agent-task"]').setValue('Synthetic task')
  expect(w.get('[data-test="run-agent"]').attributes('disabled')).toBeDefined()
  await w.get('[data-test="task-confirm"]').setValue(true)
  expect(w.get('[data-test="run-agent"]').attributes('disabled')).toBeUndefined()
  await w.get('form').trigger('submit');await flushPromises()
  expect(w.text()).toContain('Synthetic output');expect(w.text()).toContain('Задача выполнена')
  w.unmount()
 })
})
