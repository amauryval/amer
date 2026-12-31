// The fields an export takes: all of them until one is left out.
import { computed, ref } from 'vue'
import type { TableDefinition } from '@/api/schema'
import { t } from '@/i18n/text'
import { servedFields } from '@/views/records/recordText'

// `kept` names the field that cannot be left out, '' for none.
export function useExportFields(table: () => TableDefinition, kept: () => string) {
    const all = computed(() => [
        { id: 'id', label: t('records.id') },
        ...servedFields(table()).map(({ name }) => ({ id: name, label: name })),
        { id: 'created_at', label: t('records.createdAt') },
        { id: 'updated_at', label: t('records.updatedAt') }
    ])
    const columns = computed(() => all.value.filter(({ id }) => id !== kept()))
    const left = ref<string[]>([])
    const shown = computed(() =>
        columns.value.map(({ id }) => id).filter((id) => !left.value.includes(id))
    )

    const toggle = (id: string) => {
        left.value = left.value.includes(id)
            ? left.value.filter((one) => one !== id)
            : [...left.value, id]
    }
    const reset = () => {
        left.value = []
    }

    // Undefined while all are taken.
    const fields = computed(() => {
        const ids = all.value.map(({ id }) => id)
        const taken = ids.filter((id) => id === kept() || !left.value.includes(id))
        return taken.length === ids.length ? undefined : taken
    })

    return { columns, shown, toggle, reset, fields }
}
