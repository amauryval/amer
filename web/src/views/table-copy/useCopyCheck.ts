import { onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { toFailure, type Failure } from '@/api/http'
import { checkTableCopy, type CopyReport, type CopyRequest } from '@/api/tableCopy'

// A check reads the whole file: it waits for the typing to pause.
export const CHECK_DELAY_MS = 500

// What the copy would do, asked again at each change of the request.
export function useCopyCheck(id: string, request: () => CopyRequest) {
    const report = shallowRef<CopyReport | null>(null)
    const failure = shallowRef<Failure | null>(null)
    const checking = ref(true)

    let next: ReturnType<typeof setTimeout> | undefined
    let underWay: AbortController | null = null

    const stop = () => {
        clearTimeout(next)
        underWay?.abort()
        underWay = null
    }

    const check = async () => {
        const controller = new AbortController()
        underWay = controller
        try {
            const answer = await checkTableCopy(id, request(), controller.signal)
            if (underWay !== controller) return
            report.value = answer
            failure.value = null
        } catch (error) {
            if (underWay !== controller) return
            report.value = null
            failure.value = toFailure(error)
        }
        checking.value = false
    }

    const ask = (delay: number) => {
        stop()
        checking.value = true
        next = setTimeout(check, delay)
    }

    watch(
        () => JSON.stringify(request()),
        () => ask(CHECK_DELAY_MS)
    )
    ask(0)
    onBeforeUnmount(stop)

    return { report, failure, checking, retry: () => ask(0) }
}
