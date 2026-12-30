<script setup lang="ts">
import { computed, defineAsyncComponent, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useSchema } from '@/components/composables/useSchema'
import { useUnsavedGuard } from '@/components/composables/useUnsavedGuard'
import CreateTableLink from '@/components/CreateTableLink.vue'
import EmptyState from '@/components/EmptyState.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import SchemaFrame from '@/components/SchemaFrame.vue'
import TableList from '@/components/TableList.vue'
import { t } from '@/i18n/text'
import TableActions from '@/views/tables/TableActions.vue'
import MapFailed from './map/MapFailed.vue'
import { viewOf } from './mapAddress'
import RecordDetail from './RecordDetail.vue'
import RecordList from './RecordList.vue'
import { askedBy } from './recordAddress'
import { listRoute, recordRoute } from './recordRoutes'
import { pointingNames } from './recordText'
import { useRecordChange } from './useRecordChange'
import { useRecordForm } from './useRecordForm'
import { useRecordPages } from './useRecordPages'

// MapLibre is loaded only when a map opens.
const RecordMapView = defineAsyncComponent({
    loader: () => import('./map/RecordMapView.vue'),
    loadingComponent: LoadingSpinner,
    errorComponent: MapFailed
})

const route = useRoute()
const router = useRouter()
const { schema, errorCode, read } = useSchema()
const form = useRecordForm(() => schema.value)
const pages = useRecordPages((name) => pointingNames(schema.value?.tables[name]))

const query = ref('')
const param = (value: unknown) => (typeof value === 'string' ? value : '')
const table = computed(() => param(route.params.table))
const id = computed(() => param(route.params.id))
const isNew = computed(() => route.name === 'record-new')
const isForm = computed(() => isNew.value || id.value !== '')
const asked = computed(() => askedBy(route.query, schema.value?.tables[table.value]))
const view = computed(() => viewOf(route.query, schema.value?.tables[table.value]))
// A form is not read again for what the address says of its list, nor a list for the map's place.
const listKey = computed(() => (isForm.value ? '' : JSON.stringify([view.value, asked.value])))
const loaded = computed(() => schema.value !== null)

const open = () => {
    if (!schema.value?.tables[table.value]) form.close()
    else if (isNew.value) form.show(table.value, null)
    else if (id.value) void form.load(table.value, id.value)
    else {
        form.close()
        // The map reads its own records.
        if (view.value === 'list') void pages.open(table.value, asked.value)
    }
}

useUnsavedGuard(form.dirty)

watch([table, id, isNew, listKey, loaded], open)

const showList = async () => {
    // What was typed is saved or deleted: the form left is not asked about.
    const name = form.table.value
    form.close()
    await router.replace(listRoute(name, route.query))
}

const showCreated = async (created: string) => {
    const name = form.table.value
    form.close()
    await router.replace(recordRoute(name, created, route.query))
}

const change = useRecordChange({ form, read, showCreated, showList })

const readAgain = async () => {
    await read()
    open()
}

const refresh = () => {
    void read()
    void pages.retry()
}

const undo = () => form.show(form.table.value, form.record.value)

// The menu of the head renamed or dropped the table opened: the form left is not asked about.
const renamed = async (_from: string, to: string) => {
    form.close()
    const { name, params, query } = route
    await router.replace({ name: name ?? 'records-table', params: { ...params, table: to }, query })
}

const dropped = async () => {
    form.close()
    await router.replace({ name: 'records' })
}

const close = () =>
    router.push(isForm.value ? listRoute(table.value, route.query) : { name: 'records' })

// Another table drops the sort and the conditions.
const select = (name: string) =>
    router.push(listRoute(name, name === table.value ? route.query : {}))
</script>

<template>
    <SchemaFrame
        v-model:query="query"
        :data="schema"
        :error-code="errorCode"
        :has-selection="table !== ''"
        :search-placeholder="t('tables.search')"
        :empty-detail-message="t('records.selectOne')"
        @close="close"
        @retry="readAgain"
    >
        <template #create>
            <CreateTableLink />
        </template>
        <template #list="{ data }">
            <TableList
                :schema="data"
                :query="query"
                :selected="table"
                :empty-message="t('records.emptyTables')"
                @select="select"
            />
        </template>
        <template #detail="{ data }">
            <EmptyState
                v-if="!data.tables[table]"
                :title="t('tables.missingTitle')"
                :message="t('tables.missingMessage')"
            />
            <RecordDetail
                v-else-if="isForm"
                :schema="data"
                :table="table"
                :form="form"
                :change="change"
                @undo="undo"
                @retry="open"
            />
            <RecordMapView v-else-if="view === 'map'" :key="table" :schema="data" :table="table" />
            <RecordList v-else :schema="data" :table="table" :pages="pages" @refresh="refresh" />
        </template>
    </SchemaFrame>
    <TableActions
        :schema="schema"
        :read="read"
        :unsaved="form.dirty.value ? form.table.value : ''"
        @renamed="renamed"
        @dropped="dropped"
    />
</template>
