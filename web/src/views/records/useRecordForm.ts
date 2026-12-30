import { computed, onBeforeUnmount, ref, shallowRef } from 'vue'
import { ApiError, readFailure } from '@/api/http'
import { idOf, readRecord, versionOf, type Included, type RecordData } from '@/api/records'
import type { Schema } from '@/api/schema'
import { useDraft } from '@/components/composables/useDraft'
import { pointingNames, servedFields } from './recordText'
import { draftOf, noProblems, type FormDraft } from './recordValues'
import { useHeldChanges } from './useHeldChanges'

// Told beside the form: the record was deleted meanwhile, or changed before its deletion.
export type Notice = '' | 'gone' | 'changed'

const mergeIncluded = (known: Included, read: Included): Included =>
    Object.fromEntries(
        [...Object.keys(known), ...Object.keys(read)].map((table) => [
            table,
            { ...known[table], ...read[table] }
        ])
    )

// The form of one record, new or read.
export function useRecordForm(schema: () => Schema | null) {
    const table = ref('')
    // The record in place as last read, null for a new one.
    const record = shallowRef<RecordData | null>(null)
    const included = shallowRef<Included>({})
    const loadError = ref<string | null>(null)
    const notice = ref<Notice>('')
    const state = useDraft({
        draft: ref<FormDraft | null>(null),
        version: () => versionOf(record.value),
        fingerprint: (draft: FormDraft) => JSON.stringify(draft),
        nothingPlaced: noProblems
    })
    const drawn = useHeldChanges(state.draft)
    // What is said of the records around when they could not be saved.
    const aroundNotice = ref('')
    const dirty = computed(() => state.dirty.value || drawn.writes.value.length > 0)
    const fields = computed(() => servedFields(schema()?.tables[table.value]))
    let underWay: AbortController | null = null

    const learn = (read: Included) => (included.value = mergeIncluded(included.value, read))

    const stopReading = () => {
        underWay?.abort()
        underWay = null
    }

    const show = (name: string, saved: RecordData | null) => {
        stopReading()
        table.value = name
        record.value = saved
        notice.value = ''
        aroundNotice.value = ''
        drawn.forget()
        state.open(draftOf(fields.value, saved))
    }

    const close = () => {
        stopReading()
        record.value = null
        loadError.value = null
        aroundNotice.value = ''
        drawn.forget()
        state.open(null)
    }

    const fetchRecord = (name: string, id: string, signal?: AbortSignal) =>
        readRecord(name, id, pointingNames(schema()?.tables[name]), signal)

    const load = async (name: string, id: string) => {
        close()
        table.value = name
        const controller = new AbortController()
        underWay = controller
        try {
            const answer = await fetchRecord(name, id, controller.signal)
            if (underWay !== controller) return
            learn(answer.included ?? {})
            show(name, answer.item)
        } catch (error) {
            if (underWay !== controller) return
            loadError.value = readFailure(error)
        }
    }

    // A write answers no label: they are read apart, and ids stand for them when that fails.
    const readLabels = async () => {
        if (!record.value || pointingNames(schema()?.tables[table.value]).length === 0) return
        try {
            const answer = await fetchRecord(table.value, idOf(record.value))
            learn(answer.included ?? {})
        } catch (error) {
            if (!(error instanceof ApiError)) throw error
        }
    }

    onBeforeUnmount(close)

    return {
        ...state,
        dirty,
        drawn,
        aroundNotice,
        table,
        record,
        fields,
        included,
        loadError,
        notice,
        learn,
        show,
        close,
        load,
        readLabels
    }
}

export type RecordForm = ReturnType<typeof useRecordForm>
