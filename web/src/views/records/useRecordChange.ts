import { shallowRef, watch } from 'vue'
import { ApiError, toFailure } from '@/api/http'
import { isObject } from '@/api/json'
import { problemsOf, type Problem } from '@/api/problems'
import {
    createRecord,
    idOf,
    removeRecord,
    updateRecord,
    versionOf,
    writeBatch,
    type RecordData,
    type Write
} from '@/api/records'
import { useAttempt } from '@/components/composables/useAttempt'
import { useConfirm } from '@/components/composables/useConfirm'
import { tellFailure } from '@/components/composables/useSchemaChange'
import { useToast } from '@/components/composables/useToast'
import { problemTexts, t } from '@/i18n/text'
import { noteChange } from './recentChanges'
import { changesOf, draftOf, placeProblems, rebase } from './recordValues'
import type { HeldWrite } from './useHeldChanges'
import type { RecordForm } from './useRecordForm'

interface Context {
    form: RecordForm
    // Reads again the counts of the tables.
    read: () => Promise<void>
    showCreated: (id: string) => Promise<void>
    showList: () => Promise<void>
}

// The writes of a batch, less the record itself.
const MAX_OTHERS = 99

const WRITE_PATH = /^writes\[\d+\]\./

const otherWrite = (table: string, { id, version, values }: HeldWrite): Write => ({
    op: 'update',
    table,
    id,
    _version: version,
    values: Object.fromEntries(
        Object.entries(values).map(([field, text]) => [field, JSON.parse(text)])
    )
})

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

    // A refusal of a batch: the problems of the record go to its fields, those of the records
    // around are said apart. True when nothing else is to be told.
    const tellAround = (error: unknown): boolean => {
        if (!(error instanceof ApiError)) return false
        if ((error.write ?? 0) > 0 && (error.code === 'conflict' || error.status === 404)) {
            form.aroundNotice.value = t('map.edit.aroundChanged')
            return true
        }
        const problems = problemsOf(toFailure(error))
        if (!problems.some(({ path }) => WRITE_PATH.test(path))) return false
        const own = problems.filter(({ path }) => path.startsWith('writes[0].'))
        const others = problems.filter((problem) => !own.includes(problem))
        const bare = (problem: Problem) => ({
            ...problem,
            path: problem.path.replace(WRITE_PATH, '')
        })
        refuse(own.map(bare))
        if (others.length > 0) {
            const told = others.map(bare).flatMap(problemTexts).join(' ')
            form.aroundNotice.value = t('map.edit.aroundRefused', { problems: told })
        }
        return true
    }

    const fail = (error: unknown) => {
        if (tellAround(error)) return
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
            form.aroundNotice.value = ''
            refuse([])
        },
        fail
    })

    watch(form.opening, () => (conflict.value = null))

    // What follows a write of the record: it is shown as saved, or as created.
    const written = async (
        saved: RecordData | null,
        item: RecordData,
        stillOpen: () => boolean
    ) => {
        const table = form.table.value
        noteChange(table, idOf(item))
        pushToast(t(saved ? 'records.saved' : 'records.created'))
        if (stillOpen()) {
            if (saved) {
                form.show(table, item)
                void form.readLabels()
            } else await showCreated(idOf(item))
        }
        await read()
    }

    const create = async (values: RecordData, stillOpen: () => boolean) => {
        const { item } = await createRecord(form.table.value, values)
        await written(null, item, stillOpen)
    }

    const update = async (saved: RecordData, values: RecordData, stillOpen: () => boolean) => {
        const table = form.table.value
        const { item } = await updateRecord(table, idOf(saved), versionOf(saved), values)
        await written(saved, item, stillOpen)
    }

    // The record and those around it, all saved or none.
    const saveTogether = async (
        saved: RecordData | null,
        values: RecordData,
        others: HeldWrite[],
        stillOpen: () => boolean
    ) => {
        if (others.length > MAX_OTHERS) {
            form.aroundNotice.value = t('map.edit.tooMany', { count: others.length })
            return
        }
        const table = form.table.value
        const own: Write = saved
            ? { op: 'update', table, id: idOf(saved), _version: versionOf(saved), values }
            : { op: 'create', table, values }
        const { items } = await writeBatch([own, ...others.map((one) => otherWrite(table, one))])
        others.forEach(({ id }) => noteChange(table, id))
        const [item = {}] = items
        await written(saved, item, stillOpen)
    }

    const save = () =>
        attempt(async (stillOpen) => {
            removing = false
            const draft = form.draft.value
            const saved = form.record.value
            if (!draft) return
            const original = draftOf(form.fields.value, saved)
            const { values, problems } = changesOf(form.fields.value, original, draft)
            const others = form.drawn.writes.value
            if (problems.length > 0) refuse(problems)
            else if (others.length > 0) await saveTogether(saved, values, others, stillOpen)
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
            const table = form.table.value
            await removeRecord(table, idOf(saved), versionOf(saved))
            noteChange(table, idOf(saved))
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
        const drawn = form.drawn.taken()
        form.show(form.table.value, current)
        form.draft.value = merged
        form.drawn.restore(drawn)
        await save()
    }

    const takeInPlace = () => {
        if (conflict.value) form.show(form.table.value, conflict.value)
    }

    const dismiss = () => (conflict.value = null)

    return { conflict, busy, save, remove, keepTyped, takeInPlace, dismiss }
}

export type RecordChange = ReturnType<typeof useRecordChange>
