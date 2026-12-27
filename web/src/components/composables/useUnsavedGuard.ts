import { onMounted, onUnmounted, type Ref } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate, type RouteLocationNormalized } from 'vue-router'
import { t } from '@/i18n/text'
import { useConfirm } from './useConfirm'

// Asks before what is typed and not saved is lost: on another address, or on leaving the admin.
export function useUnsavedGuard(dirty: Ref<boolean>) {
    const { confirmDialog } = useConfirm()

    const confirmDiscard = async (): Promise<boolean> =>
        !dirty.value || confirmDialog(t('confirm.discard'))

    const warnBeforeUnload = (event: BeforeUnloadEvent) => {
        if (dirty.value) event.preventDefault()
    }

    const samePlace = (to: RouteLocationNormalized, from: RouteLocationNormalized) =>
        to.path === from.path

    onBeforeRouteLeave(confirmDiscard)
    onBeforeRouteUpdate((to, from) => samePlace(to, from) || confirmDiscard())
    onMounted(() => window.addEventListener('beforeunload', warnBeforeUnload))
    onUnmounted(() => window.removeEventListener('beforeunload', warnBeforeUnload))

    return { confirmDiscard }
}
