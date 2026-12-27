<script setup lang="ts">
import { computed } from 'vue'
import { ON_DELETE_CHOICES } from '@/api/schema'
import FormCheckbox from '@/components/form/FormCheckbox.vue'
import FormInput from '@/components/form/FormInput.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import FormTextarea from '@/components/form/FormTextarea.vue'
import ValueInput from '@/components/ValueInput.vue'
import { problemTexts, t } from '@/i18n/text'
import type { FieldDraft } from './draft'
import type { FieldProblems, Place } from './placement'
import { takes } from './properties'

const props = defineProps<{ problems: FieldProblems; tables: string[] }>()
const field = defineModel<FieldDraft>({ required: true })

const texts = (place: Place) => (props.problems[place] ?? []).flatMap(problemTexts)

const allowed = computed(() =>
    takes(field.value.type, 'values')
        ? field.value.valuesText.split('\n').filter((line) => line !== '')
        : []
)

const targets = computed(() => {
    const current = field.value.table
    const names =
        current && !props.tables.includes(current) ? [...props.tables, current] : props.tables
    return [
        { value: '', label: t('value.none') },
        ...names.map((name) => ({ value: name, label: name }))
    ]
})

const choices = computed(() =>
    ON_DELETE_CHOICES.map((choice) => ({ value: choice, label: t(`fieldProp.${choice}`) }))
)

// A default written by hand on a relation is shown, and left as it is.
const keptDefault = computed(
    () => field.value.type === 'relation' && !!field.value.original?.default
)

const isText = computed(() => field.value.type === 'text')
</script>

<template>
    <div class="mt-2 grid gap-x-3 sm:grid-cols-2">
        <FormCheckbox
            v-if="takes(field.type, 'unique')"
            v-model="field.unique"
            class="sm:col-span-2"
            :label="t('fieldProp.unique')"
            :errors="texts('unique')"
        />
        <ValueInput
            v-if="takes(field.type, 'default') || keptDefault"
            v-model="field.defaultText"
            :type="field.type"
            :allowed="allowed"
            :label="t('fieldProp.default')"
            :errors="texts('default')"
            :disabled="!takes(field.type, 'default')"
        />
        <FormInput
            v-if="takes(field.type, 'pattern')"
            v-model="field.pattern"
            :label="t('fieldProp.pattern')"
            :errors="texts('pattern')"
        />
        <FormInput
            v-if="takes(field.type, 'min')"
            v-model="field.minText"
            inputmode="decimal"
            :label="t(isText ? 'fieldProp.minLength' : 'fieldProp.min')"
            :errors="texts('min')"
        />
        <FormInput
            v-if="takes(field.type, 'max')"
            v-model="field.maxText"
            inputmode="decimal"
            :label="t(isText ? 'fieldProp.maxLength' : 'fieldProp.max')"
            :errors="texts('max')"
        />
        <FormTextarea
            v-if="takes(field.type, 'values')"
            v-model="field.valuesText"
            class="sm:col-span-2"
            :label="t('fieldProp.values')"
            :errors="texts('values')"
        />
        <FormSelect
            v-if="takes(field.type, 'table')"
            v-model="field.table"
            :label="t('fieldProp.table')"
            :options="targets"
            :errors="texts('table')"
        />
        <FormSelect
            v-if="takes(field.type, 'on_delete')"
            v-model="field.onDelete"
            :label="t('fieldProp.onDelete')"
            :options="choices"
            :errors="texts('on_delete')"
        />
    </div>
</template>
