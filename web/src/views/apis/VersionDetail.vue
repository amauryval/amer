<script setup lang="ts">
import { computed } from 'vue'
import { ChevronLeft, Copy } from '@lucide/vue'
import { apiAddress, MAIN_API, wholeUrl, type ApiVersion } from '@/api/apis'
import type { Schema } from '@/api/schema'
import BackButton from '@/components/BackButton.vue'
import ChangeAlert from '@/components/ChangeAlert.vue'
import { useCopy } from '@/components/composables/useCopy'
import DetailHeader from '@/components/DetailHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import FormSwitch from '@/components/form/FormSwitch.vue'
import IconButton from '@/components/IconButton.vue'
import IconLink from '@/components/IconLink.vue'
import { t } from '@/i18n/text'
import ApiAddresses from './ApiAddresses.vue'
import { lastUseText, versionLabel } from './apiTexts'
import type { ServedTableDraft } from './contentDraft'
import ServedTables from './ServedTables.vue'
import type { ContentChange } from './useContentChange'
import type { ContentDraftState } from './useContentDraft'

const props = defineProps<{
    schema: Schema
    api: string
    version: ApiVersion | undefined
    state: ContentDraftState
    change: ContentChange
}>()
const emit = defineEmits<{ undo: []; readAgain: [] }>()
const copy = useCopy()

const address = computed(() => apiAddress(props.api, props.version?.name))
// A table whose API is off answers as absent.
const addressed = computed(
    () => props.version?.tables.filter(({ table }) => props.schema.tables[table]?.api) ?? []
)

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
            :title="versionLabel(api, version.name)"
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
                <!-- Below lg, the back button of the header does it. -->
                <IconLink
                    tone="plain"
                    named
                    class="border border-(--edge) max-lg:hidden"
                    :icon="ChevronLeft"
                    :label="
                        api === MAIN_API ? t('apis.backToMain') : t('apis.backToApi', { name: api })
                    "
                    :to="{ name: 'api', params: { api } }"
                />
                <span v-if="dirty" class="badge badge-sm badge-warning max-sm:hidden">{{
                    t('schema.dirty')
                }}</span>
            </template>
        </DetailHeader>
        <div class="flex min-w-0 flex-col gap-4 pt-4">
            <ChangeAlert :failure="failure" :problems="others" @read-again="emit('readAgain')" />
            <div class="flex items-center gap-2">
                <span class="sr-only">{{ t('apis.address') }}</span>
                <code class="min-w-0 grow break-all rounded-md bg-base-200 p-2.5 text-xs">{{
                    address
                }}</code>
                <IconButton
                    tone="plain"
                    :icon="Copy"
                    :label="t('apis.copyAddress', { name: version.name })"
                    @click="copy(wholeUrl(address))"
                />
            </div>
            <div class="flex flex-col">
                <FormSwitch
                    class="min-h-11 justify-start"
                    :model-value="draft.on"
                    :label="t('apis.active')"
                    @update:model-value="switchOn"
                />
                <p class="text-xs text-base-content/65">{{ t('apis.activeHint') }}</p>
                <FormSwitch
                    class="min-h-11 justify-start"
                    :model-value="draft.deprecated"
                    :label="t('apis.deprecated')"
                    @update:model-value="deprecate"
                />
                <p class="text-xs text-base-content/65">{{ t('apis.deprecatedHint') }}</p>
                <p class="text-sm">{{ lastUseText(version) }}</p>
            </div>
            <ApiAddresses :api="api" :version="version.name" :tables="addressed" />
            <ServedTables
                :key="`${api}/${version.name}`"
                :schema="schema"
                :problems="placed"
                :model-value="draft.tables"
                @update:model-value="serve"
            />
        </div>
    </div>
    <EmptyState v-else :title="t('apis.missingTitle')" :message="t('apis.missingMessage')">
        <BackButton />
    </EmptyState>
</template>
