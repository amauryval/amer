<script setup lang="ts">
import { useHelpChapter } from '@/help/useHelpPanel'
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Plus, RotateCw } from '@lucide/vue'
import type { FieldDefinition, Schema } from '@/api/schema'
import AlertMessage from '@/components/AlertMessage.vue'
import EmptyState from '@/components/EmptyState.vue'
import IconButton from '@/components/IconButton.vue'
import IconLink from '@/components/IconLink.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import TableHead from '@/components/TableHead.vue'
import { countText, errorText, t } from '@/i18n/text'
import {
    geometryFields,
    mapFieldOf,
    mapParams,
    placeOf,
    viewOf,
    withField,
    withPlace,
    type Place
} from '../mapAddress'
import { addressOf, askedBy } from '../recordAddress'
import RecordFilters from '../RecordFilters.vue'
import { newRecordRoute } from '../recordRoutes'
import ViewSwitch from '../ViewSwitch.vue'
import MapNotices from './MapNotices.vue'
import RecordMap from './RecordMap.vue'
import RecordPanel from './RecordPanel.vue'
import { useBackground } from './useBackground'
import { useExtent } from './useExtent'
import { usePicked } from './usePicked'

const props = defineProps<{ schema: Schema; table: string }>()

const route = useRoute()
const router = useRouter()

const definition = computed(() => props.schema.tables[props.table])
const fields = computed(() => geometryFields(definition.value))
const field = computed(() => mapFieldOf(route.query, definition.value)?.name ?? '')
const filters = computed(() => askedBy(route.query, definition.value).filters ?? [])
const place = computed(() => placeOf(route.query))

const asked = () => ({ table: props.table, field: field.value, filters: filters.value })
const { extent, failure, problems, loading, read } = useExtent(asked)
const picked = usePicked(() => ({ ...asked(), schema: props.schema }))
const background = useBackground()

const revision = ref(0)
const tilesFailed = ref(false)
const silent = ref(false)
const unsupported = ref(false)

// What was said of other tiles.
watch(
    () => JSON.stringify(asked()),
    () => (tilesFailed.value = false)
)

const refresh = () => {
    tilesFailed.value = false
    revision.value++
    void read()
}

const message = computed(() => {
    if (!failure.value) return tilesFailed.value ? t('map.tilesFailed') : ''
    const { code, params } = failure.value
    return code === 'unavailable' ? t('map.unavailable') : errorText(code, params)
})

const savePlace = (moved: Place) => {
    if (route.name !== 'records-table' || viewOf(route.query, definition.value) !== 'map') return
    void router.replace({ query: withPlace(route.query, moved) })
}

const chooseField = (event: Event) => {
    if (!(event.target instanceof HTMLSelectElement)) return
    void router.push({ query: withField(route.query, event.target.value) })
}

const optionText = ({ name, shape = 'point' }: FieldDefinition) =>
    t('map.fieldOption', { name, shape: t(`geometry.shape.${shape}`) })

const clearFilters = () =>
    router.push({ query: addressOf([], route.query.sort, mapParams(route.query)) })

useHelpChapter('maps')
</script>

<template>
    <div class="flex h-full flex-col">
        <TableHead :name="table" :schema="schema">
            <template #actions>
                <IconLink
                    tone="main"
                    named
                    class="max-sm:btn-square max-sm:[&>span]:hidden"
                    :icon="Plus"
                    :label="t('records.add')"
                    :to="newRecordRoute(table, route.query)"
                />
            </template>
        </TableHead>
        <div class="flex min-h-[28rem] flex-1 flex-col gap-2 pt-3">
            <RecordFilters :key="table" :schema="schema" :table="table" :problems="problems">
                <select
                    v-if="fields.length > 1"
                    class="select w-32 ident select-sm sm:w-44"
                    :aria-label="t('map.field')"
                    :value="field"
                    @change="chooseField"
                >
                    <option v-for="one in fields" :key="one.name" :value="one.name">
                        {{ optionText(one) }}
                    </option>
                </select>
                <IconButton
                    tone="plain"
                    :icon="RotateCw"
                    :label="t('records.refresh')"
                    :disabled="loading"
                    @click="refresh"
                />
                <ViewSwitch :table="definition" />
            </RecordFilters>
            <p v-if="extent" class="text-sm text-base-content/65" role="status">
                {{ countText('map.count', extent.count) }}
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
            <EmptyState
                v-if="unsupported"
                :title="t('map.unsupportedTitle')"
                :message="t('map.unsupported')"
            />
            <div
                v-else
                class="panel flex min-h-80 flex-1 flex-col overflow-hidden rounded-box md:flex-row"
            >
                <div class="relative flex min-h-0 min-w-0 flex-1 flex-col">
                    <RecordMap
                        v-if="background"
                        :key="`${table}.${field}`"
                        :table="table"
                        :field="field"
                        :filters="filters"
                        :background="background"
                        :place="place"
                        :bounds="extent?.bounds ?? null"
                        :revision="revision"
                        :selected="picked.selected.value"
                        @place="savePlace"
                        @pick="picked.show"
                        @silent="silent = $event"
                        @failed="tilesFailed = true"
                        @unsupported="unsupported = true"
                    />
                    <LoadingSpinner v-else :message="t('common.loading')" />
                    <MapNotices
                        :extent="extent"
                        :filtered="filters.length > 0"
                        :loading="loading"
                        :silent="silent"
                        @clear="clearFilters"
                    />
                </div>
                <RecordPanel
                    v-if="picked.open.value"
                    :schema="schema"
                    :table="table"
                    :field="field"
                    :picked="picked"
                />
            </div>
        </div>
    </div>
</template>
