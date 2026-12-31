// The export of a table: a refusal is told here, then the browser downloads the file itself, so that
// the page never holds it.
import { onBeforeUnmount, ref, shallowRef } from 'vue'
import { addressOf } from '@/api/address'
import { exportUrl, type ExportAsked } from '@/api/export'
import { checkAnswer, toFailure, type Failure } from '@/api/http'

// With `download`, a later refusal fails in the downloads of the browser and leaves the page.
const download = (url: string) => {
    const link = document.createElement('a')
    link.href = addressOf(url)
    link.download = ''
    link.click()
}

export function useExport(started: () => void) {
    const busy = ref(false)
    const failure = shallowRef<Failure | null>(null)
    const abort = new AbortController()
    onBeforeUnmount(() => abort.abort())

    const clear = () => {
        failure.value = null
    }

    const start = async (table: string, asked: ExportAsked) => {
        if (busy.value) return
        busy.value = true
        clear()
        const url = exportUrl(table, asked)
        try {
            await checkAnswer(url, abort.signal)
            if (!abort.signal.aborted) {
                download(url)
                started()
            }
        } catch (error) {
            failure.value = toFailure(error)
        }
        busy.value = false
    }

    return { busy, failure, clear, start }
}
