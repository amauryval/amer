<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Download, FilterX, Plus, RotateCw } from '@lucide/vue'
import type { Schema } from '@/api/schema'
import AlertMessage from '@/components/AlertMessage.vue'
import { useTableActions } from '@/components/composables/useTableActions'
import EmptyState from '@/components/EmptyState.vue'
import IconButton from '@/components/IconButton.vue'
import IconLink from '@/components/IconLink.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import ColumnPicker from '@/components/table/ColumnPicker.vue'
import TablePager from '@/components/table/TablePager.vue'
import type { ColumnPickerState } from '@/components/table/types'
import TableHead from '@/components/TableHead.vue'
import { errorText, t } from '@/i18n/text'
import { mapParams } from './mapAddress'
import { addressOf, toggledSort } from './recordAddress'
import { conditionFields } from './recordConditions'
import RecordFilters from './RecordFilters.vue'
import { gridColumns, gridRow } from './recordGrid'
import RecordGrid from './RecordGrid.vue'
import { newRecordRoute, recordRoute } from './recordRoutes'
import { PAGE_SIZE, type RecordPages } from './useRecordPages'
import ViewSwitch from './ViewSwitch.vue'

const props = defineProps<{ schema: Schema; table: string; pages: RecordPages }>()
const emit = defineEmits<{ refresh: [] }>()

const { page, errorCode, problems, loading, previous, next, retry } = props.pages

const route = useRoute()
const router = useRouter()
const { ask } = useTableActions()

const grid = computed(() => gridColumns(props.schema.tables[props.table], route.query))

const sortBy = (name: string) =>
    router.push({ query: toggledSort(route.query, props.schema.tables[props.table], name) })

const clearFilters = () =>
    router.push({ query: addressOf([], route.query.sort, mapParams(route.query)) })

const rows = computed(() => {
    if (!page.value) return []
    const { items, included } = page.value
    const { fields } = grid.value
    const to = (id: string) => recordRoute(props.table, id, route.query)
    return items.map((record) => gridRow(props.schema, props.table, fields, record, included, to))
})

// An empty table offers its one action beside its words, and has nothing to filter.
const isEmpty = computed(
    () => page.value !== null && !page.value.filtered && rows.value.length === 0
)

// The records of the whole table are counted by the schema, those a filter keeps are not.
const count = computed(() =>
    page.value?.filtered ? undefined : props.schema.tables[props.table]?.records
)

const gridRef = useTemplateRef<{ picker?: ColumnPickerState }>('gridRef')
const picker = computed(() => gridRef.value?.picker)

const newRecord = computed(() => newRecordRoute(props.table, route.query))
</script>

<template>
    <div class="flex h-full flex-col">
        <TableHead :name="table" :schema="schema">
            <template v-if="!isEmpty" #actions>
                <IconLink
                    tone="main"
                    named
                    class="max-sm:btn-square max-sm:[&>span]:hidden"
                    :icon="Plus"
                    :label="t('records.add')"
                    :to="newRecord"
                />
            </template>
        </TableHead>
        <div class="flex min-h-80 flex-1 flex-col gap-2 pt-3">
            <RecordFilters
                v-if="!isEmpty"
                :key="table"
                :schema="schema"
                :fields="conditionFields(schema.tables[table])"
                :problems="problems"
            >
                <IconButton
                    tone="plain"
                    :icon="RotateCw"
                    :label="t('records.refresh')"
                    :disabled="loading"
                    @click="emit('refresh')"
                />
                <IconButton
                    tone="plain"
                    :icon="Download"
                    :label="t('dataExport.action')"
                    @click="ask('export', table)"
                />
                <ColumnPicker
                    v-if="picker"
                    :columns="picker.columns"
                    :shown="picker.shown"
                    @toggle="picker.toggle"
                    @reset="picker.reset"
                />
                <ViewSwitch :table="schema.tables[table]" />
            </RecordFilters>
            <AlertMessage v-if="errorCode" type="error" :message="errorText(errorCode)">
                <IconButton
                    tone="plain"
                    named
                    :icon="RotateCw"
                    :label="t('common.retry')"
                    @click="retry"
                />
            </AlertMessage>
            <template v-if="page">
                <EmptyState
                    v-if="rows.length === 0 && page.filtered"
                    :title="t('filters.emptyTitle')"
                    :message="t('filters.emptyMessage')"
                >
                    <IconButton
                        tone="plain"
                        named
                        :icon="FilterX"
                        :label="t('filters.clear')"
                        @click="clearFilters"
                    />
                </EmptyState>
                <EmptyState
                    v-else-if="rows.length === 0"
                    :title="t('records.emptyTitle')"
                    :message="t('records.emptyMessage')"
                >
                    <IconLink
                        tone="main"
                        named
                        :icon="Plus"
                        :label="t('records.add')"
                        :to="newRecord"
                    />
                </EmptyState>
                <template v-else>
                    <RecordGrid
                        :key="table"
                        ref="gridRef"
                        :table="table"
                        :columns="grid.columns"
                        :rows="rows"
                        :sorted="grid.sorted"
                        :busy="loading"
                        @sort="sortBy"
                    />
                    <TablePager
                        :index="page.index"
                        :last="page.next === null"
                        :busy="loading"
                        :page-size="PAGE_SIZE"
                        :shown="rows.length"
                        :count="count"
                        @previous="previous"
                        @next="next"
                    />
                </template>
            </template>
            <LoadingSpinner v-else-if="!errorCode" :message="t('common.loading')" />
        </div>
    </div>
</template>
