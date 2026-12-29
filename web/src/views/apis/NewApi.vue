<script setup lang="ts">
import { computed } from 'vue'
import type { Schema } from '@/api/schema'
import ChangeAlert from '@/components/ChangeAlert.vue'
import DetailHeader from '@/components/DetailHeader.vue'
import { t } from '@/i18n/text'
import ApiNameField from './ApiNameField.vue'
import type { ContentDraft, ServedTableDraft } from './contentDraft'
import ServedTables from './ServedTables.vue'
import type { ContentChange } from './useContentChange'
import type { ContentDraftState } from './useContentDraft'

const props = defineProps<{
    schema: Schema
    draft: ContentDraft
    state: ContentDraftState
    change: ContentChange
}>()
const emit = defineEmits<{ undo: []; readAgain: [] }>()

// The refs of the composables, read at the top level for the template.
const { draft: typed, dirty, placed, failure } = props.state
const { busy, save } = props.change

const others = computed(() => placed.value[''] ?? [])

const rename = (api: string) => {
    if (typed.value) typed.value = { ...typed.value, api }
}
const serve = (tables: ServedTableDraft[]) => {
    if (typed.value) typed.value = { ...typed.value, tables }
}
</script>

<template>
    <div>
        <DetailHeader
            :title="t('apis.create')"
            editable
            fresh
            :removable="false"
            :dirty="dirty"
            :saving="busy"
            :blocked="draft.api === ''"
            @save="save"
            @undo="emit('undo')"
        />
        <div class="flex min-w-0 flex-col gap-4 pt-4">
            <ChangeAlert :failure="failure" :problems="others" @read-again="emit('readAgain')" />
            <ApiNameField
                :model-value="draft.api"
                :problems="placed"
                @update:model-value="rename"
            />
            <p class="text-sm">{{ t('apis.newHint') }}</p>
            <ServedTables
                :schema="schema"
                :problems="placed"
                :model-value="draft.tables"
                @update:model-value="serve"
            />
        </div>
    </div>
</template>
