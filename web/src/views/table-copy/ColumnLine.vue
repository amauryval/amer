<script setup lang="ts">
import { computed } from 'vue'
import { FIELD_TYPES, SHAPES, type Shape } from '@/api/schema'
import FieldTypeIcon from '@/components/FieldTypeIcon.vue'
import { kindName } from '@/components/fieldKinds'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormCheckbox from '@/components/form/FormCheckbox.vue'
import FormInput from '@/components/form/FormInput.vue'
import FormSelect from '@/components/form/FormSelect.vue'
import { formatNumber } from '@/i18n/formats'
import { t } from '@/i18n/text'
import { titleOf } from '@/views/files/dataColumns'
import { projectionText } from '@/views/tables/projections'
import { takes } from '@/views/tables/properties'
import { shapeLabel } from '@/views/tables/shapeLabel'
import SridFields from '@/views/tables/SridFields.vue'
import type { ColumnDraft } from './copyDraft'

// One column of the file: whether it is copied, and the field it fills.
const props = defineProps<{
    problems?: Partial<Record<string, string[]>>
    // How many values of the column are of each shape.
    counts?: Partial<Record<Shape, number>>
}>()
const line = defineModel<ColumnDraft>({ required: true })

const title = computed(() => titleOf(line.value.column.name))
const errors = (property: string) => props.problems?.[property] ?? []
// Those of no control shown.
const otherErrors = computed(() => {
    const shown = ['name', 'type', 'required', 'unique', 'shape', 'srid']
    return Object.entries(props.problems ?? {}).flatMap(([property, texts]) =>
        shown.includes(property) ? [] : (texts ?? [])
    )
})

const types = computed(() =>
    [...new Set([line.value.column.type, 'text' as const])].map((type) => ({
        value: type,
        label: kindName(type)
    }))
)
const setType = (chosen: string) => {
    const type = FIELD_TYPES.find((one) => one === chosen)
    if (type) line.value.type = type
}

const shapes = computed(() =>
    SHAPES.map((value) => {
        const count = props.counts?.[value]
        const label = shapeLabel(value)
        if (!count) return { value, label }
        const named = { shape: label, count: formatNumber(count) }
        return { value, label: t('tableCopy.shapeCounted', named) }
    })
)
const setShape = (chosen: string) => {
    const shape = SHAPES.find((one) => one === chosen)
    if (!shape) return
    line.value.shape = shape
    line.value.shapeChosen = true
}

const told = computed(() => line.value.column.srid)
</script>

<template>
    <li class="flex flex-col gap-1 py-2">
        <div class="flex min-w-0 items-center gap-2">
            <label
                class="flex min-w-0 cursor-pointer items-center gap-2 pointer-coarse:min-h-11"
                :title="t('tableCopy.take', { name: title })"
            >
                <input
                    v-model="line.taken"
                    type="checkbox"
                    class="checkbox checkbox-sm shrink-0"
                    :aria-label="t('tableCopy.take', { name: title })"
                />
                <FieldTypeIcon
                    :type="line.type"
                    :shape="line.type === 'geometry' ? line.shape : undefined"
                />
                <span
                    class="min-w-0 font-semibold wrap-anywhere"
                    :class="{ ident: line.column.name }"
                    >{{ title }}</span
                >
            </label>
        </div>
        <template v-if="line.taken">
            <div class="grid min-w-0 items-start gap-x-3 sm:grid-cols-[1fr_14rem_auto_auto]">
                <FormInput
                    v-model="line.name"
                    class="[&_input]:ident"
                    :label="t('fieldProp.name')"
                    :errors="errors('name')"
                />
                <FormSelect
                    :model-value="line.type"
                    :label="t('fieldProp.type')"
                    :options="types"
                    :errors="errors('type')"
                    @update:model-value="setType"
                />
                <FormCheckbox
                    v-if="takes(line.type, 'required')"
                    v-model="line.required"
                    class="sm:mt-7"
                    :label="t('fieldProp.required')"
                    :errors="errors('required')"
                />
                <FormCheckbox
                    v-if="takes(line.type, 'unique')"
                    v-model="line.unique"
                    class="sm:mt-7"
                    :label="t('fieldProp.unique')"
                    :errors="errors('unique')"
                />
            </div>
            <div v-if="takes(line.type, 'shape')" class="grid min-w-0 gap-x-3 sm:grid-cols-3">
                <FormSelect
                    :model-value="line.shape"
                    :label="t('fieldProp.shape')"
                    :options="shapes"
                    :errors="errors('shape')"
                    @update:model-value="setShape"
                />
                <p v-if="typeof told === 'number'" class="self-center text-sm sm:col-span-2">
                    {{ t('tableCopy.geometryOfFile', { projection: projectionText(told) }) }}
                </p>
                <SridFields v-else v-model="line.srid" :errors="errors('srid')" />
            </div>
        </template>
        <FieldErrors :errors="otherErrors" />
        <slot />
    </li>
</template>
