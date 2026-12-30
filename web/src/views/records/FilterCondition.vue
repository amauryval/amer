<script setup lang="ts">
import { computed } from 'vue'
import { X } from '@lucide/vue'
import type { Problem } from '@/api/problems'
import type { FieldDefinition, Schema } from '@/api/schema'
import { toText } from '@/components/fieldValues'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import IconButton from '@/components/IconButton.vue'
import ValueInput from '@/components/ValueInput.vue'
import { problemTexts, t } from '@/i18n/text'
import InstantInput from './InstantInput.vue'
import { paramOf } from './recordAddress'
import {
    allowedValues,
    fieldTitle,
    isValueless,
    operatorsOf,
    operatorText,
    type Condition,
    type Operator
} from './recordConditions'
import RelationCondition from './RelationCondition.vue'

const props = defineProps<{
    // None without relations to choose among.
    schema?: Schema
    fields: FieldDefinition[]
    condition: Condition
    position: number
    problems: Problem[]
}>()
const emit = defineEmits<{
    field: [name: string]
    operator: [operator: Operator]
    type: [text: string, chosen: boolean]
    remove: []
}>()

const field = computed(() => props.fields.find((other) => other.name === props.condition.field))
const operators = computed(() => (field.value ? operatorsOf(field.value) : []))
const fieldOptions = computed(() =>
    props.fields.map((one) => ({ value: one.name, label: fieldTitle(one) }))
)
const operatorOptions = computed(() => {
    const { value } = field
    if (!value) return []
    return operators.value.map((operator) => ({
        value: operator,
        label: operatorText(value, operator)
    }))
})

const chooseOperator = (value: string) => {
    const operator = operators.value.find((other) => other === value)
    if (operator) emit('operator', operator)
}

const allowed = computed(() => {
    const { value } = field
    return value ? allowedValues(value).map((choice) => toText(value.type, choice)) : []
})
const isChoice = computed(() => field.value?.type === 'boolean' || allowed.value.length > 0)
const isRelation = computed(
    () => field.value?.type === 'relation' || field.value?.type === 'relations'
)

const errors = computed(() => {
    const { condition, problems } = props
    if (condition.wrong) {
        const params = { type: field.value?.type }
        return problemTexts({ path: '', code: 'type', params })
    }
    if (condition.applied === null) return []
    const param = paramOf(condition)
    return problems.filter(({ path }) => path === param).flatMap(problemTexts)
})

const label = computed(() => t('filters.value', { position: props.position }))
</script>

<template>
    <li
        v-if="field"
        class="grid grid-cols-[1fr_1fr_auto] items-start gap-x-2 gap-y-1 py-1.5 sm:flex sm:py-0.5 [&_.fieldset]:py-0 [&_.fieldset-legend]:sr-only"
    >
        <div class="min-w-0 sm:w-44">
            <FormSelect
                :model-value="condition.field"
                :label="t('filters.field', { position })"
                :options="fieldOptions"
                @update:model-value="emit('field', $event)"
            />
        </div>
        <div class="min-w-0 sm:w-44">
            <FormSelect
                :model-value="condition.operator"
                :label="t('filters.operator', { position })"
                :options="operatorOptions"
                @update:model-value="chooseOperator"
            />
        </div>
        <div class="order-last col-span-3 min-w-0 sm:order-none sm:w-64">
            <FieldErrors v-if="isValueless(condition.operator)" :errors="errors" />
            <RelationCondition
                v-else-if="isRelation && schema"
                :schema="schema"
                :field="field"
                :label="label"
                :value="condition.text"
                :errors="errors"
                @choose="emit('type', $event, true)"
            />
            <InstantInput
                v-else-if="field.type === 'instant'"
                :model-value="condition.text"
                :label="label"
                :errors="errors"
                @update:model-value="emit('type', $event, false)"
            />
            <ValueInput
                v-else
                :model-value="condition.text"
                :type="field.type"
                :label="label"
                :allowed="allowed"
                :errors="errors"
                @update:model-value="emit('type', $event, isChoice)"
            />
        </div>
        <IconButton
            tone="remove"
            :icon="X"
            :label="t('filters.remove', { position })"
            @click="emit('remove')"
        />
    </li>
</template>
