<script setup lang="ts">
import type { FieldDraft } from '@/views/tables/draft'
import LinkSettings from '@/views/tables/LinkSettings.vue'
import LinkTarget from '@/views/tables/LinkTarget.vue'
import type { FieldProblems } from '@/views/tables/placement'
import { useFieldTexts } from '@/views/tables/useFieldTexts'

const props = defineProps<{ problems: FieldProblems; tables: string[]; tableName: string }>()
const field = defineModel<FieldDraft>({ required: true })

const texts = useFieldTexts(field, () => props.problems)
</script>

<template>
    <div class="flex flex-wrap items-start gap-2">
        <LinkTarget v-model="field" :texts="texts" :tables="tables" :table-name="tableName" />
    </div>
    <div class="grid gap-x-3 sm:grid-cols-2">
        <LinkSettings v-model="field" :texts="texts" />
    </div>
</template>
