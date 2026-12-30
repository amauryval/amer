// What the form of a record gives the maps of its geometry fields; one is open at a time.
import { computed, provide, ref, shallowRef, watch } from 'vue'
import { useRoute } from 'vue-router'
import type { Problem } from '@/api/problems'
import { idOf } from '@/api/records'
import type { Schema } from '@/api/schema'
import { t } from '@/i18n/text'
import { DRAWING } from './map/edit/context'
import { mapFieldOf, placeOf, viewOf, type Place } from './mapAddress'
import type { RecordChange } from './useRecordChange'
import type { RecordForm } from './useRecordForm'

interface Form {
    schema: () => Schema
    table: () => string
    form: RecordForm
    change: RecordChange
    // Whether a file is being sent.
    sending: () => boolean
    // What the last save told of the fields and of the record.
    problems: () => Problem[]
    undo: () => void
}

export function useDrawing(source: Form) {
    const { schema, table, form, change } = source
    const route = useRoute()
    const definition = computed(() => schema().tables[table()])
    // The field the map of the records was showing opens by itself.
    const shown = () =>
        viewOf(route.query, definition.value) === 'map'
            ? (mapFieldOf(route.query, definition.value)?.name ?? '')
            : ''
    const open = ref(shown())

    // The enlarged map and its place last as long as the map open.
    const full = ref(false)
    const place = shallowRef<Place | null>(null)
    const reset = () => {
        full.value = false
        place.value = null
    }
    watch(open, reset)
    watch([table, () => route.params.id], () => {
        open.value = shown()
        reset()
    })

    const sketching = ref(false)
    const waiting = computed(() => [
        ...(source.sending() ? [t('files.waiting')] : []),
        ...(sketching.value ? [t('map.edit.sketching')] : [])
    ])

    provide(DRAWING, {
        table,
        recordId: () => (form.record.value ? idOf(form.record.value) : ''),
        place: () => placeOf(route.query),
        open,
        held: form.drawn.held,
        keep: form.drawn.keep,
        form: {
            full,
            place,
            sketching,
            dirty: () => form.dirty.value,
            fresh: () => form.record.value === null,
            saving: () => change.busy.value,
            waiting: () => waiting.value,
            others: () => form.drawn.writes.value.length,
            refused: () => ({
                warning: form.notice.value ? t(`records.${form.notice.value}`) : '',
                error: form.aroundNotice.value,
                failure: form.failure.value,
                problems: source.problems()
            }),
            save: () => void change.save(),
            undo: source.undo
        }
    })

    return { waiting }
}
