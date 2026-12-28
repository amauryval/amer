import { shallowRef, watch } from 'vue'
import { ApiError } from '@/api/http'
import { isObject } from '@/api/json'
import type { Problem } from '@/api/problems'
import { createRecord, idOf, removeRecord, updateRecord, versionOf } from '@/api/records'
import type { RecordData } from '@/api/records'
import { useAttempt } from '@/components/composables/useAttempt'
import { useConfirm } from '@/components/composables/useConfirm'
import { tellFailure } from '@/components/composables/useSchemaChange'
import { useToast } from '@/components/composables/useToast'
import { t } from '@/i18n/text'
import { changesOf, draftOf, placeProblems, rebase } from './recordValues'
import type { RecordForm } from './useRecordForm'

interface Context {
    form: RecordForm
    // Reads again the counts of the tables.
    read: () => Promise<void>
    showCreated: (id: string) => Promise<void>
    showList: () => Promise<void>
}

const inPlaceOf = (error: unknown): RecordData | null => {
    if (!(error instanceof ApiError) || error.code !== 'conflict') return null
    return isObject(error.params.current) ? error.params.current : null
}

export function useRecordChange({ form, read, showCreated, showList }: Context) {
    // The record in place when a save met another version.
    const conflict = shallowRef<RecordData | null>(null)
    const { pushToast } = useToast()
    const { confirmDialog } = useConfirm()
    let removing = false

    const refuse = (problems: Problem[]) =>
        (form.placed.value = placeProblems(form.fields.value, problems))

    const fail = (error: unknown) => {
        const current = inPlaceOf(error)
        if (current && removing) {
            form.show(form.table.value, current)
            form.notice.value = 'changed'
        } else if (current) {
            conflict.value = current
            void form.readLabels()
        } else if (error instanceof ApiError && error.status === 404 && form.record.value) {
            form.notice.value = 'gone'
        } else tellFailure(error, { state: form, refuse })
    }

    const { busy, attempt } = useAttempt({
        opening: form.opening,
        clear: () => {
            form.failure.value = null
            form.notice.value = ''
            refuse([])
        },
        fail
    })

    watch(form.opening, () => (conflict.value = null))

    const create = async (values: RecordData, stillOpen: () => boolean) => {
        const { item } = await createRecord(form.table.value, values)
        pushToast(t('records.created'))
        if (stillOpen()) await showCreated(idOf(item))
        await read()
    }

    const update = async (saved: RecordData, values: RecordData, stillOpen: () => boolean) => {
        const table = form.table.value
        const { item } = await updateRecord(table, idOf(saved), versionOf(saved), values)
        pushToast(t('records.saved'))
        if (stillOpen()) {
            form.show(table, item)
            void form.readLabels()
        }
        await read()
    }

    const save = () =>
        attempt(async (stillOpen) => {
            removing = false
            const draft = form.draft.value
            const saved = form.record.value
            if (!draft) return
            const original = draftOf(form.fields.value, saved)
            const { values, problems } = changesOf(form.fields.value, original, draft)
            if (problems.length > 0) refuse(problems)
            else if (!saved) await create(values, stillOpen)
            else if (Object.keys(values).length === 0) pushToast(t('schema.unchanged'))
            else await update(saved, values, stillOpen)
        })

    const remove = async (name: string) => {
        const saved = form.record.value
        const opened = form.opening.value
        if (!saved || !(await confirmDialog(t('records.removeQuestion', { name })))) return
        if (form.opening.value !== opened) return
        await attempt(async (stillOpen) => {
            removing = true
            await removeRecord(form.table.value, idOf(saved), versionOf(saved))
            pushToast(t('records.removed'))
            if (stillOpen()) await showList()
            await read()
        })
    }

    const keepTyped = async () => {
        const current = conflict.value
        const draft = form.draft.value
        if (!current || !draft) return
        const original = draftOf(form.fields.value, form.record.value)
        const merged = rebase(original, draft, draftOf(form.fields.value, current))
        form.show(form.table.value, current)
        form.draft.value = merged
        await save()
    }

    const takeInPlace = () => {
        if (conflict.value) form.show(form.table.value, conflict.value)
    }

    const dismiss = () => (conflict.value = null)

    return { conflict, busy, save, remove, keepTyped, takeInPlace, dismiss }
}

export type RecordChange = ReturnType<typeof useRecordChange>
