import { onBeforeUnmount, onMounted, ref, shallowRef } from 'vue'
import { ApiError } from '@/api/http'

// What the server answers, read with the page. A failed read keeps the last answer.
export function useRead<T>(request: (signal: AbortSignal) => Promise<T>) {
    const value = shallowRef<T | null>(null)
    const errorCode = ref<string | null>(null)
    const loading = ref(false)

    let underWay: AbortController | null = null

    const read = async () => {
        underWay?.abort()
        const controller = new AbortController()
        underWay = controller
        loading.value = true
        try {
            const answer = await request(controller.signal)
            if (underWay !== controller) return
            value.value = answer
            errorCode.value = null
        } catch (error) {
            if (underWay !== controller) return
            errorCode.value = error instanceof ApiError ? error.code : 'unreachable'
        }
        loading.value = false
    }

    onMounted(read)
    onBeforeUnmount(() => {
        underWay?.abort()
        underWay = null
    })

    return { value, errorCode, loading, read }
}
