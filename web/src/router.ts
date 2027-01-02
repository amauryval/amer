import {
    Activity,
    Archive,
    BookOpen,
    Clock,
    FileCode,
    Layers,
    Network,
    Settings,
    SquareFunction,
    Table2
} from '@lucide/vue'
import {
    createRouter,
    createWebHistory,
    type RouteParams,
    type RouteRecordRaw,
    type RouterHistory
} from 'vue-router'
import { addressOf } from './api/address'
import { HUE } from './components/iconHues'
import type { ChapterId } from './help/topic'
import { t } from './i18n/text'
import type { MessageKey } from './i18n/keys'
import { apiLabel, versionLabel } from './views/apis/apiTexts'
import StateView from './views/state/StateView.vue'

declare module 'vue-router' {
    interface RouteMeta {
        titleKey?: MessageKey
        // The navigation entry of a page reached by several routes.
        section?: string
        // The chapter of the documentation about the page.
        help?: ChapterId
    }
}

// An entry is active for the pages of its section, which is the name of a route without one.
export const NAV_GROUPS = [
    {
        id: 'state',
        labelKey: null,
        entries: [
            {
                name: 'state',
                section: 'state',
                labelKey: 'state.title',
                icon: Activity,
                hue: HUE.green
            }
        ]
    },
    {
        id: 'data',
        labelKey: 'nav.data',
        entries: [
            {
                name: 'records',
                section: 'tables',
                labelKey: 'tables.title',
                icon: Table2,
                hue: HUE.sky
            },
            {
                name: 'diagram',
                section: 'diagram',
                labelKey: 'diagram.title',
                icon: Network,
                hue: HUE.violet
            }
        ]
    },
    {
        id: 'instance',
        labelKey: 'nav.instance',
        entries: [
            {
                name: 'channels',
                section: 'functions',
                labelKey: 'channels.title',
                icon: SquareFunction,
                hue: HUE.orange
            },
            { name: 'apis', section: 'apis', labelKey: 'apis.title', icon: Layers, hue: HUE.teal },
            { name: 'jobs', section: 'jobs', labelKey: 'jobs.title', icon: Clock, hue: HUE.pink },
            {
                name: 'archives',
                section: 'archives',
                labelKey: 'archives.title',
                icon: Archive,
                hue: HUE.green
            },
            {
                name: 'migrations',
                section: 'migrations',
                labelKey: 'migrations.title',
                icon: FileCode,
                hue: HUE.violet
            },
            {
                name: 'settings',
                section: 'settings',
                labelKey: 'settings.title',
                icon: Settings,
                hue: HUE.orange
            }
        ]
    },
    {
        id: 'help',
        labelKey: null,
        entries: [
            { name: 'help', section: 'help', labelKey: 'help.title', icon: BookOpen, hue: HUE.sky }
        ]
    }
] as const

export const NAV_ENTRIES = NAV_GROUPS.flatMap((group) => [...group.entries])

// What a page has open, '' without one: a table, a function, an API or one of its versions.
export const openedName = ({ table, name, api, version }: RouteParams): string => {
    if (typeof api === 'string' && api) {
        return typeof version === 'string' && version ? versionLabel(api, version) : apiLabel(api)
    }
    const opened = table || name
    return typeof opened === 'string' ? opened : ''
}

// The pages of the tables, records and channels stay mounted from one address to the other: its children show nothing.
const Nothing = { render: () => null }

const routes: RouteRecordRaw[] = [
    {
        path: '/',
        name: 'state',
        component: StateView,
        meta: { titleKey: 'state.title', help: 'start' }
    },
    {
        path: '/tables',
        component: () => import('./views/tables/TablesView.vue'),
        meta: { titleKey: 'tables.title', section: 'tables', help: 'tables' },
        children: [
            { path: '', name: 'tables', component: Nothing },
            { path: ':table', name: 'table', component: Nothing }
        ]
    },
    // Not under /tables/, where a table could be named "diagram".
    {
        path: '/diagram',
        name: 'diagram',
        component: () => import('./views/diagram/DiagramView.vue'),
        meta: { titleKey: 'diagram.title', section: 'diagram', help: 'diagram' }
    },
    {
        path: '/records',
        component: () => import('./views/records/RecordsView.vue'),
        meta: { titleKey: 'tables.title', section: 'tables', help: 'records' },
        children: [
            { path: '', name: 'records', component: Nothing },
            { path: ':table', name: 'records-table', component: Nothing },
            { path: ':table/:id', name: 'record', component: Nothing },
            // Apart from the records: an id is free text.
            { path: '/new-record/:table', name: 'record-new', component: Nothing }
        ]
    },
    // Reached from a record, in no entry of the navigation.
    {
        path: '/files/:id/data',
        name: 'file-data',
        component: () => import('./views/files/DataView.vue'),
        meta: { titleKey: 'data.title', section: 'tables', help: 'data' }
    },
    {
        path: '/files/:id/table',
        name: 'file-table',
        component: () => import('./views/table-copy/TableCopyView.vue'),
        meta: { titleKey: 'tableCopy.title', section: 'tables', help: 'data' }
    },
    // The third tab of the tables.
    {
        path: '/channels/tables',
        component: () => import('./views/channels/ExposureView.vue'),
        meta: { titleKey: 'tables.title', section: 'tables', help: 'rules' },
        children: [
            { path: '', name: 'channel-tables', component: Nothing },
            { path: ':table', name: 'channel-table', component: Nothing }
        ]
    },
    {
        path: '/channels',
        component: () => import('./views/channels/FunctionsView.vue'),
        meta: { titleKey: 'channels.title', section: 'functions', help: 'functions' },
        children: [
            { path: '', name: 'channels', component: Nothing },
            { path: 'functions/:name', name: 'channel-function', component: Nothing }
        ]
    },
    {
        path: '/apis',
        component: () => import('./views/apis/ApisView.vue'),
        meta: { titleKey: 'apis.title', section: 'apis', help: 'apis' },
        children: [
            { path: '', name: 'apis', component: Nothing },
            { path: ':api', name: 'api', component: Nothing },
            { path: ':api/:version', name: 'api-version', component: Nothing }
        ]
    },
    {
        path: '/jobs',
        name: 'jobs',
        component: () => import('./views/jobs/JobsView.vue'),
        meta: { titleKey: 'jobs.title', help: 'jobs' }
    },
    {
        path: '/archives',
        name: 'archives',
        component: () => import('./views/archives/ArchivesView.vue'),
        meta: { titleKey: 'archives.title', help: 'archives' }
    },
    {
        path: '/migrations',
        name: 'migrations',
        component: () => import('./views/migrations/MigrationsView.vue'),
        meta: { titleKey: 'migrations.title', help: 'migrations' }
    },
    {
        path: '/settings',
        name: 'settings',
        component: () => import('./views/settings/SettingsView.vue'),
        meta: { titleKey: 'settings.title', help: 'settings' }
    },
    {
        path: '/help/:chapter?',
        name: 'help',
        component: () => import('./views/help/HelpView.vue'),
        meta: { titleKey: 'help.title', section: 'help', help: 'start' }
    },
    // Reached from the version at the foot of the panel, in no entry of the navigation.
    {
        path: '/changelog',
        name: 'changelog',
        component: () => import('./views/changelog/ChangelogView.vue'),
        meta: { titleKey: 'changelog.title', help: 'start' }
    },
    {
        path: '/:path(.*)*',
        name: 'not-found',
        component: () => import('./views/not-found/NotFoundView.vue'),
        meta: { titleKey: 'notFound.title', help: 'start' }
    }
]

export const createAppRouter = (
    history: RouterHistory = createWebHistory(addressOf('/admin/'))
) => {
    const router = createRouter({ history, routes })
    router.afterEach((to) => {
        const { titleKey } = to.meta
        const name = openedName(to.params)
        if (!titleKey) document.title = t('app.name')
        else if (name) document.title = t('app.detailTitle', { name, page: t(titleKey) })
        else document.title = t('app.pageTitle', { page: t(titleKey) })
    })
    return router
}
