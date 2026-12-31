import { onBeforeUnmount, onMounted, shallowRef } from 'vue'
import { getColumns, isDataFile, type FileColumns } from '@/api/dataFiles'
import { findFile, type AmerFile } from '@/api/files'
import { ApiError, toFailure, type Failure } from '@/api/http'
import { getLayers, type FileLayers } from '@/api/layers'

// What a table is made of: the columns of a data file, or the layers of another format.
export type ImportSource =
    | { kind: 'data'; table: FileColumns }
    | { kind: 'layers'; file: FileLayers }

const sourceOf = async (file: AmerFile, signal: AbortSignal): Promise<ImportSource> =>
    isDataFile(file)
        ? { kind: 'data', table: await getColumns(file.id, {}, signal) }
        : { kind: 'layers', file: await getLayers(file.id, signal) }

export function useImportSource(id: string) {
    const file = shallowRef<AmerFile | null>(null)
    const source = shallowRef<ImportSource | null>(null)
    const failure = shallowRef<Failure | null>(null)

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
            const answer = await sourceOf(found, controller.signal)
            if (underWay !== controller) return
            source.value = answer
        } catch (error) {
            if (underWay !== controller) return
            failure.value = toFailure(error)
        }
    }

    onMounted(read)
    onBeforeUnmount(() => {
        underWay?.abort()
        underWay = null
    })

    return { file, source, failure, refresh: read }
}
