import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import SourcesView from '../SourcesView.vue'
import ResearchView from '../ResearchView.vue'
import { apiFetch } from '../../composables/useApi'
vi.mock('../../composables/useApi', () => ({ apiFetch: vi.fn() }))
const api = vi.mocked(apiFetch)
const root = '/api/v1/valentina/sources'
describe('first source onboarding', () => {
  beforeEach(() => { api.mockReset() })
  it('starts empty, fills an official template, registers pending, and approves only with explicit review', async () => {
    let saved: any = null
    api.mockImplementation(async (path, options) => {
      if (path === root && options?.method === 'POST') {
        const payload = JSON.parse(options.body as string)
        expect(payload.approval_status).toBe('pending_review')
        expect(payload.terms_reviewed_at).toBeUndefined()
        expect(payload.source_type).toBe('atom')
        saved = { ...payload, source_id: 'fixture', manual_run_allowed: false }
        return saved
      }
      if (path === root + '/fixture/approve') {
        const payload = JSON.parse(options?.body as string)
        expect(payload.approval_reason).toBeTruthy()
        expect(Number.isFinite(Date.parse(payload.terms_reviewed_at))).toBe(true)
        saved = { ...saved, approval_status: 'approved', manual_run_allowed: true }
        return { status: 'approved' }
      }
      if (path === root) return { sources: saved ? [saved] : [] }
      throw new Error('Unexpected request')
    })
    const w = mount(SourcesView)
    await flushPromises()
    expect(w.text()).toContain('Источников пока нет')
    await w.get('[data-test="starter-source"]').trigger('click')
    expect(w.get('[data-test="source-url"]').element.value).toContain('.atom')
    expect(w.get('[data-test="source-reviewed"]').element.checked).toBe(false)
    expect(api.mock.calls).toHaveLength(1)
    await w.get('[data-test="source-reviewed"]').setValue(true)
    await w.get('[data-test="source-form"]').trigger('submit')
    await flushPromises()
    expect(w.text()).toContain('Источник добавлен и разрешён')
    expect(w.get('a[href="#/valentina/research"]').exists()).toBe(true)
    w.unmount()
  })
  it('saves an unreviewed custom source without approving or fetching', async () => {
    let saved: any = null
    api.mockImplementation(async (path, options) => {
      if (path === root && options?.method === 'POST') {
        saved = { ...JSON.parse(options.body as string), source_id: 'fixture', manual_run_allowed: false }
        return saved
      }
      if (path === root) return { sources: saved ? [saved] : [] }
      throw new Error('Unexpected request')
    })
    const w = mount(SourcesView)
    await flushPromises()
    await w.get('[data-test="add-source"]').trigger('click')
    for (const [field, value] of Object.entries({ name:'Synthetic', publisher:'Example', url:'https://example.com/feed', terms:'https://example.com/terms' })) {
      await w.get('[data-test="source-' + field + '"]').setValue(value)
    }
    await w.get('[data-test="source-form"]').trigger('submit')
    await flushPromises()
    expect(w.text()).toContain('На проверке')
    expect(api.mock.calls.some(([path]) => path.endsWith('/approve'))).toBe(false)
    expect(w.find('a[href="#/valentina/research"]').exists()).toBe(false)
    w.unmount()
  })
  it('provides a real registry link when research is blocked', async () => {
    api.mockImplementation(async path => path === root ? { sources: [] } : { runs: [] })
    const w = mount(ResearchView)
    await flushPromises()
    expect(w.get('button').attributes('disabled')).toBeDefined()
    expect(w.findAll('a[href="#/valentina/sources"]').map(link => link.text()).join(" ")).toContain('Добавить источник поиска')
    w.unmount()
  })
})
