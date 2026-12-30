<script setup lang="ts">
import { computed } from 'vue'
import FormInput from '@/components/form/FormInput.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import { t } from '@/i18n/text'
import { COMMON_SRIDS, projectionText } from './projections'

// An EPSG code, proposed or typed: two cells of the grid that holds them.
defineProps<{ errors: string[] }>()
const srid = defineModel<string>({ required: true })

const projections = [
    ...COMMON_SRIDS.map((code) => ({ value: String(code), label: projectionText(code) })),
    { value: '', label: t('geometry.projection.other') }
]

// A code typed that is not proposed is another one.
const proposed = computed(() =>
    COMMON_SRIDS.some((code) => String(code) === srid.value) ? srid.value : ''
)

const hint = computed(() => {
    if (proposed.value) return undefined
    const code = Number(srid.value)
    return code ? projectionText(code) + ' — ' + t('geometry.utmHint') : t('geometry.utmHint')
})
</script>

<template>
    <FormSelect
        :model-value="proposed"
        :label="t('fieldProp.srid')"
        :options="projections"
        @update:model-value="srid = $event"
    />
    <FormInput
        v-model="srid"
        inputmode="numeric"
        :label="t('geometry.code')"
        :hint="hint"
        :errors="errors"
    />
</template>
