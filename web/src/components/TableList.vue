<script setup lang="ts">
import { computed } from 'vue'
import type { Schema } from '@/api/schema'
import { countText, t } from '@/i18n/text'
import EmptyState from './EmptyState.vue'
import ListRow from './ListRow.vue'

const props = defineProps<{
    schema: Schema
    query: string
    selected: string
    emptyMessage: string
}>()
defineEmits<{ select: [name: string] }>()

const names = computed(() => Object.keys(props.schema.tables).sort())

const rows = computed(() => {
    const wanted = props.query.trim().toLowerCase()
    return names.value
        .filter((name) => name.toLowerCase().includes(wanted))
        .flatMap((name) => {
            const table = props.schema.tables[name]
            return table ? [{ name, table }] : []
        })
})
</script>

<template>
    <EmptyState
        v-if="names.length === 0"
        :title="t('tables.emptyTitle')"
        :message="schema.read_only ? t(`schema.${schema.read_only}`) : emptyMessage"
    />
    <p v-else-if="rows.length === 0" class="text-sm">{{ t('tables.noMatch') }}</p>
    <ListRow
        v-for="row in rows"
        :key="row.name"
        :label="row.name"
        :selected="row.name === selected"
        @select="$emit('select', row.name)"
    >
        <template #badges>
            <span class="badge badge-sm" :class="row.table.api ? 'badge-success' : 'badge-ghost'">{{
                t(row.table.api ? 'tables.served' : 'tables.notServed')
            }}</span>
        </template>
        <span class="flex flex-wrap items-center gap-2 text-xs text-base-content/65">
            {{ countText('tables.records', row.table.records) }}
            <span v-if="row.table.component" class="badge badge-sm badge-outline">{{
                t('tables.component', { name: row.table.component })
            }}</span>
        </span>
    </ListRow>
</template>
