import { describe, it, expect } from 'vitest'
import { sectionFromPath, railSectionFromPath, showChatSidebar, showContextPanel, NAV_GROUPS, NAV_ITEMS, AI_DESTINATIONS, SUPPORT_DESTINATIONS } from '../navLayout'
describe('VALENTINA navigation contract', () => {
  it('exposes business tasks before configuration', () => {
    expect(NAV_GROUPS.map(g => g.id)).toEqual(['business','intelligence','support'])
    expect(NAV_ITEMS.map(x => x.section)).toEqual(['overview','crm-research','crm-opportunities','crm-leads','crm-projects','crm-companies','crm-sources','ai','settings'])
    expect(new Set(NAV_ITEMS.map(x => x.path)).size).toBe(9)
  })
  it('retains the AI and diagnostics functions without a separate root menu entry for each', () => {
    expect(AI_DESTINATIONS.map(x => x.path)).toEqual(['/chat','/agents/workbench','/agents','/models','/workflows','/connections','/skills/installed','/memory','/inbox'])
    expect(SUPPORT_DESTINATIONS.map(x => x.path)).toEqual(['/settings/local','/about','/logs','/stats'])
    for (const item of AI_DESTINATIONS) expect(railSectionFromPath(item.path)).toBe('ai')
    for (const item of SUPPORT_DESTINATIONS) expect(railSectionFromPath(item.path)).toBe('settings')
    expect(railSectionFromPath('/agents/scout')).toBe('ai')
    expect(railSectionFromPath('/workflows/a/runs/b')).toBe('ai')
  })
  it('maps every CRM route and preserves every business path', () => {
    const paths = { opportunities: 'crm-opportunities', leads: 'crm-leads', projects: 'crm-projects', companies: 'crm-companies', sources: 'crm-sources', research: 'crm-research' }
    for (const [path, section] of Object.entries(paths)) {
      expect(sectionFromPath('/valentina/' + path)).toBe(section)
      expect(showChatSidebar('/valentina/' + path)).toBe(false)
    }
    expect(sectionFromPath('/routines')).toBe('automation')
    expect(sectionFromPath('/space/sp-1')).toBe('chat')
    expect(sectionFromPath('/valentina')).toBe('crm-opportunities')
  })
  it('keeps the active business section for detail routes and keeps agent chat layout', () => {
    expect(sectionFromPath('/')).toBe('overview')
    expect(sectionFromPath('/valentina/projects/p-1')).toBe('crm-projects')
    expect(railSectionFromPath('/valentina/opportunities/a?x=1')).toBe('crm-opportunities')
    for (const p of ['/chat','/chat/session','/space/agent']) {
      expect(showChatSidebar(p)).toBe(true)
      expect(showContextPanel(p)).toBe(true)
      expect(railSectionFromPath(p)).toBe('ai')
    }
    for (const p of [...NAV_ITEMS,...AI_DESTINATIONS,...SUPPORT_DESTINATIONS].map(x => x.path).filter(x=>x!=='/chat')) expect(showChatSidebar(p),p).toBe(false)
  })
})
