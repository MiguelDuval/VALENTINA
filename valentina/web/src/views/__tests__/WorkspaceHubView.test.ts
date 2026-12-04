import { describe, it, expect } from 'vitest'
import { shallowMount } from '@vue/test-utils'
import WorkspaceHubView from '../WorkspaceHubView.vue'
describe('task-first hubs', () => {
  it('keeps providers and agents reachable, excludes cloud and programming workspaces', () => {
    const w = shallowMount(WorkspaceHubView, { props: { kind: 'ai' }, global: { stubs: { RouterLink: true } } })
    expect(w.findAll('router-link-stub').map(x => x.attributes('to'))).toEqual(['/chat','/agents/workbench','/agents','/models','/workflows','/connections','/skills/installed','/memory','/inbox'])
  })
  it('keeps the settings, backup/license and diagnostics links', () => {
    const w = shallowMount(WorkspaceHubView, { props: { kind: 'settings' }, global: { stubs: { RouterLink: true } } })
    expect(w.findAll('router-link-stub').map(x => x.attributes('to'))).toEqual(['/settings/local','/about','/logs','/stats'])
  })
})
