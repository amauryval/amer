<script setup lang="ts">
import { computed, useTemplateRef, watch } from 'vue'
import { Info } from '@lucide/vue'
import type { FieldDefinition } from '@/api/schema'
import ButtonFace from '@/components/ButtonFace.vue'
import { buttonClasses } from '@/components/buttonTone'
import { useDismiss } from '@/components/shell/useDismiss'
import { errorText, t } from '@/i18n/text'
import { countsOf } from './geometryCounts'
import { readGeometry } from './map/edit/shapes'
import { countLines, measureLines } from './measureLines'
import { useMeasures } from './useMeasures'

// What a geometry measures, then how it is written when `hint` says it, in a panel that the parent
// positions: it opens under the nearest positioned element, against its right edge.
const props = defineProps<{ text: string; field: FieldDefinition; hint?: string }>()

const root = useTemplateRef<HTMLElement>('root')
const trigger = useTemplateRef<HTMLElement>('trigger')
const panel = useTemplateRef<HTMLElement>('panel')
const { isOpen, toggleFromClick, closeAlone, closeOnFocusOut } = useDismiss(root, trigger)

const geometry = computed(() => {
    const read = readGeometry(props.text, props.field.shape ?? 'point')
    return read.kind === 'geometry' ? read.geometry : null
})

const { measures, failure, loading } = useMeasures(() =>
    isOpen.value && geometry.value
        ? { srid: props.field.srid ?? 4326, geometry: geometry.value }
        : null
)

const counts = computed(() => (geometry.value ? countsOf(geometry.value) : null))
const measured = computed(() => (measures.value ? measureLines(measures.value) : []))
const lines = computed(() => (counts.value ? [...measured.value, ...countLines(counts.value)] : []))
// The server could not convert it: every figure is null.
const unmeasured = computed(
    () => !!measures.value && measured.value.length === 0 && !!counts.value?.vertices
)

watch([panel, measures], () => panel.value?.scrollIntoView?.({ block: 'nearest' }), {
    flush: 'post'
})
</script>

<template>
    <div ref="root" @focusout="closeOnFocusOut" @keydown.esc="closeAlone">
        <button
            ref="trigger"
            type="button"
            :class="buttonClasses('plain')"
            :title="t('map.measures.title')"
            :aria-label="t('map.measures.title')"
            :aria-expanded="isOpen"
            :disabled="!geometry && !hint"
            @click="toggleFromClick"
        >
            <ButtonFace tone="plain" :icon="Info" :label="t('map.measures.title')" />
        </button>
        <!-- Focusable, so that a click on a figure keeps the focus in the panel. -->
        <div
            v-if="isOpen && (geometry || hint)"
            ref="panel"
            class="panel pop-in absolute top-full right-0 z-40 mt-1 flex w-64 flex-col gap-2 rounded-box p-3 text-sm font-normal shadow-xl"
            role="group"
            tabindex="-1"
            data-geometry-measures
            :aria-label="t('map.measures.title')"
        >
            <p v-if="loading" class="text-base-content/65" role="status">
                {{ t('common.loading') }}
            </p>
            <p v-else-if="failure" class="text-error" role="alert">
                {{ errorText(failure.code, failure.params) }}
            </p>
            <p v-else-if="unmeasured" role="status">{{ t('map.measures.none') }}</p>
            <dl v-if="lines.length > 0" class="grid grid-cols-[auto_1fr] gap-x-3 gap-y-0.5">
                <template v-for="line in lines" :key="line.label">
                    <dt class="text-base-content/65">{{ line.label }}</dt>
                    <dd class="text-right tabular-nums">{{ line.value }}</dd>
                </template>
            </dl>
            <p v-if="hint" class="text-xs wrap-anywhere text-base-content/65">{{ hint }}</p>
        </div>
    </div>
</template>
