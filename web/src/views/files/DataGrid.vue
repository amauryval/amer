<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import { SquarePen } from '@lucide/vue'
import type { FileColumn } from '@/api/dataFiles'
import FieldTypeIcon from '@/components/FieldTypeIcon.vue'
import IconButton from '@/components/IconButton.vue'
import DataTable from '@/components/table/DataTable.vue'
import type { DataTableHandle, Sorted } from '@/components/table/types'
import { t } from '@/i18n/text'
import RecordCell from '@/views/records/RecordCell.vue'
import type { RecordColumn } from '@/views/records/recordGrid'
import type { DataRow } from './dataColumns'

// The rows of a file in the generic table; nothing in it opens.
const props = defineProps<{
    fileId: string
    columns: RecordColumn[]
    // What the file says of each column, by name.
    found: Map<string, FileColumn>
    rows: DataRow[]
    sorted?: Sorted
    busy: boolean
    correctable: boolean
}>()
defineEmits<{ sort: [name: string]; type: [name: string] }>()

const correctedFrom = (name: string) => {
    const column = props.found.get(name)
    if (!column || column.type === column.found) return ''
    return t('data.correctedFrom', { type: t(`fieldType.${column.found || 'other'}`) })
}

const inner = useTemplateRef<DataTableHandle>('inner')
defineExpose({ picker: computed(() => inner.value?.picker) })
</script>

<template>
    <DataTable
        ref="inner"
        still
        :rows="rows"
        :columns="columns"
        :sizing-key="`amer.widths.file.${fileId}`"
        :visibility-key="`amer.columns.file.${fileId}`"
        :sorted="sorted"
        :busy="busy"
        @sort="$emit('sort', $event)"
    >
        <template v-for="column in columns" :key="column.id" #[`head-${column.id}`]>
            <FieldTypeIcon :type="column.type" />
            <span class="truncate" :class="{ ident: column.ident }">{{ column.label }}</span>
            <span
                v-if="correctedFrom(column.id)"
                class="badge shrink-0 badge-xs badge-outline"
                :title="correctedFrom(column.id)"
                >{{ t('data.corrected') }}</span
            >
        </template>
        <template
            v-for="column in correctable ? columns : []"
            :key="column.id"
            #[`tool-${column.id}`]
        >
            <IconButton
                tone="plain"
                class="shrink-0"
                :icon="SquarePen"
                :label="t('data.changeType', { name: column.label })"
                @click="$emit('type', column.id)"
            />
        </template>
        <template v-for="column in columns" :key="column.id" #[`cell-${column.id}`]="{ row }">
            <RecordCell :cell="row.cells[column.id] ?? { kind: 'empty' }" />
        </template>
    </DataTable>
</template>
