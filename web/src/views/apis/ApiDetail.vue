<script setup lang="ts">
import { computed } from 'vue'
import { Table2 } from '@lucide/vue'
import { MAIN_API, OPERATIONS, type Api } from '@/api/apis'
import type { Schema } from '@/api/schema'
import ChangeAlert from '@/components/ChangeAlert.vue'
import DetailHeader from '@/components/DetailHeader.vue'
import IconLink from '@/components/IconLink.vue'
import { t } from '@/i18n/text'
import ApiAddresses from './ApiAddresses.vue'
import { apiLabel } from './apiTexts'
import type { ServedTableDraft } from './contentDraft'
import CurrentVersion from './CurrentVersion.vue'
import FormerVersions from './FormerVersions.vue'
import ServedTables from './ServedTables.vue'
import type { ContentChange } from './useContentChange'
import type { ContentDraftState } from './useContentDraft'

const props = defineProps<{
    schema: Schema
    api: Api
    state: ContentDraftState
    change: ContentChange
    freezing: boolean
}>()
const emit = defineEmits<{
    undo: []
    readAgain: []
    freeze: []
    retire: []
    select: [version: string]
}>()

// The refs of the composables, read at the top level for the template.
const { draft, dirty, placed, failure } = props.state
const { busy, save, remove } = props.change

const main = computed(() => props.api.name === MAIN_API)
// A table whose API is off answers as absent.
const served = computed(() => {
    const { tables } = props.schema
    const own = props.api.tables
    if (own) return own.filter(({ table }) => tables[table]?.api)
    return Object.keys(tables)
        .filter((name) => tables[name]?.api)
        .sort()
        .map((name) => ({ name, allows: OPERATIONS }))
})
const tableCount = computed(() => props.api.tables?.length ?? served.value.length)
const others = computed(() => placed.value[''] ?? [])

const serve = (tables: ServedTableDraft[]) => {
    if (draft.value) draft.value = { ...draft.value, tables }
}
</script>

<template>
    <div>
        <DetailHeader
            :title="apiLabel(api.name)"
            :ident="!main"
            :editable="!!draft"
            :removable="!main"
            :dirty="dirty"
            :saving="busy"
            @save="save"
            @remove="remove"
            @undo="emit('undo')"
        >
            <template #badges>
                <span v-if="dirty" class="badge badge-sm badge-warning max-sm:hidden">{{
                    t('schema.dirty')
                }}</span>
            </template>
        </DetailHeader>
        <div class="flex min-w-0 flex-col gap-4 pt-4">
            <ChangeAlert :failure="failure" :problems="others" @read-again="emit('readAgain')" />
            <CurrentVersion
                :api="api.name"
                :name="api.current"
                :used-at="api.current_used_at"
                :tables="tableCount"
                :main="!dirty"
                :freezing="freezing"
                :follows="main"
                @freeze="emit('freeze')"
            />
            <div v-if="main" class="flex flex-wrap items-center gap-2">
                <p class="text-sm">{{ t('apis.isCurrent', { name: api.current }) }}</p>
                <IconLink
                    tone="plain"
                    named
                    class="border border-(--edge)"
                    :icon="Table2"
                    :label="t('apis.toTables')"
                    :to="{ name: 'tables' }"
                />
            </div>
            <ApiAddresses :api="api.name" :version="api.current" current :tables="served" />
            <ServedTables
                v-if="draft"
                :key="api.name"
                :schema="schema"
                :problems="placed"
                :model-value="draft.tables"
                @update:model-value="serve"
            />
            <FormerVersions :api="api" @select="emit('select', $event)" @retire="emit('retire')" />
        </div>
    </div>
</template>
