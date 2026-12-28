<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ChevronLeft, ChevronRight, FilterX, Pencil, Plus, RotateCw } from '@lucide/vue'
import { idOf, type RecordData } from '@/api/records'
import type { FieldDefinition, Schema } from '@/api/schema'
import AlertMessage from '@/components/AlertMessage.vue'
import EmptyState from '@/components/EmptyState.vue'
import IconButton from '@/components/IconButton.vue'
import IconLink from '@/components/IconLink.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import { errorText, t } from '@/i18n/text'
import { addressOf, isSortable, sortKeys, toggledSort } from './recordAddress'
import RecordFilters from './RecordFilters.vue'
import { newRecordRoute, recordRoute } from './recordRoutes'
import { cellText, labelOf, servedFields } from './recordText'
import SortHeader, { type Direction } from './SortHeader.vue'
import type { RecordPages } from './useRecordPages'

const props = defineProps<{ schema: Schema; table: string; pages: RecordPages }>()
const emit = defineEmits<{ refresh: [] }>()

const { page, errorCode, problems, loading, previous, next, retry } = props.pages

const route = useRoute()
const router = useRouter()

const directionOf = (key: string | undefined, name: string): Direction => {
    if (key === name) return 'ascending'
    return key === `-${name}` ? 'descending' : undefined
}

const columns = computed(() => {
    const table = props.schema.tables[props.table]
    const created: FieldDefinition = { name: 'created_at', type: 'instant' }
    const [sorted] = sortKeys(route.query, table)
    return [...servedFields(table), created].map((field) => ({
        field,
        title: field === created ? t('records.createdAt') : field.name,
        sortable: isSortable(field),
        direction: directionOf(sorted, field.name)
    }))
})

const sortBy = (name: string) =>
    router.push({ query: toggledSort(route.query, props.schema.tables[props.table], name) })

const clearFilters = () => router.push({ query: addressOf([], route.query.sort) })

const rows = computed(() => {
    if (!page.value) return []
    const { items, included } = page.value
    return items.map((record: RecordData) => ({
        id: idOf(record),
        label: labelOf(props.schema.tables[props.table], record),
        cells: columns.value.map(
            ({ field }) => cellText(props.schema, field, record, included) || t('value.none')
        )
    }))
})

const openedRoute = (id: string) => recordRoute(props.table, id, route.query)

// A click made to select a text opens nothing.
const openRow = (id: string) => {
    if (!window.getSelection()?.toString()) void router.push(openedRoute(id))
}

const newRecord = computed(() => newRecordRoute(props.table, route.query))
</script>

<template>
    <div class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-2">
            <h2 class="min-w-0 truncate text-lg font-semibold">{{ table }}</h2>
            <div class="flex gap-2">
                <IconLink tone="create" :icon="Plus" :label="t('records.add')" :to="newRecord" />
                <IconButton
                    tone="open"
                    :icon="RotateCw"
                    :label="t('records.refresh')"
                    :disabled="loading"
                    @click="emit('refresh')"
                />
            </div>
        </div>
        <RecordFilters :key="table" :schema="schema" :table="table" :problems="problems" />
        <AlertMessage v-if="errorCode" type="error" :message="errorText(errorCode)">
            <IconButton tone="open" :icon="RotateCw" :label="t('common.retry')" @click="retry" />
        </AlertMessage>
        <template v-if="page">
            <template v-if="rows.length === 0 && page.filtered">
                <EmptyState :title="t('filters.emptyTitle')" :message="t('filters.emptyMessage')" />
                <IconButton
                    tone="remove"
                    class="self-center"
                    :icon="FilterX"
                    :label="t('filters.clear')"
                    @click="clearFilters"
                />
            </template>
            <template v-else-if="rows.length === 0">
                <EmptyState :title="t('records.emptyTitle')" :message="t('records.emptyMessage')" />
                <IconLink
                    tone="create"
                    class="self-center"
                    :icon="Plus"
                    :label="t('records.add')"
                    :to="newRecord"
                />
            </template>
            <div v-else class="overflow-x-auto" :aria-busy="loading">
                <table class="table table-sm">
                    <thead>
                        <tr>
                            <th scope="col">
                                <span class="sr-only">{{ t('records.edit') }}</span>
                            </th>
                            <SortHeader
                                v-for="column in columns"
                                :key="column.field.name"
                                :title="column.title"
                                :sortable="column.sortable"
                                :direction="column.direction"
                                @sort="sortBy(column.field.name)"
                            />
                        </tr>
                    </thead>
                    <tbody>
                        <tr
                            v-for="row in rows"
                            :key="row.id"
                            class="cursor-pointer hover:bg-base-content/4"
                            @click="openRow(row.id)"
                        >
                            <td>
                                <IconLink
                                    tone="open"
                                    :icon="Pencil"
                                    :label="t('records.open', { name: row.label })"
                                    :to="openedRoute(row.id)"
                                    @click.stop
                                />
                            </td>
                            <td v-for="(cell, position) in row.cells" :key="position">
                                <span class="block max-w-60 truncate">{{ cell }}</span>
                            </td>
                        </tr>
                    </tbody>
                </table>
            </div>
            <div class="flex items-center justify-end gap-2">
                <IconButton
                    tone="move"
                    :icon="ChevronLeft"
                    :label="t('records.previous')"
                    :disabled="loading || page.index === 0"
                    @click="previous"
                />
                <span class="text-sm" role="status">{{
                    t('records.page', { number: page.index + 1 })
                }}</span>
                <IconButton
                    tone="move"
                    :icon="ChevronRight"
                    :label="t('records.next')"
                    :disabled="loading || page.next === null"
                    @click="next"
                />
            </div>
        </template>
        <LoadingSpinner v-else-if="!errorCode" :message="t('common.loading')" />
    </div>
</template>
