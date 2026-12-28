import { onBeforeUnmount, ref, shallowRef } from 'vue'
import { searchFiles, type AmerFile } from '@/api/files'
import { ApiError } from '@/api/http'

const PAGE_SIZE = 24
const DEBOUNCE_MS = 300

// The files searched, page after page; those shown stay while the next ones load.
export function useFilePages() {
    const query = ref('')
    const items = shallowRef<AmerFile[] | null>(null)
    const next = ref<string | null>(null)
    const loading = ref(false)
    const errorCode = ref<string | null>(null)

    let timer: ReturnType<typeof setTimeout> | undefined
    let underWay: AbortController | null = null
    let wanted: string | undefined

    const cancel = () => {
        clearTimeout(timer)
        underWay?.abort()
        underWay = null
    }

    const load = async (cursor?: string) => {
        cancel()
        const controller = new AbortController()
        underWay = controller
        wanted = cursor
        loading.value = true
        errorCode.value = null
        try {
            const page = await searchFiles(query.value, PAGE_SIZE, cursor, controller.signal)
            if (underWay !== controller) return
            items.value = cursor ? [...(items.value ?? []), ...page.items] : page.items
            next.value = page.next
        } catch (error) {
            if (underWay !== controller) return
            errorCode.value = error instanceof ApiError ? error.code : 'unreachable'
        }
        loading.value = false
    }

    const open = () => {
        query.value = ''
        items.value = null
        next.value = null
        return load()
    }

    const type = (typed: string) => {
        cancel()
        query.value = typed
        next.value = null
        loading.value = true
        timer = setTimeout(load, DEBOUNCE_MS)
    }

    const more = () => (next.value ? load(next.value) : undefined)
    const retry = () => load(wanted)

    onBeforeUnmount(cancel)

    return { query, items, next, loading, errorCode, open, type, more, retry, cancel }
}
