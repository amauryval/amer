<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import { CodeXml } from '@lucide/vue'
import type { FieldDefinition } from '@/api/schema'
import IconButton from '@/components/IconButton.vue'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormTextarea from '@/components/form/FormTextarea.vue'
import { countText, problemTexts, t } from '@/i18n/text'
import { countsOf } from './geometryCounts'
import GeometryCopy from './GeometryCopy.vue'
import { geometryHint } from './geometryText'
import GeometryMeasures from './GeometryMeasures.vue'
import GeometryDrawing from './map/edit/GeometryDrawing.vue'
import { readGeometry } from './map/edit/shapes'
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

const rawId = useId()
const showText = ref(false)
watch(
    shown,
    (errors) => {
        if (errors.length > 0) showText.value = true
    },
    { immediate: true }
)

const summary = computed(() => {
    const read = readGeometry(value.value, props.field.shape ?? 'point')
    if (read.kind === 'empty') return { title: t('geometry.empty'), detail: '' }
    if (read.kind === 'invalid') return { title: t('geometry.unreadable'), detail: '' }
    return {
        title: t(`geometry.types.${read.geometry.type}`),
        detail: countText('geometry.vertexCount', countsOf(read.geometry).vertices)
    }
})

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
    <div
        class="flex min-w-0 flex-col gap-3 rounded-box border border-(--rule) bg-base-100 p-3 sm:p-4"
    >
        <div class="flex min-w-0 flex-wrap items-baseline gap-x-3 gap-y-1">
            <span class="text-sm font-semibold">{{ summary.title }}</span>
            <span v-if="summary.detail" class="text-xs text-base-content/65">{{
                summary.detail
            }}</span>
            <span class="ident text-xs text-base-content/65">{{
                t('geometry.projection.bare', { code: srid })
            }}</span>
        </div>

        <GeometryDrawing v-model="value" :field="field">
            <template #actions>
                <div class="flex min-w-[min(100%,13rem)] flex-1 flex-wrap items-center gap-1">
                    <IconButton
                        tone="plain"
                        named
                        :icon="CodeXml"
                        :label="t('geometry.rawText')"
                        :aria-expanded="showText"
                        :aria-controls="rawId"
                        @click="showText = !showText"
                    />
                    <GeometryCopy class="relative ml-auto" :text="value" :srid="srid" />
                    <GeometryMeasures
                        class="relative"
                        :text="value"
                        :field="field"
                        :hint="geometryHint(field)"
                    />
                </div>
            </template>
        </GeometryDrawing>

        <FieldErrors v-if="!showText" :errors="shown" />
        <div v-show="showText" :id="rawId" class="border-t border-(--rule) pt-3">
            <FormTextarea
                v-model="value"
                class="min-w-0 py-0 [&_textarea]:ident [&_textarea]:min-h-24 [&_textarea]:max-h-44 [&_textarea]:field-sizing-fixed"
                :label="label"
                :caption="t('geometry.placeholder')"
                :placeholder="t('geometry.placeholder')"
                :errors="shown"
                @change="take"
                @input="takePasted"
            />
        </div>
    </div>
</template>
