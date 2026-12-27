import { Activity, Table2 } from '@lucide/vue'
import { createRouter, createWebHistory, type RouteRecordRaw, type RouterHistory } from 'vue-router'
import { t } from './i18n/text'
import type { MessageKey } from './i18n/keys'
import NotFoundView from './views/not-found/NotFoundView.vue'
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
    { name: 'tables', labelKey: 'tables.title', icon: Table2 }
] as const

// The page of the tables stays mounted from one address to the other: its children show nothing.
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
