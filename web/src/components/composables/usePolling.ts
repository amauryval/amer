import { onBeforeUnmount, onMounted, ref, shallowRef } from 'vue'
import { readFailure } from '@/api/http'

// A read left unanswered this long counts as failed, so that the next one can start.
const TIMEOUT_MS = 10_000

// The pace of a list that seldom changes by itself.
export const IDLE_REFRESH_MS = 15_000

// A value read again while the page is visible, after the delay its last value asks for. A failure
// keeps the last value.
export function usePolling<T>(
    load: (signal: AbortSignal) => Promise<T>,
    delayOf: (value: T | null) => number
) {
    const value = shallowRef<T | null>(null)
    const errorCode = ref<string | null>(null)
    const readAt = shallowRef<Date | null>(null)

    let underWay: AbortController | null = null
    let next: ReturnType<typeof setTimeout> | undefined
    let outdated = false
    let left = false

    const isVisible = () => document.visibilityState === 'visible'

    const read = async () => {
        if (underWay) return
        clearTimeout(next)
        outdated = false
        const controller = new AbortController()
        underWay = controller
        const deadline = setTimeout(() => controller.abort(), TIMEOUT_MS)
        try {
            value.value = await load(controller.signal)
            readAt.value = new Date()
            errorCode.value = null
        } catch (error) {
            if (!left) errorCode.value = readFailure(error)
        } finally {
            clearTimeout(deadline)
            underWay = null
            if (!left && isVisible()) {
                next = setTimeout(read, outdated ? 0 : delayOf(value.value))
            }
        }
    }

    // After a change: a read under way may have started before it, so another follows.
    const readAfresh = () => {
        if (underWay) outdated = true
        else void read()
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

    return { value, errorCode, readAt, read, readAfresh }
}
