// The rows a click on the map of a file points at, one shown at a time.
import { computed, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { getRow, listRows } from '@/api/dataFiles'
import { readFailure, toFailure, type Failure } from '@/api/http'
import type { Filter, RecordData } from '@/api/records'
import type { Picked } from '@/views/records/map/picking'
import { boxOf } from '@/views/records/map/sameBox'
import { LISTED } from '@/views/records/map/usePicked'
import { valueOf } from './dataColumns'

export interface RowsAsked {
    id: string
    field: string
    filters: Filter[]
    // Changed when the file is read again.
    revision: number
}

interface Entry {
    // Unknown of a row found by its place.
    rank: number | null
    // Read once shown.
    record: RecordData | null
}

export function usePickedRows(asked: () => RowsAsked) {
    const entries = shallowRef<Entry[]>([])
    const at = ref(0)
    const unlisted = ref(0)
    const loading = ref(false)
    const failure = shallowRef<Failure | null>(null)
    const selected = shallowRef<string[]>([])
    let underWay: AbortController | null = null
    let last: Picked | null = null

    const stop = () => {
        underWay?.abort()
        underWay = null
        loading.value = false
        failure.value = null
    }

    const close = () => {
        stop()
        last = null
        entries.value = []
        at.value = 0
        unlisted.value = 0
        selected.value = []
    }

    const attempt = async (work: (signal: AbortSignal) => Promise<void>) => {
        stop()
        const controller = new AbortController()
        underWay = controller
        loading.value = true
        try {
            await work(controller.signal)
        } catch (error) {
            if (underWay !== controller) return
            failure.value = { ...toFailure(error), code: readFailure(error) }
        }
        if (underWay === controller) loading.value = false
    }

    const goTo = async (index: number) => {
        stop()
        at.value = index
        const entry = entries.value[index]
        if (!entry || entry.record || entry.rank === null) return
        const { rank } = entry
        await attempt(async (signal) => {
            const record = await getRow(asked().id, rank, signal)
            if (signal.aborted) return
            entries.value = entries.value.map((one, i) => (i === index ? { rank, record } : one))
        })
    }

    // The tile names one of the merged rows: its own rectangle finds the others.
    const gather = (rank: number, count: number) =>
        attempt(async (signal) => {
            const { id, field, filters } = asked()
            const record = await getRow(id, rank, signal)
            const box = boxOf(valueOf(record, field))
            let found: Entry[] = [{ rank, record }]
            if (box) {
                const inBox: Filter = { field, operator: 'bbox', value: box }
                const params = { limit: LISTED, filters: [...filters, inBox] }
                const { items } = await listRows(id, params, signal)
                if (items.length > 0) found = items.map((one) => ({ rank: null, record: one }))
            }
            if (signal.aborted) return
            entries.value = found
            unlisted.value = Math.max(0, count - found.length)
        })

    const show = async (picked: Picked | null) => {
        close()
        if (!picked || picked.kind === 'zoom') return
        last = picked
        if (picked.kind === 'stacked') {
            selected.value = [picked.id]
            return gather(Number(picked.id), picked.count)
        }
        selected.value = picked.ids
        entries.value = picked.ids.map((rank) => ({ rank: Number(rank), record: null }))
        await goTo(0)
    }

    const retry = () => (entries.value[at.value] ? goTo(at.value) : show(last))

    const current = computed(() => entries.value[at.value])
    const total = computed(() => entries.value.length)
    const open = computed(() => loading.value || !!failure.value || total.value > 0)

    // What was pointed at may be out of what is asked now.
    watch(() => JSON.stringify(asked()), close)
    onBeforeUnmount(stop)

    return {
        current,
        at,
        total,
        unlisted,
        loading,
        failure,
        selected,
        open,
        goTo,
        show,
        close,
        retry
    }
}

export type PickedRows = ReturnType<typeof usePickedRows>
