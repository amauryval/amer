<script setup lang="ts">
import { computed } from 'vue'
import { Plus } from '@lucide/vue'
import type { Schema } from '@/api/schema'
import { countText, t } from '@/i18n/text'
import { accessOfTable } from './access'
import EmptyState from './EmptyState.vue'
import IconLink from './IconLink.vue'
import ListRow from './ListRow.vue'
import { referencedTables } from './references'
import SeaMark from './SeaMark.vue'

const props = defineProps<{
    schema: Schema
    query: string
    selected: string
    emptyMessage: string
    // A table is being created: its form holds the main action.
    drafting?: boolean
}>()
defineEmits<{ select: [name: string] }>()

const names = computed(() => Object.keys(props.schema.tables).sort())

const rows = computed(() => {
    const wanted = props.query.trim().toLowerCase()
    return names.value
        .filter((name) => name.toLowerCase().includes(wanted))
        .flatMap((name) => {
            const table = props.schema.tables[name]
            if (!table) return []
            const references = referencedTables(table).join(', ')
            return [{ name, table, access: accessOfTable(table), references }]
        })
})
</script>

<template>
    <EmptyState v-if="names.length === 0" :title="t('tables.emptyTitle')" :message="emptyMessage">
        <IconLink
            v-if="!drafting"
            tone="main"
            named
            :icon="Plus"
            :label="t('tables.add')"
            :to="{ name: 'tables', query: { create: '1' } }"
        />
    </EmptyState>
    <p v-else-if="rows.length === 0" class="text-sm">{{ t('tables.noMatch') }}</p>
    <ListRow
        v-for="row in rows"
        :key="row.name"
        ident
        :label="row.name"
        :selected="row.name === selected"
        @select="$emit('select', row.name)"
    >
        <template #badges>
            <SeaMark :access="row.access" />
        </template>
        <span
            class="flex w-full min-w-0 items-center gap-x-3 text-xs whitespace-nowrap text-base-content/65"
        >
            <span class="shrink-0">{{ countText('tables.records', row.table.records) }}</span>
            <span
                v-if="row.table.component"
                class="min-w-0 truncate"
                :title="t('tables.component', { name: row.table.component })"
                >{{ t('tables.component', { name: row.table.component }) }}</span
            >
            <template v-if="row.references">
                <span
                    class="ident min-w-0 truncate"
                    :title="t('tables.referencesLabel', { names: row.references })"
                    aria-hidden="true"
                    >{{ t('tables.references', { names: row.references }) }}</span
                >
                <span class="sr-only">{{
                    t('tables.referencesLabel', { names: row.references })
                }}</span>
            </template>
        </span>
    </ListRow>
</template>
