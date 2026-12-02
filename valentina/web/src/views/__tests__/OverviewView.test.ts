import { describe, it, expect, vi } from 'vitest'
import { shallowMount, flushPromises } from '@vue/test-utils'
import OverviewView from '../OverviewView.vue'
import { apiFetch } from '../../composables/useApi'
vi.mock('../../composables/useApi', () => ({ apiFetch: vi.fn() }))
describe('business overview', () => {
  it('uses CRM state and real task links instead of generic agent metrics', async () => {
    vi.mocked(apiFetch).mockImplementation(async path => {
      if (path.includes('opportunities')) return { opportunities: [{}] }
      if (path.includes('leads')) return { leads: null, count: 0 }
      return { runs: [{ status: 'running' }] }
    })
    const w = shallowMount(OverviewView, { global: { stubs: { RouterLink: { template: '<a :to="to"><slot /></a>', props: ["to"] } } } })
    await flushPromises()
    expect(w.get('[data-testid="opportunities-summary"]').text()).toBe('Есть сохранённые записи')
    expect(w.get('[data-testid="leads-summary"]').text()).toBe('Пока нет записей')
    expect(w.get('[data-testid="research-summary"]').text()).toBe('Поиск выполняется')
    expect(w.findAll('a').map(x => x.attributes('to'))).toEqual(expect.arrayContaining(['/valentina/research','/valentina/sources','/valentina/opportunities','/valentina/leads','/valentina/projects','/valentina/companies']))
  })
  it('does not present a failed request as an empty database', async () => {
    vi.mocked(apiFetch).mockRejectedValue(new Error('offline'))
    const w = shallowMount(OverviewView, { global: { stubs: { RouterLink: { template: '<a :to="to"><slot /></a>', props: ["to"] } } } })
    await flushPromises()
    expect(w.get('[data-testid="leads-summary"]').text()).toBe('Не удалось загрузить данные')
    expect(w.get('[data-testid="research-summary"]').text()).toBe('Не удалось загрузить состояние поиска')
  })
})
