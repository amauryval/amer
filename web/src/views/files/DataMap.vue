<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { RecordData } from '@/api/records'
import type { FieldDefinition } from '@/api/schema'
import EmptyState from '@/components/EmptyState.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import { formatNumber } from '@/i18n/formats'
import { t } from '@/i18n/text'
import MapNotices from '@/views/records/map/MapNotices.vue'
import { projectionOf } from '@/views/records/map/projecting'
import { useBackground } from '@/views/records/map/useBackground'
import type { RecordColumn } from '@/views/records/recordGrid'
import type { DataRow } from './dataColumns'
import { boundsOf, rowFeatures } from './rowFeatures'
import RowPanel from './RowPanel.vue'
import RowsLayer from './RowsLayer.vue'

// The rows of one page of the list on a map, by one geometry column.
const props = defineProps<{
    field: FieldDefinition
    columns: RecordColumn[]
    items: RecordData[]
    rows: DataRow[]
    number: number
}>()

const projection = computed(() =>
    props.field.srid === undefined ? null : projectionOf(props.field.srid)
)
const refusal = computed(() => {
    const { srid } = props.field
    if (srid === undefined) return t('data.map.noSrid')
    return projection.value ? '' : t('data.map.unknownSrid', { srid })
})
const features = computed(() =>
    projection.value ? rowFeatures(props.items, props.field.name, projection.value) : []
)
const bounds = computed(() => boundsOf(features.value))

const background = useBackground()
const silent = ref(false)
const unsupported = ref(false)
const selected = ref<string[]>([])
watch(
    () => props.items,
    () => (selected.value = [])
)

const picked = computed(() => props.rows.filter(({ id }) => selected.value.includes(id)))
const others = computed(() => props.columns.filter(({ id }) => id !== props.field.name))
</script>

<template>
    <p v-if="refusal" class="text-sm" role="status">{{ refusal }}</p>
    <EmptyState
        v-else-if="unsupported"
        :title="t('map.unsupportedTitle')"
        :message="t('data.map.unsupported')"
    />
    <template v-else>
        <p class="text-sm text-base-content/65" role="status">
            {{ t('data.map.page', { number: formatNumber(number) }) }}
        </p>
        <p v-if="features.length === 0" class="text-sm" role="status">{{ t('data.map.none') }}</p>
        <div class="panel flex min-h-80 flex-1 flex-col overflow-hidden rounded-box md:flex-row">
            <div class="relative flex min-h-0 min-w-0 flex-1 flex-col">
                <RowsLayer
                    v-if="background"
                    :background="background"
                    :features="features"
                    :bounds="bounds"
                    :selected="selected"
                    @pick="selected = $event"
                    @silent="silent = $event"
                    @unsupported="unsupported = true"
                />
                <LoadingSpinner v-else :message="t('common.loading')" />
                <MapNotices :extent="null" :filtered="false" :loading="false" :silent="silent" />
            </div>
            <RowPanel :columns="others" :rows="picked" @close="selected = []" />
        </div>
    </template>
</template>
