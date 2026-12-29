<script setup lang="ts">
import type { FieldDraft, TableDraft } from '@/views/tables/draft'
import KeyForm from '@/views/tables/KeyForm.vue'
import type { FieldProblems } from '@/views/tables/placement'
import { useFieldTexts } from '@/views/tables/useFieldTexts'

const props = defineProps<{ draft: TableDraft; problems: FieldProblems; tables: string[] }>()
const emit = defineEmits<{ hold: [holder: number | null] }>()
const field = defineModel<FieldDraft>({ required: true })

const texts = useFieldTexts(field, () => props.problems)
</script>

<template>
    <KeyForm
        v-model="field"
        :draft="draft"
        :texts="texts"
        :tables="tables"
        @hold="emit('hold', $event)"
    />
</template>
