<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { ChevronLeft } from '@lucide/vue'
import { isDataFile } from '@/api/dataFiles'
import { KML_FORMAT } from '@/api/layers'
import AlertMessage from '@/components/AlertMessage.vue'
import EmptyState from '@/components/EmptyState.vue'
import HelpLink from '@/components/HelpLink.vue'
import IconLink from '@/components/IconLink.vue'
import { countText, t } from '@/i18n/text'
import { dataRoute } from '@/views/files/dataRoute'
import CopyBody from './CopyBody.vue'
import { isImported } from './copyRoute'
import LayerChoice from './LayerChoice.vue'
import { columnsOf } from './layerColumns'
import { useImportSource } from './useImportSource'

const props = defineProps<{ id: string }>()

const route = useRoute()
const { file, source, failure, refresh } = useImportSource(props.id)

const layered = computed(() => !!file.value && !isDataFile(file.value))
const layers = computed(() =>
    source.value?.kind === 'layers' ? source.value.file.layers : undefined
)
const asked = computed(() => {
    const { layer } = route.query
    return typeof layer === 'string' ? layer : undefined
})
// The only layer of a file needs no choice.
const layer = computed(() => {
    const all = layers.value
    if (all?.length === 1) return all[0]
    return all?.find(({ name }) => name === asked.value)
})
const choosing = computed(() => !!layers.value && !layer.value)

const columns = computed(() => {
    if (source.value?.kind === 'data') return source.value.table.columns
    return layer.value ? columnsOf(layer.value) : null
})
const rows = computed(() =>
    source.value?.kind === 'data' ? source.value.table.rows : layer.value?.rows
)
const isKml = computed(
    () => source.value?.kind === 'layers' && source.value.file.format.toLowerCase() === KML_FORMAT
)

// A file imported from the tables, as any read by layers, has no page to go back to.
const imported = computed(() => isImported(route.query) || layered.value)
const back = computed(() => {
    if (imported.value) return { name: 'tables' }
    const { from } = route.query
    return dataRoute(props.id, typeof from === 'string' ? from : '')
})
const backLabel = computed(() =>
    t(imported.value ? 'tableCopy.backToTables' : 'tableCopy.backToFile')
)

// Each layer of several proposes its own name to its table.
const proposed = computed(() => (another.value && layer.value?.name) || file.value?.name || '')

const another = computed(() => {
    if ((layers.value?.length ?? 0) < 2) return undefined
    const { layer: _chosen, ...query } = route.query
    return { query }
})
</script>

<template>
    <div class="mx-auto flex w-full max-w-5xl flex-col gap-4 p-3 sm:p-4">
        <header class="flex flex-col gap-1">
            <div class="flex min-w-0 items-center gap-1">
                <IconLink
                    tone="plain"
                    class="shrink-0"
                    :icon="ChevronLeft"
                    :label="backLabel"
                    :to="back"
                />
                <h2 class="min-w-0 truncate text-xl font-semibold tracking-tight">
                    {{ t('tableCopy.title') }}
                </h2>
                <HelpLink topic="data/copy" :label="t('tableCopy.title')" />
            </div>
            <p v-if="file" class="flex flex-wrap gap-x-3 text-xs text-base-content/65">
                <span class="wrap-anywhere">{{ file.name }}</span>
                <RouterLink
                    v-if="layer && another"
                    :to="another"
                    class="link wrap-anywhere"
                    :title="t('tableCopy.layers.choose')"
                >
                    {{ t('tableCopy.layers.chosen', { name: layer.name }) }}
                </RouterLink>
                <span v-if="rows !== undefined">{{ countText('data.rows', rows) }}</span>
            </p>
        </header>

        <template v-if="choosing && layers">
            <EmptyState
                v-if="layers.length === 0"
                :title="t('tableCopy.layers.emptyTitle')"
                :message="t('tableCopy.layers.emptyMessage')"
            >
                <IconLink tone="plain" named :icon="ChevronLeft" :label="backLabel" :to="back" />
            </EmptyState>
            <template v-else>
                <AlertMessage
                    v-if="asked !== undefined"
                    type="warning"
                    :message="t('tableCopy.layers.unknown', { name: asked })"
                />
                <LayerChoice :layers="layers" />
            </template>
        </template>
        <template v-else>
            <AlertMessage v-if="isKml" type="info" :message="t('tableCopy.layers.kml')" />
            <CopyBody
                :id="id"
                :key="asked ?? ''"
                :chosen="asked"
                :columns="columns"
                :file-name="proposed"
                :layer="layer?.name"
                :layered="layered"
                :failure="failure"
                :back="back"
                :back-label="backLabel"
                :another="another"
                @retry="refresh"
            />
            <div v-if="layered && failure" class="flex justify-center">
                <IconLink tone="plain" named :icon="ChevronLeft" :label="backLabel" :to="back" />
            </div>
        </template>
    </div>
</template>
