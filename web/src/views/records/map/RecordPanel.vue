<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { ChevronLeft, RotateCw, SquarePen, X } from '@lucide/vue'
import { idOf } from '@/api/records'
import type { Schema } from '@/api/schema'
import AlertMessage from '@/components/AlertMessage.vue'
import IconButton from '@/components/IconButton.vue'
import IconLink from '@/components/IconLink.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import { countText, errorText, t } from '@/i18n/text'
import GeometryMeasures from '../GeometryMeasures.vue'
import { geometryFields } from '../mapAddress'
import RecordCell from '../RecordCell.vue'
import { gridColumns, gridRow } from '../recordGrid'
import { recordRoute } from '../recordRoutes'
import { draftValue } from '../recordValues'
import type { PickedRecords } from './usePicked'

// What was clicked: one record and its first fields, or the records to choose from.
const props = defineProps<{
    schema: Schema
    table: string
    field: string
    picked: PickedRecords
}>()

const FIRST_FIELDS = 5

const { listed, chosen, loading, errorCode, close, retry } = props.picked
const route = useRoute()

const columns = computed(() => gridColumns(props.schema.tables[props.table], route.query))

// The geometry clicked is on the map already.
const shown = computed(() =>
    columns.value.columns
        .slice(1)
        .filter(({ id }) => id !== props.field)
        .slice(0, FIRST_FIELDS)
)

const rows = computed(() => {
    if (!listed.value) return []
    const { items, included } = listed.value
    const { fields } = columns.value
    const to = (id: string) => recordRoute(props.table, id, route.query)
    return items.map((record) => gridRow(props.schema, props.table, fields, record, included, to))
})

const row = computed(() => {
    if (chosen.value) return rows.value.find(({ id }) => id === chosen.value)
    return listed.value?.total === 1 ? rows.value[0] : undefined
})

// That of the record shown, for the field of the map.
const measurable = computed(() => {
    const id = row.value?.id
    const record = listed.value?.items.find((item) => idOf(item) === id)
    const field = geometryFields(props.schema.tables[props.table]).find(
        ({ name }) => name === props.field
    )
    if (!record || !field) return null
    const [text = ''] = [draftValue(field, record[field.name])].flat()
    return { id, field, text }
})

const more = computed(() => (listed.value ? listed.value.total - rows.value.length : 0))
</script>

<template>
    <section
        class="flex max-h-[55%] shrink-0 flex-col gap-2 overflow-y-auto border-t border-(--rule) bg-base-100 p-3 has-[[data-geometry-measures]]:min-h-64 md:max-h-none md:w-72 md:border-t-0 md:border-l"
        :aria-label="t('map.clicked')"
        @keydown.esc.stop.prevent="close"
    >
        <div class="relative flex items-center gap-1">
            <IconButton
                v-if="chosen"
                tone="plain"
                :icon="ChevronLeft"
                :label="t('action.back')"
                @click="chosen = null"
            />
            <h3 class="min-w-0 flex-1 truncate text-sm font-semibold" aria-live="polite">
                {{ row ? row.label : listed ? countText('map.here', listed.total) : '' }}
            </h3>
            <GeometryMeasures
                v-if="measurable"
                :key="measurable.id"
                :text="measurable.text"
                :field="measurable.field"
            />
            <IconButton tone="plain" :icon="X" :label="t('map.close')" @click="close" />
        </div>
        <LoadingSpinner v-if="loading" :message="t('common.loading')" />
        <AlertMessage v-else-if="errorCode" type="error" :message="errorText(errorCode)">
            <IconButton
                tone="plain"
                named
                :icon="RotateCw"
                :label="t('common.retry')"
                @click="retry"
            />
        </AlertMessage>
        <p v-else-if="rows.length === 0" class="text-sm">{{ t('records.missingTitle') }}</p>
        <template v-else-if="row">
            <dl class="flex flex-col gap-1.5 text-sm">
                <div v-for="column in shown" :key="column.id" class="flex min-w-0 flex-col">
                    <dt class="text-xs text-base-content/65" :class="{ ident: column.ident }">
                        {{ column.label }}
                    </dt>
                    <dd class="min-w-0">
                        <RecordCell :cell="row.cells[column.id] ?? { kind: 'empty' }" />
                    </dd>
                </div>
            </dl>
            <IconLink
                tone="plain"
                named
                class="shrink-0 self-start border border-(--edge)"
                :icon="SquarePen"
                :label="t('map.openForm')"
                :to="row.to"
            />
        </template>
        <template v-else>
            <ul class="flex flex-col divide-y divide-(--rule)">
                <li v-for="item in rows" :key="item.id">
                    <button
                        type="button"
                        class="btn w-full justify-start btn-ghost btn-sm pointer-coarse:min-h-11"
                        @click="chosen = item.id"
                    >
                        <span class="truncate" :class="{ 'ident font-normal': item.unnamed }">{{
                            item.label
                        }}</span>
                    </button>
                </li>
            </ul>
            <p v-if="more > 0" class="text-xs text-base-content/65">
                {{ countText('map.unlisted', more) }}
            </p>
        </template>
    </section>
</template>
