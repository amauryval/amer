import { onBeforeUnmount, ref, shallowRef } from 'vue'
import { ApiError } from '@/api/http'
import { listRecords, type ListParams, type RecordData } from '@/api/records'

const CHOICES = 20
const DEBOUNCE_MS = 300

// In the order of the label, those containing what is typed; without one, the record of the id typed.
const paramsOf = (label: string | undefined, typed: string): ListParams => {
    if (label === undefined) {
        const filters = typed ? [{ field: 'id', value: typed }] : []
        return { limit: CHOICES, filters }
    }
    const filters = typed ? [{ field: label, operator: 'contains' as const, value: typed }] : []
    return { limit: CHOICES, sort: label, filters }
}

export function useRelationSearch(table: () => string, label: () => string | undefined) {
    const query = ref('')
    const isOpen = ref(false)
    // Null while searching.
    const results = shallowRef<RecordData[] | null>(null)
    const errorCode = ref<string | null>(null)

    let timer: ReturnType<typeof setTimeout> | undefined
    let underWay: AbortController | null = null

    const cancel = () => {
        clearTimeout(timer)
        underWay?.abort()
        underWay = null
    }

    const search = async () => {
        const controller = new AbortController()
        underWay = controller
        try {
            const params = paramsOf(label(), query.value)
            const answer = await listRecords(table(), params, controller.signal)
            if (underWay === controller) results.value = answer.items
        } catch (error) {
            if (underWay !== controller) return
            errorCode.value = error instanceof ApiError ? error.code : 'unreachable'
        }
    }

    const start = (delay: number) => {
        cancel()
        isOpen.value = true
        results.value = null
        errorCode.value = null
        timer = setTimeout(search, delay)
    }

    const type = (text: string) => {
        query.value = text
        start(DEBOUNCE_MS)
    }

    const show = () => {
        if (!isOpen.value) start(0)
    }

    const close = () => {
        cancel()
        isOpen.value = false
        query.value = ''
    }

    onBeforeUnmount(cancel)

    return { query, isOpen, results, errorCode, type, show, close }
}
