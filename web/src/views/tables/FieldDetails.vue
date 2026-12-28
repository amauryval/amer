<script setup lang="ts">
import { computed } from 'vue'
import FormCheckbox from '@/components/form/FormCheckbox.vue'
import FormInput from '@/components/form/FormInput.vue'
import FormTextarea from '@/components/form/FormTextarea.vue'
import ValueInput from '@/components/ValueInput.vue'
import { t } from '@/i18n/text'
import AcceptSettings from './AcceptSettings.vue'
import type { FieldDraft } from './draft'
import type { Place } from './placement'
import { takes } from './properties'

defineProps<{ texts: (place: Place) => string[] }>()
const field = defineModel<FieldDraft>({ required: true })

const allowed = computed(() =>
    takes(field.value.type, 'values')
        ? field.value.valuesText.split('\n').filter((line) => line !== '')
        : []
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
        <AcceptSettings
            v-if="takes(field.type, 'accept')"
            v-model="field.accept"
            class="sm:col-span-2"
            :errors="texts('accept')"
        />
        <ValueInput
            v-if="takes(field.type, 'default')"
            v-model="field.defaultText"
            :type="field.type"
            :allowed="allowed"
            :label="t('fieldProp.default')"
            :errors="texts('default')"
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
    </div>
</template>
