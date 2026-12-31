<script setup lang="ts">
import { useRoute } from 'vue-router'
import { ChevronRight } from '@lucide/vue'
import type { FileLayer } from '@/api/layers'
import { countText, t } from '@/i18n/text'
import { titleOf } from '@/views/files/dataColumns'
import { projectionText } from '@/views/tables/projections'
import { hasGeometry } from './layerColumns'

// The layer of a file that has several: each is an address of the page.
defineProps<{ layers: FileLayer[] }>()

const route = useRoute()
const toLayer = (layer: string) => ({ query: { ...route.query, layer } })

const geometryText = (layer: FileLayer) => {
    if (!hasGeometry(layer)) return t('tableCopy.layers.noGeometry')
    const projection =
        typeof layer.srid === 'number'
            ? projectionText(layer.srid)
            : t('tableCopy.layers.noProjection')
    return t('tableCopy.layers.geometry', { projection })
}
</script>

<template>
    <section class="panel flex flex-col gap-2 rounded-box p-3 sm:p-4">
        <h3 class="text-base font-semibold">{{ t('tableCopy.layers.choose') }}</h3>
        <ul class="flex flex-col gap-2">
            <li v-for="layer in layers" :key="layer.name">
                <RouterLink
                    :to="toLayer(layer.name)"
                    class="flex min-h-11 items-center gap-3 rounded-field border border-(--rule) bg-base-100/60 px-3 py-2 hover:border-(--edge) hover:bg-base-100"
                >
                    <span class="flex min-w-0 flex-1 flex-col gap-0.5">
                        <span
                            class="text-sm font-semibold wrap-anywhere"
                            :class="{ ident: layer.name }"
                            >{{ titleOf(layer.name) }}</span
                        >
                        <span class="flex flex-wrap gap-x-3 text-xs text-base-content/65">
                            <span>{{ countText('data.rows', layer.rows) }}</span>
                            <span>{{ geometryText(layer) }}</span>
                        </span>
                    </span>
                    <ChevronRight class="h-4 w-4 shrink-0" aria-hidden="true" />
                </RouterLink>
            </li>
        </ul>
    </section>
</template>
