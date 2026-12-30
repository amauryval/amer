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
import ApisView from './views/apis/ApisView.vue'
import { apiLabel, versionLabel } from './views/apis/apiTexts'
import ArchivesView from './views/archives/ArchivesView.vue'
import ChangelogView from './views/changelog/ChangelogView.vue'
import ExposureView from './views/channels/ExposureView.vue'
import FunctionsView from './views/channels/FunctionsView.vue'
import DiagramView from './views/diagram/DiagramView.vue'
import HelpView from './views/help/HelpView.vue'
import JobsView from './views/jobs/JobsView.vue'
import MigrationsView from './views/migrations/MigrationsView.vue'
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
        component: TablesView,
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
        component: DiagramView,
        meta: { titleKey: 'diagram.title', section: 'diagram', help: 'diagram' }
    },
    {
        path: '/records',
        component: RecordsView,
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
        component: ExposureView,
        meta: { titleKey: 'tables.title', section: 'tables', help: 'rules' },
        children: [
            { path: '', name: 'channel-tables', component: Nothing },
            { path: ':table', name: 'channel-table', component: Nothing }
        ]
    },
    {
        path: '/channels',
        component: FunctionsView,
        meta: { titleKey: 'channels.title', section: 'functions', help: 'functions' },
        children: [
            { path: '', name: 'channels', component: Nothing },
            { path: 'functions/:name', name: 'channel-function', component: Nothing }
        ]
    },
    {
        path: '/apis',
        component: ApisView,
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
        component: JobsView,
        meta: { titleKey: 'jobs.title', help: 'jobs' }
    },
    {
        path: '/archives',
        name: 'archives',
        component: ArchivesView,
        meta: { titleKey: 'archives.title', help: 'archives' }
    },
    {
        path: '/migrations',
        name: 'migrations',
        component: MigrationsView,
        meta: { titleKey: 'migrations.title', help: 'migrations' }
    },
    {
        path: '/settings',
        name: 'settings',
        component: SettingsView,
        meta: { titleKey: 'settings.title', help: 'settings' }
    },
    {
        path: '/help/:chapter?',
        name: 'help',
        component: HelpView,
        meta: { titleKey: 'help.title', section: 'help', help: 'start' }
    },
    // Reached from the version at the foot of the panel, in no entry of the navigation.
    {
        path: '/changelog',
        name: 'changelog',
        component: ChangelogView,
        meta: { titleKey: 'changelog.title', help: 'start' }
    },
    {
        path: '/:path(.*)*',
        name: 'not-found',
        component: NotFoundView,
        meta: { titleKey: 'notFound.title', help: 'start' }
    }
]

export const createAppRouter = (history: RouterHistory = createWebHistory(addressOf('/_/'))) => {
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
