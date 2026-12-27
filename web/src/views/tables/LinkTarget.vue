<script setup lang="ts">
import { computed } from 'vue'
import FormInput from '@/components/form/FormInput.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import { t } from '@/i18n/text'
import { linkTo, OWN_TABLE, type FieldDraft } from './draft'
import type { Place } from './placement'

const props = defineProps<{
    texts: (place: Place) => string[]
    tables: string[]
    tableName: string
}>()
const field = defineModel<FieldDraft>({ required: true })

const targets = computed(() => {
    const names = [...new Set([...props.tables, field.value.table].filter(Boolean))]
    const name = props.tableName
    return [
        { value: '', label: t('links.choose') },
        { value: OWN_TABLE, label: name ? t('links.itself', { name }) : t('links.itselfUnnamed') },
        ...names.map((other) => ({ value: other, label: other }))
    ]
})
</script>

<template>
    <FormSelect
        class="flex-1 basis-40"
        :model-value="field.own ? OWN_TABLE : field.table"
        :label="t('links.target')"
        :options="targets"
        :errors="texts('table')"
        @update:model-value="linkTo(field, $event, tableName)"
    />
    <FormInput
        v-model="field.name"
        class="flex-1 basis-40"
        :label="t('fieldProp.name')"
        :errors="texts('row')"
    />
</template>
