import { onBeforeUnmount, onMounted, ref, shallowRef } from 'vue'
import { ApiError } from '@/api/http'
import { getSchema, type Schema } from '@/api/schema'

// The schema of the instance. A failed read keeps the last one.
export function useSchema() {
    const schema = shallowRef<Schema | null>(null)
    const errorCode = ref<string | null>(null)
    const loading = ref(false)

    let underWay: AbortController | null = null

    const read = async () => {
        underWay?.abort()
        const controller = new AbortController()
        underWay = controller
        loading.value = true
        try {
            const answer = await getSchema(controller.signal)
            if (underWay !== controller) return
            schema.value = answer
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

    return { schema, errorCode, loading, read }
}
