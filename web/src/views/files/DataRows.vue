<script setup lang="ts">
import { computed, defineAsyncComponent, useTemplateRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { FilterX, RotateCw } from '@lucide/vue'
import { listRows, type FileColumns } from '@/api/dataFiles'
import AlertMessage from '@/components/AlertMessage.vue'
import { PAGE_SIZE, usePages } from '@/components/composables/usePages'
import EmptyState from '@/components/EmptyState.vue'
import IconButton from '@/components/IconButton.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import ColumnPicker from '@/components/table/ColumnPicker.vue'
import TablePager from '@/components/table/TablePager.vue'
import type { ColumnPickerState } from '@/components/table/types'
import { t } from '@/i18n/text'
import MapFailed from '@/views/records/map/MapFailed.vue'
import MapFieldSelect from '@/views/records/map/MapFieldSelect.vue'
import { geometryFields, mapFieldOf, viewOf, withField } from '@/views/records/mapAddress'
import {
    addressOf,
    askedAmong,
    keysAmong,
    sortedOf,
    toggledAmong
} from '@/views/records/recordAddress'
import RecordFilters from '@/views/records/RecordFilters.vue'
import ViewSwitch from '@/views/records/ViewSwitch.vue'
import {
    dataColumns,
    dataRows,
    definitionOf,
    fieldsOf,
    filterFields,
    sortNames
} from './dataColumns'
import { dataFailureText } from './dataFailure'
import DataGrid from './DataGrid.vue'
import { dataParams } from './dataRoute'

// MapLibre is loaded only when a map opens.
const DataMap = defineAsyncComponent({
    loader: () => import('./DataMap.vue'),
    loadingComponent: LoadingSpinner,
    errorComponent: MapFailed
})

const props = defineProps<{
    id: string
    table: FileColumns
    correctable: boolean
    revision: number
}>()
const emit = defineEmits<{ refresh: []; type: [name: string] }>()

const route = useRoute()
const router = useRouter()

const fields = computed(() => fieldsOf(props.table.columns))
const definition = computed(() => definitionOf(fields.value))
const filterable = computed(() => filterFields(fields.value))
const sortable = computed(() => sortNames(fields.value))
const view = computed(() => viewOf(route.query, definition.value))
const geometries = computed(() => geometryFields(definition.value))
const shownGeometry = computed(() => mapFieldOf(route.query, definition.value))

const asked = computed(() => askedAmong(route.query, filterable.value, sortable.value))
const pages = usePages((id, list, cursor, signal) =>
    listRows(id, { ...list, limit: PAGE_SIZE, cursor }, signal)
)
const { page, failure, problems, loading, previous, next } = pages

watch(
    () => JSON.stringify(asked.value),
    () => void pages.open(props.id, asked.value),
    { immediate: true }
)
watch(
    () => props.revision,
    () => void pages.restart()
)

// A cursor refused is of a former content.
const retry = () =>
    problems.value.some(({ path }) => path === 'cursor') ? pages.restart() : pages.retry()

const rows = computed(() => dataRows(fields.value, page.value?.items ?? []))
const columns = computed(() => dataColumns(fields.value))
const found = computed(() => new Map(props.table.columns.map((column) => [column.name, column])))
const sorted = computed(() => sortedOf(keysAmong(route.query, sortable.value)))

const sortBy = (name: string) =>
    router.push({ query: toggledAmong(route.query, sortable.value, name) })
const chooseField = (name: string) => router.push({ query: withField(route.query, name) })
const clearFilters = () =>
    router.push({ query: addressOf([], route.query.sort, dataParams(route.query)) })

const gridRef = useTemplateRef<{ picker?: ColumnPickerState }>('gridRef')
const picker = computed(() => gridRef.value?.picker)
</script>

<template>
    <div class="flex min-h-96 flex-1 flex-col gap-2">
        <RecordFilters :fields="filterable" :problems="problems" :kept="dataParams">
            <MapFieldSelect
                v-if="view === 'map'"
                :fields="geometries"
                :field="shownGeometry?.name ?? ''"
                @choose="chooseField"
            />
            <IconButton
                tone="plain"
                :icon="RotateCw"
                :label="t('data.refresh')"
                :disabled="loading"
                @click="emit('refresh')"
            />
            <ColumnPicker
                v-if="picker && view === 'list'"
                :columns="picker.columns"
                :shown="picker.shown"
                @toggle="picker.toggle"
                @reset="picker.reset"
            />
            <ViewSwitch :table="definition" />
        </RecordFilters>
        <AlertMessage
            v-if="failure && view === 'list'"
            type="error"
            :message="dataFailureText(failure.code, failure.params)"
        >
            <IconButton
                tone="plain"
                named
                :icon="RotateCw"
                :label="t('common.retry')"
                @click="retry"
            />
        </AlertMessage>
        <!-- The map shows the whole file: it waits for no page. -->
        <DataMap
            v-if="view === 'map' && shownGeometry"
            :id="id"
            :key="shownGeometry.name"
            :field="shownGeometry"
            :fields="fields"
            :columns="columns"
            :filters="asked.filters ?? []"
            :revision="revision"
            @clear="clearFilters"
        />
        <template v-else-if="page">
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
                :title="t('data.emptyTitle')"
                :message="t('data.emptyMessage')"
            />
            <template v-else>
                <DataGrid
                    ref="gridRef"
                    :file-id="id"
                    :columns="columns"
                    :found="found"
                    :rows="rows"
                    :sorted="sorted"
                    :busy="loading"
                    :correctable="correctable"
                    @sort="sortBy"
                    @type="emit('type', $event)"
                />
                <TablePager
                    :index="page.index"
                    :last="page.next === null"
                    :busy="loading"
                    :page-size="PAGE_SIZE"
                    :shown="rows.length"
                    :count="page.filtered ? undefined : table.rows"
                    @previous="previous"
                    @next="next"
                />
            </template>
        </template>
        <LoadingSpinner v-else-if="!failure" :message="t('data.reading')" />
    </div>
</template>
