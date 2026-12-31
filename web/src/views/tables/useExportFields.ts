// The fields an export takes: all of them until one is left out.
import { computed, ref } from 'vue'
import type { FieldType, Shape, TableDefinition } from '@/api/schema'
import { isChoiceList } from '@/components/fieldKinds'
import { t } from '@/i18n/text'
import { servedFields } from '@/views/records/recordText'

type ExportField = {
    id: string
    label: string
    type: FieldType
    choices: boolean
    shape?: Shape
}

// `kept` names the field that cannot be left out, '' for none.
export function useExportFields(table: () => TableDefinition, kept: () => string) {
    const all = computed<ExportField[]>(() => [
        { id: 'id', label: t('records.id'), type: 'text', choices: false, shape: undefined },
        ...servedFields(table()).map((field) => ({
            id: field.name,
            label: field.name,
            type: field.type,
            choices: isChoiceList(field),
            shape: field.shape
        })),
        {
            id: 'created_at',
            label: t('records.createdAt'),
            type: 'instant',
            choices: false,
            shape: undefined
        },
        {
            id: 'updated_at',
            label: t('records.updatedAt'),
            type: 'instant',
            choices: false,
            shape: undefined
        }
    ])
    const columns = computed(() => all.value.filter(({ id }) => id !== kept()))
    const left = ref<string[]>([])
    const shown = computed(() =>
        columns.value.map(({ id }) => id).filter((id) => !left.value.includes(id))
    )
    const allShown = computed(() => shown.value.length === columns.value.length)

    const toggle = (id: string) => {
        left.value = left.value.includes(id)
            ? left.value.filter((one) => one !== id)
            : [...left.value, id]
    }
    const toggleAll = () => {
        if (!allShown.value) {
            left.value = []
            return
        }
        const selectable = columns.value.map(({ id }) => id)
        const hidden = left.value.filter((id) => !selectable.includes(id))
        left.value = [...hidden, ...selectable]
    }

    // Undefined while all are taken.
    const fields = computed(() => {
        const ids = all.value.map(({ id }) => id)
        const taken = ids.filter((id) => id === kept() || !left.value.includes(id))
        return taken.length === ids.length ? undefined : taken
    })

    return { columns, shown, allShown, toggle, toggleAll, fields }
}
