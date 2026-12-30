<script setup lang="ts">
import { computed, defineAsyncComponent, inject, useTemplateRef } from 'vue'
import { Map as MapIcon } from '@lucide/vue'
import type { FieldDefinition } from '@/api/schema'
import IconButton from '@/components/IconButton.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import { t } from '@/i18n/text'
import { canDraw } from '../drawable'
import MapFailed from '../MapFailed.vue'
import { DRAWING } from './context'

// MapLibre and the editor are loaded only when a map opens.
const EditMap = defineAsyncComponent({
    loader: () => import('./EditMap.vue'),
    loadingComponent: LoadingSpinner,
    errorComponent: MapFailed
})

const props = defineProps<{ field: FieldDefinition }>()
const value = defineModel<string>({ required: true })
// Outside the form of a record there is no map.
const drawing = inject(DRAWING, null)

const srid = computed(() => props.field.srid ?? 4326)
const root = useTemplateRef<HTMLElement>('root')
const open = computed(() => drawing?.open.value === props.field.name)

// The button pressed goes away: the keyboard goes on from here.
const show = (name: string) => {
    if (drawing) drawing.open.value = name
    root.value?.focus()
}
</script>

<template>
    <div v-if="drawing" ref="root" class="mb-2 flex flex-col gap-2 outline-none" tabindex="-1">
        <p v-if="!canDraw(srid)" class="text-sm text-base-content/65">
            {{ t('map.edit.projection', { srid }) }}
        </p>
        <template v-else>
            <IconButton
                v-if="!open"
                tone="plain"
                named
                class="self-start"
                :icon="MapIcon"
                :label="t('map.edit.open')"
                @click="show(field.name)"
            />
            <EditMap v-else v-model="value" :field="field" :drawing="drawing" @close="show('')" />
        </template>
    </div>
</template>
