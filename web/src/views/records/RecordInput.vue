<script setup lang="ts">
import { computed } from 'vue'
import type { Included } from '@/api/records'
import { holdsFiles, type FieldDefinition, type Schema } from '@/api/schema'
import { toText } from '@/components/fieldValues'
import FormTextarea from '@/components/form/FormTextarea.vue'
import ValueInput from '@/components/ValueInput.vue'
import { t } from '@/i18n/text'
import FileField from './FileField.vue'
import InstantInput from './InstantInput.vue'
import type { DraftValue } from './recordValues'
import RelationField from './RelationField.vue'

const props = defineProps<{
    schema: Schema
    field: FieldDefinition
    included: Included
    errors: string[]
}>()
defineEmits<{ learn: [included: Included]; sending: [sending: boolean] }>()
const value = defineModel<DraftValue>({ required: true })

const text = computed({
    get: () => (typeof value.value === 'string' ? value.value : ''),
    set: (typed: string) => (value.value = typed)
})
const label = computed(() =>
    props.field.required ? t('records.required', { name: props.field.name }) : props.field.name
)
const allowed = computed(() =>
    (props.field.values ?? []).map((choice) => toText(props.field.type, choice))
)
// A text may hold several lines: its input grows with them.
const isFreeText = computed(() => props.field.type === 'text' && allowed.value.length === 0)
</script>

<template>
    <RelationField
        v-if="field.type === 'relation' || field.type === 'relations'"
        v-model="value"
        :schema="schema"
        :field="field"
        :label="label"
        :included="included"
        :errors="errors"
        @learn="$emit('learn', $event)"
    />
    <FileField
        v-else-if="holdsFiles(field.type)"
        v-model="value"
        :field="field"
        :label="label"
        :included="included"
        :errors="errors"
        @learn="$emit('learn', $event)"
        @sending="$emit('sending', $event)"
    />
    <InstantInput
        v-else-if="field.type === 'instant'"
        v-model="text"
        :label="label"
        :errors="errors"
    />
    <FormTextarea v-else-if="isFreeText" v-model="text" :label="label" :errors="errors" :rows="1" />
    <ValueInput
        v-else
        v-model="text"
        :type="field.type"
        :label="label"
        :allowed="allowed"
        :errors="errors"
    />
</template>
