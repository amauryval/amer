import { onBeforeUnmount, ref, shallowRef, watch, type Ref } from 'vue'
import { getColumns, type CorrectedType, type FileColumn } from '@/api/dataFiles'
import { toFailure, type Failure } from '@/api/http'

// How many values a type tried would give empty, null while unknown or with nothing to try.
export function useLostValues(
    id: string,
    column: () => FileColumn,
    chosen: Ref<CorrectedType | null>
) {
    const lost = ref<number | null>(null)
    const failure = shallowRef<Failure | null>(null)
    const counting = ref(false)

    let underWay: AbortController | null = null

    const count = async () => {
        underWay?.abort()
        underWay = null
        lost.value = null
        failure.value = null
        counting.value = false
        const { name, type } = column()
        const tried = chosen.value
        if (tried === null || tried === type) return
        const controller = new AbortController()
        underWay = controller
        counting.value = true
        try {
            const { columns } = await getColumns(id, { [name]: tried }, controller.signal)
            if (underWay !== controller) return
            lost.value = columns.find((other) => other.name === name)?.refused ?? 0
        } catch (error) {
            if (underWay !== controller) return
            failure.value = toFailure(error)
        }
        counting.value = false
    }

    watch([chosen, () => column().type], count, { immediate: true })
    onBeforeUnmount(() => {
        underWay?.abort()
        underWay = null
    })

    return { lost, failure, counting }
}
