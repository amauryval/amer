<script setup lang="ts">
import { computed, useTemplateRef } from 'vue'
import { Copy } from '@lucide/vue'
import ButtonFace from '@/components/ButtonFace.vue'
import { buttonClasses } from '@/components/buttonTone'
import { useCopy } from '@/components/composables/useCopy'
import { useDismiss } from '@/components/shell/useDismiss'
import { t } from '@/i18n/text'
import { isWkt, readWkt, writeWkt } from './wkt'

// The geometry of a field's text, copied as GeoJSON or WKT, from a menu that the parent positions.
const props = defineProps<{ text: string; srid: number }>()
const copy = useCopy()

const root = useTemplateRef<HTMLElement>('root')
const trigger = useTemplateRef<HTMLElement>('trigger')
const { isOpen, toggleFromClick, closeAlone, closeOnFocusOut } = useDismiss(root, trigger)

// The GeoJSON of the field as written, or of a WKT not converted yet.
const geojson = computed(() => {
    if (writeWkt(props.text) !== null) return props.text
    const read = isWkt(props.text) ? readWkt(props.text, props.srid) : null
    return read?.ok ? read.text : null
})
const wkt = computed(() => (geojson.value === null ? null : writeWkt(geojson.value)))

const choices = computed(() => [
    { label: t('geometry.copyGeoJson'), text: geojson.value },
    { label: t('geometry.copyWkt'), text: wkt.value }
])

const choose = (text: string | null) => {
    trigger.value?.focus()
    isOpen.value = false
    if (text !== null) void copy(text)
}
</script>

<template>
    <div ref="root" @focusout="closeOnFocusOut" @keydown.esc="closeAlone">
        <button
            ref="trigger"
            type="button"
            :class="buttonClasses('plain')"
            :title="t('geometry.copy')"
            :aria-label="t('geometry.copy')"
            :aria-expanded="isOpen"
            :disabled="geojson === null"
            @click="toggleFromClick"
        >
            <ButtonFace tone="plain" :icon="Copy" :label="t('geometry.copy')" />
        </button>
        <!-- Focusable, so that a click beside a choice keeps the focus in the menu. -->
        <div
            v-if="isOpen && geojson !== null"
            class="panel pop-in absolute top-full right-0 z-40 mt-1 flex w-max flex-col rounded-box p-1 shadow-xl"
            role="group"
            tabindex="-1"
            :aria-label="t('geometry.copy')"
        >
            <button
                v-for="choice in choices"
                :key="choice.label"
                type="button"
                class="btn justify-start font-normal btn-ghost btn-sm pointer-coarse:min-h-11"
                @click="choose(choice.text)"
            >
                {{ choice.label }}
            </button>
        </div>
    </div>
</template>
