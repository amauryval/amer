import { onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { readFailure, toFailure, type Failure } from '@/api/http'
import { problemsOf, type Problem } from '@/api/problems'
import type { Filter } from '@/api/records'
import { getExtent, type Extent } from '@/api/tiles'

export interface MapAsked {
    table: string
    field: string
    filters: Filter[]
}

// Where the records asked for are; the last answer stays while the next is read.
export function useExtent(asked: () => MapAsked) {
    const extent = shallowRef<Extent | null>(null)
    const failure = shallowRef<Failure | null>(null)
    const problems = shallowRef<Problem[]>([])
    const loading = ref(false)

    let underWay: AbortController | null = null
    // The field the extent shown is of: that of another is not kept while this one is read.
    let shown = ''

    const read = async () => {
        underWay?.abort()
        const controller = new AbortController()
        underWay = controller
        loading.value = true
        const { table, field, filters } = asked()
        if (shown !== `${table}.${field}`) extent.value = null
        shown = `${table}.${field}`
        try {
            const answer = await getExtent(table, field, filters, controller.signal)
            if (underWay !== controller) return
            extent.value = answer
            failure.value = null
            problems.value = []
        } catch (error) {
            if (underWay !== controller) return
            extent.value = null
            failure.value = { ...toFailure(error), code: readFailure(error) }
            problems.value = problemsOf(toFailure(error))
        }
        loading.value = false
    }

    watch(() => JSON.stringify(asked()), read, { immediate: true })
    onBeforeUnmount(() => {
        underWay?.abort()
        underWay = null
    })

    return { extent, failure, problems, loading, read }
}
