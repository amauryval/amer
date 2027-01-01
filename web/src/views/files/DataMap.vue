<script setup lang="ts">
import { computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { RotateCw } from '@lucide/vue'
import { fileTilesUrl } from '@/api/dataFiles'
import type { Filter } from '@/api/records'
import type { FieldDefinition } from '@/api/schema'
import { templateAt } from '@/api/tiles'
import AlertMessage from '@/components/AlertMessage.vue'
import EmptyState from '@/components/EmptyState.vue'
import IconButton from '@/components/IconButton.vue'
import { countText, t } from '@/i18n/text'
import type { MapContent } from '@/views/records/map/geometryLayers'
import MapFrame from '@/views/records/map/MapFrame.vue'
import { BY_ROW } from '@/views/records/map/picking'
import TileMap from '@/views/records/map/TileMap.vue'
import { useBackground } from '@/views/records/map/useBackground'
import { useExtent } from '@/views/records/map/useExtent'
import { useMapReport } from '@/views/records/map/useMapReport'
import { placeOf, viewOf, withPlace, type Place } from '@/views/records/mapAddress'
import type { RecordColumn } from '@/views/records/recordGrid'
import { definitionOf } from './dataColumns'
import { dataFailureText } from './dataFailure'
import RowPanel from './RowPanel.vue'
import { usePickedRows } from './usePickedRows'

// The whole file on a map, by the tiles of one geometry column; made anew for another.
const props = defineProps<{
    id: string
    field: FieldDefinition
    fields: FieldDefinition[]
    columns: RecordColumn[]
    filters: Filter[]
    // Changed when the file is read again.
    revision: number
}>()
defineEmits<{ clear: [] }>()

const route = useRoute()
const router = useRouter()

const url = computed(() => fileTilesUrl(props.id, props.field.name))
// Without an EPSG code nothing can be placed: nothing is asked.
const placeable = computed(() => props.field.srid !== undefined)
const asked = () => ({
    id: props.id,
    field: props.field.name,
    filters: props.filters,
    revision: props.revision
})
const { extent, failure, loading, read } = useExtent(() =>
    placeable.value ? { url: url.value, filters: props.filters } : null
)
const report = useMapReport(asked, read)
const { revision: asking, tilesFailed, silent, unsupported, refresh } = report
watch(() => props.revision, refresh)

const picked = usePickedRows(asked)
const { background, defaultPlace } = useBackground()
const place = computed(() => placeOf(route.query))
const others = computed(() => props.columns.filter(({ id }) => id !== props.field.name))

const content = computed(
    (): MapContent => ({
        field: props.field.name,
        records: templateAt(url.value, props.filters),
        changed: null,
        changedIds: [],
        hidden: [],
        selected: picked.selected.value,
        naming: BY_ROW
    })
)

const refusal = computed(() => {
    if (!placeable.value) return t('data.map.noSrid')
    if (failure.value?.code !== 'unknown_srid') return ''
    return t('data.map.unknownSrid', { srid: props.field.srid ?? '' })
})

const message = computed(() => {
    if (!failure.value) return tilesFailed.value ? t('map.tilesFailed') : ''
    const { code, params } = failure.value
    return code === 'unavailable' ? t('data.map.unavailable') : dataFailureText(code, params)
})

const savePlace = (moved: Place) => {
    const shown = viewOf(route.query, definitionOf(props.fields))
    if (route.name !== 'file-data' || shown !== 'map') return
    void router.replace({ query: withPlace(route.query, moved) })
}
</script>

<template>
    <p v-if="refusal" class="text-sm" role="status">{{ refusal }}</p>
    <EmptyState
        v-else-if="unsupported"
        :title="t('map.unsupportedTitle')"
        :message="t('data.map.unsupported')"
    />
    <template v-else>
        <p v-if="extent" class="text-sm text-base-content/65" role="status">
            {{ countText('data.map.count', extent.count) }}
        </p>
        <AlertMessage v-if="message" type="error" :message="message">
            <IconButton
                tone="plain"
                named
                :icon="RotateCw"
                :label="t('common.retry')"
                @click="refresh"
            />
        </AlertMessage>
        <MapFrame
            :background="background"
            :extent="extent"
            :filtered="filters.length > 0"
            :loading="loading"
            :silent="silent"
            :none="t('data.map.none')"
            @clear="$emit('clear')"
        >
            <template #map="{ background: shown }">
                <TileMap
                    :content="content"
                    :background="shown"
                    :place="place"
                    :default-place="defaultPlace"
                    allow-default-view
                    :bounds="extent?.bounds ?? null"
                    :revision="asking"
                    @place="savePlace"
                    @pick="picked.show"
                    @silent="silent = $event"
                    @failed="tilesFailed = true"
                    @unsupported="unsupported = true"
                />
            </template>
            <template #panel>
                <RowPanel
                    v-if="picked.open.value"
                    :fields="fields"
                    :columns="others"
                    :picked="picked"
                />
            </template>
        </MapFrame>
    </template>
</template>
