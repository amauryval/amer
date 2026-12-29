<script setup lang="ts">
import { computed } from 'vue'
import { Copy, Table2 } from '@lucide/vue'
import type { Schema } from '@/api/schema'
import { versionAddress, versionUrl, type ApiVersion } from '@/api/versions'
import BackButton from '@/components/BackButton.vue'
import ChangeAlert from '@/components/ChangeAlert.vue'
import { useCopy } from '@/components/composables/useCopy'
import DetailHeader from '@/components/DetailHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import FormSwitch from '@/components/form/FormSwitch.vue'
import IconButton from '@/components/IconButton.vue'
import IconLink from '@/components/IconLink.vue'
import { t } from '@/i18n/text'
import ServedTables from './ServedTables.vue'
import type { VersionChange } from './useVersionChange'
import type { VersionDraftState } from './useVersionDraft'
import type { ServedTableDraft } from './versionDraft'
import { lastUseText } from './versionTexts'

const props = defineProps<{
    schema: Schema
    version: ApiVersion | undefined
    state: VersionDraftState
    change: VersionChange
    // The name opened is that of the current version.
    current: boolean
    name: string
}>()
const emit = defineEmits<{ undo: []; readAgain: [] }>()
const copy = useCopy()

// The refs of the composables, read at the top level for the template.
const { draft, dirty, placed, failure } = props.state
const { busy, save, remove } = props.change

const others = computed(() => placed.value[''] ?? [])

const switchOn = (on: boolean) => {
    if (draft.value) draft.value = { ...draft.value, on }
}
const deprecate = (deprecated: boolean) => {
    if (draft.value) draft.value = { ...draft.value, deprecated }
}
const serve = (tables: ServedTableDraft[]) => {
    if (draft.value) draft.value = { ...draft.value, tables }
}
</script>

<template>
    <div v-if="draft && version">
        <DetailHeader
            :title="draft.name"
            ident
            editable
            removable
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
        <div class="flex min-w-0 flex-col gap-4">
            <ChangeAlert :failure="failure" :problems="others" @read-again="emit('readAgain')" />
            <div class="flex items-center gap-2">
                <span class="sr-only">{{ t('versions.address') }}</span>
                <code class="min-w-0 grow break-all rounded-md bg-base-200 p-2.5 text-xs">{{
                    versionAddress(draft.name)
                }}</code>
                <IconButton
                    tone="plain"
                    :icon="Copy"
                    :label="t('versions.copyAddress', { name: draft.name })"
                    @click="copy(versionUrl(draft.name))"
                />
            </div>
            <div class="flex flex-col">
                <FormSwitch
                    class="min-h-11 justify-start"
                    :model-value="draft.on"
                    :label="t('versions.active')"
                    @update:model-value="switchOn"
                />
                <p class="text-xs text-base-content/65">{{ t('versions.activeHint') }}</p>
                <FormSwitch
                    class="min-h-11 justify-start"
                    :model-value="draft.deprecated"
                    :label="t('versions.deprecated')"
                    @update:model-value="deprecate"
                />
                <p class="text-xs text-base-content/65">{{ t('versions.deprecatedHint') }}</p>
                <p class="text-sm">{{ lastUseText(version) }}</p>
            </div>
            <ServedTables
                :key="draft.name"
                :schema="schema"
                :problems="placed"
                :model-value="draft.tables"
                @update:model-value="serve"
            />
        </div>
    </div>
    <EmptyState
        v-else-if="current"
        :title="t('versions.isCurrentTitle')"
        :message="t('versions.isCurrent', { name })"
    >
        <BackButton />
        <IconLink
            tone="plain"
            named
            :icon="Table2"
            :label="t('versions.toTables')"
            :to="{ name: 'tables' }"
        />
    </EmptyState>
    <EmptyState v-else :title="t('versions.missingTitle')" :message="t('versions.missingMessage')">
        <BackButton />
    </EmptyState>
</template>
