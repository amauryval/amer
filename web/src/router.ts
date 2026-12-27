import { Activity } from '@lucide/vue'
import { createRouter, createWebHistory, type RouterHistory } from 'vue-router'
import { t } from './i18n/text'
import type { MessageKey } from './i18n/keys'
import NotFoundView from './views/not-found/NotFoundView.vue'
import StateView from './views/state/StateView.vue'

declare module 'vue-router' {
    interface RouteMeta {
        titleKey?: MessageKey
    }
}

export const NAV_ENTRIES = [{ name: 'state', labelKey: 'state.title', icon: Activity }] as const

const routes = [
    { path: '/', name: 'state', component: StateView, meta: { titleKey: 'state.title' } },
    {
        path: '/:path(.*)*',
        name: 'not-found',
        component: NotFoundView,
        meta: { titleKey: 'notFound.title' }
    }
] as const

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
