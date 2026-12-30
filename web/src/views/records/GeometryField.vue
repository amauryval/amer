<script setup lang="ts">
import { computed, ref } from 'vue'
import type { FieldDefinition } from '@/api/schema'
import FormTextarea from '@/components/form/FormTextarea.vue'
import { problemTexts, t } from '@/i18n/text'
import GeometryCopy from './GeometryCopy.vue'
import { geometryHint } from './geometryText'
import GeometryMeasures from './GeometryMeasures.vue'
import GeometryDrawing from './map/edit/GeometryDrawing.vue'
import { isWkt, readWkt, wktProblem } from './wkt'

const props = defineProps<{ field: FieldDefinition; label: string; errors: string[] }>()
const value = defineModel<string>({ required: true })

const srid = computed(() => props.field.srid ?? 4326)
// The text last left or pasted: what is being typed is not judged.
const checked = ref<string | null>(null)

const wktErrors = computed(() => {
    const text = value.value
    if (text !== checked.value || !isWkt(text)) return []
    const read = readWkt(text, srid.value)
    return read.ok ? [] : problemTexts(wktProblem(props.field.name, srid.value, read))
})
// A save may already tell the same.
const shown = computed(() => [...new Set([...props.errors, ...wktErrors.value])])

const take = (event: Event) => {
    if (!(event.target instanceof HTMLTextAreaElement)) return
    const text = event.target.value
    const read = isWkt(text) ? readWkt(text, srid.value) : null
    if (read?.ok) value.value = read.text
    checked.value = text
}

const takePasted = (event: Event) => {
    if (event instanceof InputEvent && event.inputType === 'insertFromPaste') take(event)
}
</script>

<template>
    <div class="min-w-0">
        <GeometryDrawing v-model="value" :field="field" />
        <div class="flex items-start gap-1">
            <FormTextarea
                v-model="value"
                class="min-w-0 flex-1 py-0 [&>legend]:sr-only [&_textarea]:max-h-60"
                :label="label"
                :placeholder="t('geometry.placeholder')"
                :errors="shown"
                @change="take"
                @input="takePasted"
            />
            <GeometryCopy class="relative" :text="value" :srid="srid" />
            <GeometryMeasures
                class="relative"
                :text="value"
                :field="field"
                :hint="geometryHint(field)"
            />
        </div>
    </div>
</template>
