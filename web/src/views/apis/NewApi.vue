<script setup lang="ts">
import { computed } from 'vue'
import { apiAddress } from '@/api/apis'
import type { Schema } from '@/api/schema'
import ChangeAlert from '@/components/ChangeAlert.vue'
import { useFreshProblems } from '@/components/composables/useFreshProblems'
import DetailHeader from '@/components/DetailHeader.vue'
import FormInput from '@/components/form/FormInput.vue'
import { problemTexts, t } from '@/i18n/text'
import type { ContentDraft, ServedTableDraft } from './contentDraft'
import { API_NAME } from './contentProblems'
import ServedTables from './ServedTables.vue'
import type { ContentChange } from './useContentChange'
import type { ContentDraftState } from './useContentDraft'

const REFUSALS = {
    pattern: 'apis.nameRefused.pattern',
    reserved: 'apis.nameRefused.reserved',
    taken: 'apis.nameRefused.taken',
    duplicate: 'apis.nameRefused.duplicate'
} as const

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

const fresh = useFreshProblems(
    () => placed.value,
    () => typed.value?.api
)
const known = (code: string): code is keyof typeof REFUSALS => code in REFUSALS
const nameErrors = computed(() =>
    fresh(API_NAME).flatMap((problem) =>
        known(problem.code) ? [t(REFUSALS[problem.code])] : problemTexts(problem)
    )
)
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
            <div class="flex max-w-sm flex-col gap-1">
                <FormInput
                    class="ident"
                    :model-value="draft.api"
                    :label="t('apis.name')"
                    :errors="nameErrors"
                    @update:model-value="rename"
                />
                <p v-if="draft.api" class="text-xs break-all text-base-content/65">
                    {{ t('apis.willAnswer', { address: apiAddress(draft.api) }) }}
                </p>
            </div>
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
