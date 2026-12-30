import { onBeforeUnmount, onMounted, ref, shallowRef } from 'vue'
import { getColumns, type CorrectedType, type FileColumns } from '@/api/dataFiles'
import { changeFile, findFile, type AmerFile } from '@/api/files'
import { ApiError, toFailure, type Failure } from '@/api/http'
import { useToast } from '@/components/composables/useToast'
import { errorText, t } from '@/i18n/text'

// A data file and its columns; what was read stays shown while it is read again.
export function useDataFile(id: string) {
    const file = shallowRef<AmerFile | null>(null)
    const table = shallowRef<FileColumns | null>(null)
    const failure = shallowRef<Failure | null>(null)
    const saving = ref(false)
    const message = ref('')
    // Changed when the rows are to be read again.
    const revision = ref(0)
    const { pushToast } = useToast()

    let underWay: AbortController | null = null

    const read = async () => {
        underWay?.abort()
        const controller = new AbortController()
        underWay = controller
        failure.value = null
        try {
            const found = await findFile(id)
            if (underWay !== controller) return
            file.value = found
            if (!found) throw new ApiError(404, 'not_found')
            const columns = await getColumns(id, {}, controller.signal)
            if (underWay !== controller) return
            table.value = columns
        } catch (error) {
            if (underWay !== controller) return
            failure.value = toFailure(error)
        }
    }

    const refresh = async () => {
        await read()
        revision.value++
    }

    // True once kept.
    const correct = async (name: string, type: CorrectedType | null): Promise<boolean> => {
        if (!file.value || saving.value) return false
        saving.value = true
        message.value = ''
        let kept = false
        try {
            file.value = await changeFile(id, file.value.version, { columns: { [name]: type } })
            kept = true
            pushToast(t('data.saved'))
            await refresh()
        } catch (error) {
            const { code, params } = toFailure(error)
            if (error instanceof ApiError && error.status === 409) {
                message.value = t('files.changed')
                await refresh()
            } else {
                message.value = code === 'not_found' ? t('files.gone') : errorText(code, params)
            }
        }
        saving.value = false
        return kept
    }

    onMounted(read)
    onBeforeUnmount(() => {
        underWay?.abort()
        underWay = null
    })

    return { file, table, failure, saving, message, revision, refresh, correct }
}
