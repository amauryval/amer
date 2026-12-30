// The records a click points at, read exactly by the API.
import { computed, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { readFailure } from '@/api/http'
import { idOf, listRecords, type Filter, type Included, type RecordData } from '@/api/records'
import type { Schema } from '@/api/schema'
import { pointingNames } from '../recordText'
import type { Picked } from './picking'
import { boxOf } from './sameBox'

export const LISTED = 20

export interface MapAsked {
    table: string
    field: string
    filters: Filter[]
}

export interface Listed {
    items: RecordData[]
    included: Included
    // The records pointed at, listed or not.
    total: number
}

export function usePicked(asked: () => MapAsked & { schema: Schema }) {
    const listed = shallowRef<Listed | null>(null)
    const chosen = ref<string | null>(null)
    const loading = ref(false)
    const errorCode = ref<string | null>(null)
    let underWay: AbortController | null = null
    let last: Picked | null = null

    const among = (ids: string[]): Filter[] =>
        ids.map((value) => ({ field: 'id', operator: 'in', value }))

    const read = (kept: Filter[], signal: AbortSignal) => {
        const { schema, table, filters } = asked()
        const include = pointingNames(schema.tables[table])
        const params = { limit: LISTED, include, filters: [...filters, ...kept] }
        return listRecords(table, params, signal)
    }

    // The filters that keep what was pointed at, and how many records that is at least.
    const wanted = async (picked: Picked, signal: AbortSignal) => {
        if (picked.kind === 'records') {
            return { filters: among(picked.ids), total: picked.ids.length }
        }
        if (picked.kind !== 'stacked') return null
        const { id, count } = picked
        const { field } = asked()
        // The tile names one of them: its own rectangle finds the others, in any projection.
        const { items } = await read(among([id]), signal)
        const box = boxOf(items[0]?.[field])
        const inBox: Filter[] = box ? [{ field, operator: 'bbox', value: box }] : among([id])
        return { filters: inBox, total: count }
    }

    const stop = () => {
        underWay?.abort()
        underWay = null
        loading.value = false
        errorCode.value = null
    }

    const close = () => {
        stop()
        last = null
        listed.value = null
        chosen.value = null
    }

    const show = async (picked: Picked | null) => {
        close()
        if (!picked || picked.kind === 'zoom') return
        last = picked
        const controller = new AbortController()
        underWay = controller
        loading.value = true
        try {
            const query = await wanted(picked, controller.signal)
            if (!query || underWay !== controller) return
            const answer = await read(query.filters, controller.signal)
            if (underWay !== controller) return
            const { items, included = {} } = answer
            const total = Math.max(query.total, items.length)
            listed.value = { items, included, total: items.length > 0 ? total : 0 }
        } catch (error) {
            if (underWay !== controller) return
            errorCode.value = readFailure(error)
        }
        loading.value = false
    }

    const open = computed(() => loading.value || !!errorCode.value || listed.value !== null)

    const selected = computed(() => {
        if (chosen.value) return [chosen.value]
        return listed.value?.items.map(idOf) ?? []
    })

    const retry = () => show(last)

    // What was pointed at may be out of what is asked now.
    watch(() => JSON.stringify([asked().filters, asked().field]), close)
    onBeforeUnmount(stop)

    return { listed, chosen, loading, errorCode, open, selected, show, close, retry }
}

export type PickedRecords = ReturnType<typeof usePicked>
