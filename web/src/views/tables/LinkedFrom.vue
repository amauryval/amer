<script setup lang="ts">
import DetailSection from '@/components/DetailSection.vue'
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
    <DetailSection v-if="links.length > 0" :title="t('links.from')">
        <ul class="divide-y divide-(--rule) border-y border-(--rule) text-sm">
            <li v-for="link in links" :key="`${link.table}.${link.field}`">
                <RouterLink
                    class="ident link-hover link flex min-h-10 items-center break-all pointer-coarse:min-h-11"
                    :to="{ name: 'table', params: { table: link.table } }"
                >
                    {{ t('links.reference', { from: link.table, field: link.field, to: name }) }}
                </RouterLink>
            </li>
        </ul>
    </DetailSection>
</template>
