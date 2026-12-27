<script setup lang="ts">
import { computed } from 'vue'
import type { Schema } from '@/api/schema'
import { t } from '@/i18n/text'

const props = defineProps<{ schema: Schema; name: string }>()

const links = computed(() =>
    Object.entries(props.schema.tables)
        .filter(([table]) => table !== props.name)
        .flatMap(([table, { fields }]) =>
            fields
                .filter((field) => field.table === props.name)
                .map((field) => ({ table, field: field.name }))
        )
)
</script>

<template>
    <section v-if="links.length > 0" class="space-y-2">
        <h3 class="eyebrow">{{ t('links.from') }}</h3>
        <ul class="space-y-1 text-sm">
            <li v-for="link in links" :key="`${link.table}.${link.field}`">
                <RouterLink class="link" :to="{ name: 'table', params: { table: link.table } }">
                    {{ t('links.reference', { from: link.table, field: link.field, to: name }) }}
                </RouterLink>
            </li>
        </ul>
    </section>
</template>
