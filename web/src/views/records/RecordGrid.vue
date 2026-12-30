<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import { useRouter } from 'vue-router'
import FieldTypeIcon from '@/components/FieldTypeIcon.vue'
import DataTable from '@/components/table/DataTable.vue'
import { columnsKey, widthsKey } from '@/components/table/tableChoices'
import type { DataTableHandle, Sorted } from '@/components/table/types'
import { t } from '@/i18n/text'
import RecordCell from './RecordCell.vue'
import type { RecordColumn, Row } from './recordGrid'

// The records of one table in the generic table: the first column names and opens them.
const props = defineProps<{
    table: string
    columns: RecordColumn[]
    rows: Row[]
    sorted?: Sorted
    busy: boolean
}>()
defineEmits<{ sort: [name: string] }>()

const router = useRouter()
const first = computed(() => props.columns[0]?.id ?? '')
const others = computed(() => props.columns.slice(1))

const inner = useTemplateRef<DataTableHandle>('inner')
defineExpose({ picker: computed(() => inner.value?.picker) })
</script>

<template>
    <DataTable
        ref="inner"
        :rows="rows"
        :columns="columns"
        :sizing-key="widthsKey(table)"
        :visibility-key="columnsKey(table)"
        :sorted="sorted"
        :busy="busy"
        @sort="$emit('sort', $event)"
        @open="router.push($event.to)"
    >
        <template v-for="column in columns" :key="column.id" #[`head-${column.id}`]>
            <FieldTypeIcon :type="column.type" :choices="column.choices" :shape="column.shape" />
            <span class="truncate" :class="{ ident: column.ident }">{{ column.label }}</span>
        </template>
        <template #[`cell-${first}`]="{ row }">
            <RouterLink
                :to="row.to"
                class="flex min-h-9 min-w-0 items-center pointer-coarse:min-h-11"
                :title="row.label"
                :aria-label="t('records.open', { name: row.label })"
                @click.stop
            >
                <span
                    class="truncate group-hover:underline"
                    :class="{ 'ident font-normal': row.unnamed }"
                    >{{ row.label }}</span
                >
            </RouterLink>
        </template>
        <template v-for="column in others" :key="column.id" #[`cell-${column.id}`]="{ row }">
            <RecordCell :cell="row.cells[column.id] ?? { kind: 'empty' }" />
        </template>
    </DataTable>
</template>
