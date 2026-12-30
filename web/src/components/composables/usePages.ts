import { onBeforeUnmount, ref, shallowRef } from 'vue'
import { readFailure, toFailure, type Failure } from '@/api/http'
import { problemsOf, type Problem } from '@/api/problems'
import type { Included, ListParams, RecordData } from '@/api/records'

export const PAGE_SIZE = 50

// What the address asks of the list.
export type ListAsked = Pick<ListParams, 'sort' | 'filters'>

export interface ShownPage {
    index: number
    items: RecordData[]
    included: Included
    next: string | null
    filtered: boolean
}

export interface PageAnswer {
    items: RecordData[]
    next: string | null
    included?: Included
}

type PageRequest = (
    source: string,
    asked: ListAsked,
    cursor: string | undefined,
    signal: AbortSignal
) => Promise<PageAnswer>

// The pages of a source, by the cursors received; a page shown stays while the next loads.
export function usePages(request: PageRequest) {
    const page = shallowRef<ShownPage | null>(null)
    const errorCode = ref<string | null>(null)
    const failure = shallowRef<Failure | null>(null)
    const loading = ref(false)
    const problems = shallowRef<Problem[]>([])

    let source = ''
    let asked: ListAsked = {}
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
        failure.value = null
        problems.value = []
        try {
            const answer = await request(source, asked, cursors[index], controller.signal)
            if (underWay !== controller) return
            // What was deleted emptied this page.
            if (answer.items.length === 0 && index > 0) return load(index - 1)
            const { items, next, included = {} } = answer
            cursors = [...cursors.slice(0, index + 1), ...(next === null ? [] : [next])]
            const filtered = (asked.filters?.length ?? 0) > 0
            page.value = { index, items, next, included, filtered }
        } catch (error) {
            if (underWay !== controller) return
            errorCode.value = readFailure(error)
            failure.value = toFailure(error)
            problems.value = problemsOf(failure.value)
        }
        loading.value = false
    }

    const open = (name: string, wantedList: ListAsked) => {
        const otherList = JSON.stringify(wantedList) !== JSON.stringify(asked)
        if (name !== source) page.value = null
        // The cursors are of the former list, whose page stays shown meanwhile.
        else if (otherList && page.value) page.value = { ...page.value, index: 0, next: null }
        if (name !== source || otherList) {
            source = name
            asked = wantedList
            cursors = ['']
            wanted = 0
        }
        return load(wanted)
    }

    const previous = () => (page.value ? load(page.value.index - 1) : undefined)
    const next = () => (page.value ? load(page.value.index + 1) : undefined)
    const retry = () => load(wanted)
    // From the first page: the cursors received are of a content that changed.
    const restart = () => {
        cursors = ['']
        return load(0)
    }

    onBeforeUnmount(() => {
        underWay?.abort()
        underWay = null
    })

    return { page, errorCode, failure, problems, loading, open, previous, next, retry, restart }
}
