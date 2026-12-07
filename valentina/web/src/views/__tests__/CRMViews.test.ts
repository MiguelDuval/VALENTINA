import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import realRouter from '../../router'
import OpportunitiesView from '../OpportunitiesView.vue'
import OpportunityDetailView from '../OpportunityDetailView.vue'
import LeadsView from '../LeadsView.vue'
import InboundChannelsView from '../InboundChannelsView.vue'
import PipelineView from '../PipelineView.vue'
import CompaniesView from '../CompaniesView.vue'
import SourcesView from '../SourcesView.vue'
import ResearchView from '../ResearchView.vue'
import ProjectsView from '../ProjectsView.vue'
import { apiFetch } from '../../composables/useApi'

// Vitest hoists vi.mock() above normal module declarations; keep its factory dependencies in vi.hoisted().
const { apiFetchMock, baseMock } = vi.hoisted(() => {
  const baseMock = async (path: string) => {
    if (path.includes('/opportunities')) return { opportunities: [], count: 0 }
    if (path.includes('/leads')) return { leads: [], count: 0 }
    if (path.includes('/companies')) return { companies: [], count: 0 }
    if (path.includes('/sources')) return { sources: [], count: 0 }
    if (path.includes('/research-runs')) return { runs: [], count: 0 }
    return {}
  }
  return { apiFetchMock: vi.fn(baseMock), baseMock }
})

vi.mock('../../composables/useApi', () => ({
  apiFetch: apiFetchMock,
}))

const mockedApiFetch = vi.mocked(apiFetch)

const expectedRoutes: { path: string; component: object }[] = [
  { path: '/valentina/opportunities/:id', component: OpportunityDetailView },
  { path: '/valentina/opportunities', component: OpportunitiesView },
  { path: '/valentina/leads', component: LeadsView },
  { path: '/valentina/leads/channels', component: InboundChannelsView },
  { path: '/valentina/companies', component: CompaniesView },
  { path: '/valentina/sources', component: SourcesView },
  { path: '/valentina/research', component: ResearchView },
  { path: '/valentina/research/pipeline', component: PipelineView },
  { path: '/valentina/projects/:id?', component: ProjectsView },
]

describe('CRM Routes (real application router)', () => {
  it('registers all nine CRM routes under /valentina/', () => {
    const routes = realRouter.getRoutes()
    for (const expected of expectedRoutes) {
      const route = routes.find(r => r.path === expected.path)
      expect(route).toBeDefined()
      expect(route?.components?.default).toBe(expected.component)
    }
  })

  it('preserves useful AI routes and redirects removed cloud and marketplace screens', () => {
    const routes = realRouter.getRoutes()
    const huginnPaths = [
      '/chat/:sessionId?', '/space/:spaceId', '/agents/workbench', '/agents/:agentName?', '/models/:provider?',
      '/connections', '/settings', '/logs', '/stats', '/inbox', '/memory',
      '/routines', '/workflows/:id?', '/ai', '/settings/local', '/skills/:tab?',
    ]
    for (const p of huginnPaths) {
      expect(routes.find(r => r.path === p)).toBeDefined()
    }
    expect(routes.find(r => r.path === '/cloud/:pathMatch(.*)*')?.redirect).toBe('/settings')
    expect(routes.find(r => r.path === '/skills/browse')?.redirect).toBe('/skills/installed')
  })

  it('has root redirect to /overview', () => {
    const routes = realRouter.getRoutes()
    const root = routes.find(r => r.path === '/')
    expect(root).toBeDefined()
    expect(root?.redirect).toBe('/overview')
  })

  it('has catch-all at the end', () => {
    const routes = realRouter.getRoutes()
    const last = routes[routes.length - 1]
    expect(last.path).toBe('/:pathMatch(.*)*')
  })

  it('does not catch CRM routes with catch-all', () => {
    const routes = realRouter.getRoutes()
    const crmPaths = routes.filter(r => r.path.startsWith('/valentina/')).map(r => r.path)
    expect(crmPaths).toHaveLength(9)
    for (const p of crmPaths) {
      expect(p).toMatch(/\/valentina\/(opportunities(?:\/:id)?|projects\/:id\?|leads(?:\/channels)?|companies|sources|research(?:\/pipeline)?)$/)
    }
    const catchAll = routes.find(r => r.path === '/:pathMatch(.*)*')
    expect(catchAll).toBeDefined()
    const catchAllIndex = routes.indexOf(catchAll!)
    for (const p of crmPaths) {
      const idx = routes.indexOf(routes.find(r => r.path === p)!)
      expect(idx).toBeLessThan(catchAllIndex)
    }
  })
})

// Mount tests use the real application router.
const mountRouter = realRouter
