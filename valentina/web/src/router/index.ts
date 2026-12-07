import { createRouter, createWebHashHistory } from 'vue-router'
import OverviewView from '../views/OverviewView.vue'
import ChatView from '../views/ChatView.vue'
import AgentsView from '../views/AgentsView.vue'
import BusinessAgentsView from '../views/BusinessAgentsView.vue'
import ModelsView from '../views/ModelsView.vue'
import ConnectionsView from '../views/ConnectionsView.vue'
import SettingsView from '../views/SettingsView.vue'
import LogsView from '../views/LogsView.vue'
import StatsView from '../views/StatsView.vue'
import InboxView from '../views/InboxView.vue'
import WorkflowsView from '../views/WorkflowsView.vue'
import WorkspaceHubView from '../views/WorkspaceHubView.vue'
import SkillsView from '../views/SkillsView.vue'
import MemoryView from '../views/MemoryView.vue'
import OpportunitiesView from '../views/OpportunitiesView.vue'
import OpportunityDetailView from '../views/OpportunityDetailView.vue'
import LeadsView from '../views/LeadsView.vue'
import InboundChannelsView from '../views/InboundChannelsView.vue'
import PipelineView from '../views/PipelineView.vue'
import CompaniesView from '../views/CompaniesView.vue'
import SourcesView from '../views/SourcesView.vue'
import ResearchView from '../views/ResearchView.vue'
import ProjectsView from '../views/ProjectsView.vue'
import AboutView from '../views/AboutView.vue'

export default createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/about', component: AboutView },
    { path: '/', redirect: '/overview' },
    { path: '/overview', component: OverviewView },
    { path: '/chat/:sessionId?', component: ChatView, props: true },
    { path: '/space/:spaceId', component: ChatView, props: true },
    { path: '/agents/workbench', component: BusinessAgentsView },
    { path: '/agents/:agentName?', component: AgentsView, props: true },
    { path: '/models/:provider?', component: ModelsView, props: true },
    { path: '/connections', component: ConnectionsView },
    { path: '/ai', component: WorkspaceHubView, props: { kind: 'ai' } },
    { path: '/settings', component: WorkspaceHubView, props: { kind: 'settings' } },
    { path: '/settings/local', component: SettingsView },
    { path: '/logs', component: LogsView },
    { path: '/stats', component: StatsView },
    { path: '/inbox', component: InboxView },
    { path: '/memory', component: MemoryView },
    { path: '/routines', redirect: '/workflows' },
    { path: '/workflows/:id?', component: WorkflowsView, props: true },
    { path: '/workflows/:id/runs/:runId', component: WorkflowsView, props: true },
    { path: '/cloud/:pathMatch(.*)*', redirect: '/settings' },
    { path: '/skills/browse', redirect: '/skills/installed' },
    { path: '/skills/:tab?', component: SkillsView, props: true },
    { path: '/valentina/opportunities/:id', component: OpportunityDetailView },
    { path: '/valentina/opportunities', component: OpportunitiesView },
    { path: '/valentina/leads', component: LeadsView },
    { path: '/valentina/leads/channels', component: InboundChannelsView },
    { path: '/valentina/companies', component: CompaniesView },
    { path: '/valentina/sources', component: SourcesView },
    { path: '/valentina/research', component: ResearchView },
    { path: '/valentina/research/pipeline', component: PipelineView },
    { path: '/valentina/projects/:id?', component: ProjectsView },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})
