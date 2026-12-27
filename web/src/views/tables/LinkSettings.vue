<script setup lang="ts">
import { computed } from 'vue'
import { ON_DELETE_CHOICES } from '@/api/schema'
import FormCheckbox from '@/components/form/FormCheckbox.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import { t } from '@/i18n/text'
import type { FieldDraft } from './draft'
import type { Place } from './placement'

defineProps<{ texts: (place: Place) => string[] }>()
const field = defineModel<FieldDraft>({ required: true })

const counts = [
    { value: 'relation', label: t('links.one') },
    { value: 'relations', label: t('links.many') }
]

const setCount = (count: string) =>
    (field.value.type = count === 'relations' ? 'relations' : 'relation')

const onDelete = ON_DELETE_CHOICES.map((choice) => ({ value: choice, label: t(`links.${choice}`) }))

const isMany = computed(() => field.value.type === 'relations')
</script>

<template>
    <FormSelect
        :model-value="field.type"
        :label="t('links.count')"
        :options="counts"
        @update:model-value="setCount"
    />
    <FormSelect
        v-model="field.onDelete"
        :label="t('links.onDelete')"
        :options="onDelete"
        :errors="texts('on_delete')"
    />
    <template v-if="!isMany">
        <FormCheckbox
            v-model="field.required"
            :label="t('links.required')"
            :errors="texts('required')"
        />
        <FormCheckbox v-model="field.unique" :label="t('links.unique')" :errors="texts('unique')" />
    </template>
</template>
