<script setup lang="ts">
// The list of the tables, the same on each tab of a table, beside what the tab shows of the one chosen.
import { computed, ref } from 'vue'
import type { Schema } from '@/api/schema'
import AccessLegend from '@/components/AccessLegend.vue'
import CreateTableLink from '@/components/CreateTableLink.vue'
import SchemaFrame from '@/components/SchemaFrame.vue'
import TableList from '@/components/TableList.vue'
import { t } from '@/i18n/text'
import ImportTable from './ImportTable.vue'

const props = defineProps<{
    schema: Schema | null
    errorCode: string | null
    selected: string
    // Something is shown beside the list: a table chosen, or one being created.
    hasSelection: boolean
    drafting?: boolean
    emptyMessage: string
    emptyDetailMessage: string
}>()
const emit = defineEmits<{ select: [name: string]; close: []; retry: [] }>()
defineSlots<{ detail?: (props: { data: Schema }) => unknown }>()

const query = ref('')
const hasTables = computed(() => Object.keys(props.schema?.tables ?? {}).length > 0)
</script>

<template>
    <SchemaFrame
        v-model:query="query"
        :data="schema"
        :error-code="errorCode"
        :has-selection="hasSelection"
        :search-placeholder="t('tables.search')"
        :empty-detail-message="emptyDetailMessage"
        @close="emit('close')"
        @retry="emit('retry')"
    >
        <template #create>
            <CreateTableLink />
            <ImportTable />
        </template>
        <template #list="{ data }">
            <TableList
                :schema="data"
                :query="query"
                :selected="selected"
                :drafting="drafting"
                :empty-message="emptyMessage"
                @select="emit('select', $event)"
            >
                <template #empty-actions><ImportTable named /></template>
            </TableList>
        </template>
        <template #foot>
            <AccessLegend v-if="hasTables" />
        </template>
        <template #detail="{ data }">
            <slot name="detail" :data="data" />
        </template>
    </SchemaFrame>
</template>
