/** Route → layout mapping for the Vue shell.
 *
 * Chat / space / DM stay a three-column layout:
 *   icon rail + company/channel/DM sidebar + main pane.
 *
 * Every other top-level surface (stats, logs, settings, people, plugins,
 * workflows, activity, analytics, …) is two-column: icon rail + full-width main.
 * The company/channel/DM rail is chat-only.
 */

export type AppSection =
  | 'overview'
  | 'chat'
  | 'agents'
  | 'memory'
  | 'models'
  | 'automation'
  | 'connections'
  | 'skills'
  | 'stats'
  | 'settings'
  | 'about'
  | 'logs'
  | 'inbox'
  | 'cloud'
  | 'crm-opportunities'
  | 'crm-leads'
  | 'crm-companies'
  | 'crm-sources'
  | 'crm-research'
  | string

/** First path segment, with aliases folded onto the icon-rail section. */
export function sectionFromPath(path: string): AppSection {
  const raw = (path.split('?')[0] || '').trim()
  const seg = (raw.replace(/^#/, '').split('/').filter(Boolean)[0] || 'overview').toLowerCase()
  if (seg === 'routines' || seg === 'workflows') return 'automation'
  if (seg === 'space') return 'chat'
  if (seg === 'valentina') {
    const second = (raw.replace(/^#/, '').split('/').filter(Boolean)[1] || '').toLowerCase()
    switch (second) {
      case 'opportunities': return 'crm-opportunities'
      case 'leads': return 'crm-leads'
      case 'projects': return 'crm-projects'
      case 'companies': return 'crm-companies'
      case 'sources': return 'crm-sources'
      case 'research': return 'crm-research'
    }
    return 'crm-opportunities'
  }
  return seg
}

/** Company / channel / DM sidebar — chat, space, and the / chat landing only. */
export function showChatSidebar(path: string): boolean {
  return sectionFromPath(path) === 'chat'
}

/** Context column (Column 2). Same as the chat sidebar: chat-only. */
export function showContextPanel(path: string): boolean {
  return showChatSidebar(path)
}

/** Top-level app surfaces that must not show the company/channel/DM rail. */
export const TOP_LEVEL_SECTIONS: readonly string[] = [
  'overview',
  'ai',
  'stats',        // analytics
  'logs',
  'settings',
  'about',
  'agents',       // people
  'connections',  // plugins
  'skills',       // plugins / skill library
  'automation',   // workflows
  'inbox',        // activity
  'models',
  'memory',
  'cloud',
  'crm-opportunities',
  'crm-leads',
  'crm-projects',
  'crm-companies',
  'crm-sources',
  'crm-research',
]

export type NavGroupId = 'business' | 'intelligence' | 'support'
export interface RailNavItem { section: string; label: string; path: string; icon: string }
export interface RailNavGroup { id: NavGroupId; items: readonly RailNavItem[] }

export const NAV_GROUPS: readonly RailNavGroup[] = [
  { id: 'business', items: [
    { section: 'overview', label: 'Главная', path: '/overview', icon: 'overview' },
    { section: 'crm-research', label: 'Поиск заказов', path: '/valentina/research', icon: 'search' },
    { section: 'crm-opportunities', label: 'Найденные заказы', path: '/valentina/opportunities', icon: 'crm' },
    { section: 'crm-leads', label: 'Входящие заявки', path: '/valentina/leads', icon: 'inbox' },
    { section: 'crm-projects', label: 'Проекты и сметы', path: '/valentina/projects', icon: 'crm' },
    { section: 'crm-companies', label: 'Компании', path: '/valentina/companies', icon: 'crm' },
    { section: 'crm-sources', label: 'Источники поиска', path: '/valentina/sources', icon: 'connections' },
  ] },
  { id: 'intelligence', items: [
    { section: 'ai', label: 'ИИ и автоматизация', path: '/ai', icon: 'models' },
  ] },
  { id: 'support', items: [
    { section: 'settings', label: 'Настройки', path: '/settings', icon: 'settings' },
  ] },
]
export const NAV_ITEMS = NAV_GROUPS.flatMap(g => [...g.items])

export const AI_DESTINATIONS = [
  { path: '/chat', title: 'Ассистент', description: 'Диалог с агентами и история работы.' },
  { path: '/agents/workbench', title: 'Рабочие агенты', description: 'Создание разведчиков, аудиторов, оценщиков и своих помощников. Запуск конкретных задач и история.' },
  { path: '/agents', title: 'Расширенные настройки агентов', description: 'Все сохранённые агенты, индивидуальные модели, инструменты и диалоги.' },
  { path: '/models', title: 'Модели ИИ', description: 'NVIDIA NIM, локальные и другие поддерживаемые модели.' },
  { path: '/workflows', title: 'Автоматизация', description: 'Процессы, ручные запуски и история выполнения.' },
  { path: '/connections', title: 'Интеграции', description: 'Подключения к внешним сервисам.' },
  { path: '/skills/installed', title: 'Навыки', description: 'Установленные навыки и создание своих.' },
  { path: '/memory', title: 'Память', description: 'Управление знаниями агентов.' },
  { path: '/inbox', title: 'Уведомления агентов', description: 'Результаты задач и события, требующие внимания.' },
] as const
export const SUPPORT_DESTINATIONS = [
  { path: '/settings/local', title: 'Параметры приложения', description: 'Локальные параметры, инструменты, MCP и уведомления.' },
  { path: '/about', title: 'Резервная копия и лицензии', description: 'Защищённое копирование CRM, информация о программе.' },
  { path: '/logs', title: 'Журнал ошибок', description: 'Диагностика работы приложения и агентов.' },
  { path: '/stats', title: 'Статистика ИИ', description: 'Использование моделей и системные показатели.' },
] as const
export function railSectionFromPath(path: string): string {
  const section = sectionFromPath(path)
  if (['chat','agents','models','automation','connections','skills','memory','inbox'].includes(section)) return 'ai'
  if (['logs','stats','about','cloud'].includes(section)) return 'settings'
  return section
}
