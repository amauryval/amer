<script setup lang="ts">
import { computed } from 'vue'
import FormInput from '@/components/form/FormInput.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import { t } from '@/i18n/text'
import { linkTo, type FieldDraft } from './draft'
import type { Place } from './placement'

const props = defineProps<{
    texts: (place: Place) => string[]
    tables: string[]
    tableName: string
}>()
const field = defineModel<FieldDraft>({ required: true })

const targets = computed(() => {
    const names = [...new Set([...props.tables, field.value.table].filter(Boolean))]
    return [
        { value: '', label: t('links.choose') },
        ...names.map((name) => ({
            value: name,
            label: name === props.tableName ? t('links.itself', { name }) : name
        }))
    ]
})
</script>

<template>
    <FormSelect
        class="flex-1 basis-40"
        :model-value="field.table"
        :label="t('links.target')"
        :options="targets"
        :errors="texts('table')"
        @update:model-value="linkTo(field, $event)"
    />
    <FormInput
        v-model="field.name"
        class="flex-1 basis-40"
        :label="t('fieldProp.name')"
        :errors="texts('row')"
    />
</template>
