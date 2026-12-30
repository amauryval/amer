<script setup lang="ts">
import { computed } from 'vue'
import { GEOJSON_TYPES, SHAPES } from '@/api/schema'
import FormInput from '@/components/form/FormInput.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import HelpLink from '@/components/HelpLink.vue'
import { t } from '@/i18n/text'
import type { FieldDraft } from './draft'
import type { Place } from './placement'
import { COMMON_SRIDS, projectionText } from './projections'

defineProps<{ texts: (place: Place) => string[] }>()
const field = defineModel<FieldDraft>({ required: true })

const shapes = SHAPES.map((value) => {
    const named = { shape: t(`geometry.shape.${value}`), types: GEOJSON_TYPES[value].join(', ') }
    return { value, label: t('geometry.shapeTaking', named) }
})

const projections = [
    ...COMMON_SRIDS.map((code) => ({ value: String(code), label: projectionText(code) })),
    { value: '', label: t('geometry.projection.other') }
]

// A code typed that is not proposed is another one.
const proposed = computed(() =>
    COMMON_SRIDS.some((code) => String(code) === field.value.srid) ? field.value.srid : ''
)

const hint = computed(() => {
    if (proposed.value) return undefined
    const code = Number(field.value.srid)
    return code ? projectionText(code) + ' — ' + t('geometry.utmHint') : t('geometry.utmHint')
})

const redeclared = computed(() => {
    const srid = field.value.original?.srid
    return srid !== undefined && field.value.srid !== String(srid)
})

const setShape = (chosen: string) => {
    const shape = SHAPES.find((one) => one === chosen)
    if (shape) field.value.shape = shape
}
</script>

<template>
    <div class="grid min-w-0 gap-x-3 @md:grid-cols-2">
        <div class="min-w-0 @md:col-span-2">
            <div class="flex items-start gap-1">
                <FormSelect
                    class="min-w-0 flex-1"
                    :model-value="field.shape"
                    :label="t('fieldProp.shape')"
                    :options="shapes"
                    :errors="texts('shape')"
                    @update:model-value="setShape"
                />
                <HelpLink class="mt-7" topic="tables/geometry" :label="t('fieldProp.shape')" />
            </div>
            <p v-if="field.shape === 'geometrycollection'" class="text-xs text-base-content/65">
                {{ t('geometry.mixed') }}
            </p>
        </div>
        <FormSelect
            :model-value="proposed"
            :label="t('fieldProp.srid')"
            :options="projections"
            @update:model-value="field.srid = $event"
        />
        <FormInput
            v-model="field.srid"
            inputmode="numeric"
            :label="t('geometry.code')"
            :hint="hint"
            :errors="texts('srid')"
        />
        <p v-if="redeclared" class="text-xs text-base-content/65 @md:col-span-2" role="status">
            {{ t('geometry.notConverted') }}
        </p>
    </div>
</template>
