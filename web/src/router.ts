import { Activity, Archive, Clock, Rows3, Settings, Share2, Table2 } from '@lucide/vue'
import { createRouter, createWebHistory, type RouteRecordRaw, type RouterHistory } from 'vue-router'
import { t } from './i18n/text'
import type { MessageKey } from './i18n/keys'
import ArchivesView from './views/archives/ArchivesView.vue'
import ChannelsView from './views/channels/ChannelsView.vue'
import DiagramView from './views/diagram/DiagramView.vue'
import JobsView from './views/jobs/JobsView.vue'
import NotFoundView from './views/not-found/NotFoundView.vue'
import RecordsView from './views/records/RecordsView.vue'
import SettingsView from './views/settings/SettingsView.vue'
import StateView from './views/state/StateView.vue'
import TablesView from './views/tables/TablesView.vue'

declare module 'vue-router' {
    interface RouteMeta {
        titleKey?: MessageKey
        // The navigation entry of a page reached by several routes.
        section?: string
    }
}

export const NAV_ENTRIES = [
    { name: 'state', labelKey: 'state.title', icon: Activity },
    { name: 'tables', labelKey: 'tables.title', icon: Table2 },
    { name: 'records', labelKey: 'records.title', icon: Rows3 },
    { name: 'channels', labelKey: 'channels.title', icon: Share2 },
    { name: 'jobs', labelKey: 'jobs.title', icon: Clock },
    { name: 'archives', labelKey: 'archives.title', icon: Archive },
    { name: 'settings', labelKey: 'settings.title', icon: Settings }
] as const

// The pages of the tables, records and channels stay mounted from one address to the other: its children show nothing.
const Nothing = { render: () => null }

const routes: RouteRecordRaw[] = [
    { path: '/', name: 'state', component: StateView, meta: { titleKey: 'state.title' } },
    {
        path: '/tables',
        component: TablesView,
        meta: { titleKey: 'tables.title', section: 'tables' },
        children: [
            { path: '', name: 'tables', component: Nothing },
            { path: ':table', name: 'table', component: Nothing }
        ]
    },
    // Not under /tables/, where a table could be named "diagram".
    {
        path: '/diagram',
        name: 'diagram',
        component: DiagramView,
        meta: { titleKey: 'tables.title', section: 'tables' }
    },
    {
        path: '/records',
        component: RecordsView,
        meta: { titleKey: 'records.title', section: 'records' },
        children: [
            { path: '', name: 'records', component: Nothing },
            { path: ':table', name: 'records-table', component: Nothing },
            { path: ':table/:id', name: 'record', component: Nothing },
            // Apart from the records: an id is free text.
            { path: '/new-record/:table', name: 'record-new', component: Nothing }
        ]
    },
    {
        path: '/channels',
        component: ChannelsView,
        meta: { titleKey: 'channels.title', section: 'channels' },
        children: [
            { path: '', name: 'channels', component: Nothing },
            { path: 'tables/:table', name: 'channel-table', component: Nothing },
            { path: 'functions/:name', name: 'channel-function', component: Nothing }
        ]
    },
    { path: '/jobs', name: 'jobs', component: JobsView, meta: { titleKey: 'jobs.title' } },
    {
        path: '/archives',
        name: 'archives',
        component: ArchivesView,
        meta: { titleKey: 'archives.title' }
    },
    {
        path: '/settings',
        name: 'settings',
        component: SettingsView,
        meta: { titleKey: 'settings.title' }
    },
    {
        path: '/:path(.*)*',
        name: 'not-found',
        component: NotFoundView,
        meta: { titleKey: 'notFound.title' }
    }
]

export const createAppRouter = (
    history: RouterHistory = createWebHistory(import.meta.env.BASE_URL)
) => {
    const router = createRouter({ history, routes })
    router.afterEach((to) => {
        const { titleKey } = to.meta
        document.title = titleKey ? t('app.pageTitle', { page: t(titleKey) }) : t('app.name')
    })
    return router
}
