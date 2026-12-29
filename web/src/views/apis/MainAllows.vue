<script setup lang="ts">
import type { Operation } from '@/api/apis'
import DetailSection from '@/components/DetailSection.vue'
import { t } from '@/i18n/text'
import AllowedOperations from './AllowedOperations.vue'
import type { ServedTableDraft } from './contentDraft'

// What the main API allows on each table: the rest of it follows the tables.
const tables = defineModel<ServedTableDraft[]>({ required: true })

const allow = (table: string, allows: Operation[]) =>
    (tables.value = tables.value.map((one) => (one.table === table ? { ...one, allows } : one)))
</script>

<template>
    <DetailSection :title="t('apis.mainAllows')">
        <p class="text-sm">{{ t('apis.frontsOnly') }}</p>
        <p class="text-xs text-base-content/65">{{ t('apis.opensNothing') }}</p>
        <p v-if="tables.length === 0" class="text-sm">{{ t('apis.noTables') }}</p>
        <section
            v-for="table in tables"
            :key="table.table"
            class="rounded-field border border-(--rule) px-2 pt-2"
        >
            <h4 class="ident truncate text-sm font-semibold">{{ table.name }}</h4>
            <AllowedOperations
                :name="table.name"
                :model-value="table.allows"
                @update:model-value="allow(table.table, $event)"
            />
        </section>
    </DetailSection>
</template>
