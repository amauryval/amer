<script setup lang="ts">
import { computed } from 'vue'
import FormInput from '@/components/form/FormInput.vue'
import { t } from '@/i18n/text'
import type { FieldDraft } from './draft'
import type { Place } from './placement'
import { takes } from './properties'

defineProps<{ texts: (place: Place) => string[] }>()
const field = defineModel<FieldDraft>({ required: true })

const isText = computed(() => field.value.type === 'text')
</script>

<template>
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
</template>
