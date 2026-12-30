<script setup lang="ts">
import { computed } from 'vue'
import { SHAPES } from '@/api/schema'
import FormSelect from '@/components/form/FormSelect.vue'
import HelpLink from '@/components/HelpLink.vue'
import { t } from '@/i18n/text'
import type { FieldDraft } from './draft'
import type { Place } from './placement'
import { shapeLabel } from './shapeLabel'
import SridFields from './SridFields.vue'

defineProps<{ texts: (place: Place) => string[] }>()
const field = defineModel<FieldDraft>({ required: true })

const shapes = SHAPES.map((value) => ({ value, label: shapeLabel(value) }))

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
        <SridFields v-model="field.srid" :errors="texts('srid')" />
        <p v-if="redeclared" class="text-xs text-base-content/65 @md:col-span-2" role="status">
            {{ t('geometry.notConverted') }}
        </p>
    </div>
</template>
