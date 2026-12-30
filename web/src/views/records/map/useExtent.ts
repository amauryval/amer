import { onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { readFailure, toFailure, type Failure } from '@/api/http'
import { problemsOf, type Problem } from '@/api/problems'
import type { Filter } from '@/api/records'
import { extentAt, type Extent } from '@/api/tiles'

export interface ExtentAsked {
    // The address of the tiles of one geometry.
    url: string
    filters: Filter[]
}

// Where the objects asked for are; the last answer stays while the next is read. Nothing is asked
// for null.
export function useExtent(asked: () => ExtentAsked | null) {
    const extent = shallowRef<Extent | null>(null)
    const failure = shallowRef<Failure | null>(null)
    const problems = shallowRef<Problem[]>([])
    const loading = ref(false)

    let underWay: AbortController | null = null
    // The geometry the extent shown is of: that of another is not kept while this one is read.
    let shown = ''

    const read = async () => {
        const wanted = asked()
        if (!wanted) return
        underWay?.abort()
        const controller = new AbortController()
        underWay = controller
        loading.value = true
        const { url, filters } = wanted
        if (shown !== url) extent.value = null
        shown = url
        try {
            const answer = await extentAt(url, filters, controller.signal)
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
