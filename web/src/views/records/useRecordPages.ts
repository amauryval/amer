import { onBeforeUnmount, ref, shallowRef } from 'vue'
import { ApiError } from '@/api/http'
import { listRecords, type Included, type RecordData } from '@/api/records'

const PAGE_SIZE = 50

export interface ShownPage {
    index: number
    items: RecordData[]
    included: Included
    next: string | null
}

// The pages of a table, by the cursors received; a page shown stays while the next loads.
export function useRecordPages(includeOf: (table: string) => string[]) {
    const page = shallowRef<ShownPage | null>(null)
    const errorCode = ref<string | null>(null)
    const loading = ref(false)

    let table = ''
    let cursors = ['']
    let wanted = 0
    let underWay: AbortController | null = null

    const load = async (index: number): Promise<void> => {
        underWay?.abort()
        const controller = new AbortController()
        underWay = controller
        wanted = index
        loading.value = true
        errorCode.value = null
        try {
            const answer = await listRecords(
                table,
                { limit: PAGE_SIZE, include: includeOf(table), cursor: cursors[index] },
                controller.signal
            )
            if (underWay !== controller) return
            // What was deleted emptied this page.
            if (answer.items.length === 0 && index > 0) return load(index - 1)
            const { items, next, included = {} } = answer
            cursors = [...cursors.slice(0, index + 1), ...(next === null ? [] : [next])]
            page.value = { index, items, next, included }
        } catch (error) {
            if (underWay !== controller) return
            errorCode.value = error instanceof ApiError ? error.code : 'unreachable'
        }
        loading.value = false
    }

    const open = (name: string) => {
        if (name !== table) {
            table = name
            cursors = ['']
            wanted = 0
            page.value = null
        }
        return load(wanted)
    }

    const previous = () => (page.value ? load(page.value.index - 1) : undefined)
    const next = () => (page.value ? load(page.value.index + 1) : undefined)
    const retry = () => load(wanted)

    onBeforeUnmount(() => {
        underWay?.abort()
        underWay = null
    })

    return { page, errorCode, loading, open, previous, next, retry }
}

export type RecordPages = ReturnType<typeof useRecordPages>
