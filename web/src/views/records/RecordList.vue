<script setup lang="ts">
import { computed } from 'vue'
import { ChevronLeft, ChevronRight, Plus, RotateCw } from '@lucide/vue'
import { idOf, type RecordData } from '@/api/records'
import type { FieldDefinition, Schema } from '@/api/schema'
import AlertMessage from '@/components/AlertMessage.vue'
import EmptyState from '@/components/EmptyState.vue'
import IconButton from '@/components/IconButton.vue'
import IconLink from '@/components/IconLink.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import { errorText, t } from '@/i18n/text'
import { cellText, labelOf, servedFields } from './recordText'
import type { RecordPages } from './useRecordPages'

const props = defineProps<{ schema: Schema; table: string; pages: RecordPages }>()
const emit = defineEmits<{ refresh: [] }>()

const { page, errorCode, loading, previous, next, retry } = props.pages

const columns = computed(() => {
    const created: FieldDefinition = { name: 'created_at', type: 'instant' }
    return [...servedFields(props.schema.tables[props.table]), created].map((field) => ({
        field,
        title: field === created ? t('records.createdAt') : field.name
    }))
})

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

const newRecord = computed(() => ({ name: 'record-new', params: { table: props.table } }))
</script>

<template>
    <div class="flex flex-col gap-3">
        <div class="flex flex-wrap items-center justify-between gap-2">
            <h2 class="min-w-0 truncate text-lg font-semibold">{{ table }}</h2>
            <div class="flex gap-2">
                <IconLink :icon="Plus" :label="t('records.add')" :to="newRecord" />
                <IconButton
                    :icon="RotateCw"
                    :label="t('records.refresh')"
                    variant="ghost"
                    :disabled="loading"
                    @click="emit('refresh')"
                />
            </div>
        </div>
        <AlertMessage v-if="errorCode" type="error" :message="errorText(errorCode)">
            <IconButton :icon="RotateCw" :label="t('common.retry')" @click="retry" />
        </AlertMessage>
        <template v-if="page">
            <template v-if="rows.length === 0">
                <EmptyState :title="t('records.emptyTitle')" :message="t('records.emptyMessage')" />
                <IconLink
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
                            <th v-for="column in columns" :key="column.field.name" scope="col">
                                {{ column.title }}
                            </th>
                        </tr>
                    </thead>
                    <tbody>
                        <tr v-for="row in rows" :key="row.id">
                            <td v-for="(cell, position) in row.cells" :key="position">
                                <RouterLink
                                    v-if="position === 0"
                                    class="link block max-w-60 truncate"
                                    :to="{ name: 'record', params: { table, id: row.id } }"
                                    :title="t('records.open', { name: row.label })"
                                    :aria-label="t('records.open', { name: row.label })"
                                >
                                    {{ cell }}
                                </RouterLink>
                                <span v-else class="block max-w-60 truncate">{{ cell }}</span>
                            </td>
                        </tr>
                    </tbody>
                </table>
            </div>
            <div class="flex items-center justify-end gap-2">
                <IconButton
                    :icon="ChevronLeft"
                    :label="t('records.previous')"
                    variant="ghost"
                    :disabled="loading || page.index === 0"
                    @click="previous"
                />
                <span class="text-sm" role="status">{{
                    t('records.page', { number: page.index + 1 })
                }}</span>
                <IconButton
                    :icon="ChevronRight"
                    :label="t('records.next')"
                    variant="ghost"
                    :disabled="loading || page.next === null"
                    @click="next"
                />
            </div>
        </template>
        <LoadingSpinner v-else-if="!errorCode" :message="t('common.loading')" />
    </div>
</template>
