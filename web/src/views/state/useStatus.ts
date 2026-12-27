import { onBeforeUnmount, onMounted, ref, shallowRef } from 'vue'
import { ApiError } from '@/api/http'
import { getStatus, type Status } from '@/api/status'

const REFRESH_MS = 5000
// A read left unanswered this long counts as failed, so that the next one can start.
const TIMEOUT_MS = 10_000

// The state of the instance, read again while the page is visible. A failure keeps the last values.
export function useStatus() {
    const status = shallowRef<Status | null>(null)
    const errorCode = ref<string | null>(null)
    const readAt = shallowRef<Date | null>(null)

    let underWay: AbortController | null = null
    let next: ReturnType<typeof setTimeout> | undefined
    let left = false

    const isVisible = () => document.visibilityState === 'visible'

    const read = async () => {
        if (underWay) return
        clearTimeout(next)
        const controller = new AbortController()
        underWay = controller
        const deadline = setTimeout(() => controller.abort(), TIMEOUT_MS)
        try {
            status.value = await getStatus(controller.signal)
            readAt.value = new Date()
            errorCode.value = null
        } catch (error) {
            if (!left) errorCode.value = error instanceof ApiError ? error.code : 'unreachable'
        } finally {
            clearTimeout(deadline)
            underWay = null
            if (!left && isVisible()) next = setTimeout(read, REFRESH_MS)
        }
    }

    const followVisibility = () => {
        if (isVisible()) void read()
        else clearTimeout(next)
    }

    onMounted(() => {
        document.addEventListener('visibilitychange', followVisibility)
        void read()
    })

    onBeforeUnmount(() => {
        left = true
        clearTimeout(next)
        underWay?.abort()
        document.removeEventListener('visibilitychange', followVisibility)
    })

    return { status, errorCode, readAt, read }
}
