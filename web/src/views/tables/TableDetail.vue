<script setup lang="ts">
import { computed } from 'vue'
import { Copy, Rows3, Share2 } from '@lucide/vue'
import type { Schema } from '@/api/schema'
import AlertMessage from '@/components/AlertMessage.vue'
import ChangeAlert from '@/components/ChangeAlert.vue'
import { useFreshProblems } from '@/components/composables/useFreshProblems'
import DetailHeader from '@/components/DetailHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import FormInput from '@/components/form/FormInput.vue'
import IconButton from '@/components/IconButton.vue'
import IconLink from '@/components/IconLink.vue'
import ReviewDialog from '@/components/ReviewDialog.vue'
import { problemTexts, t } from '@/i18n/text'
import { renameTable } from './draft'
import LinkedFrom from './LinkedFrom.vue'
import TableFields from './TableFields.vue'
import TableStructure from './TableStructure.vue'
import type { useTableChange } from './useTableChange'
import type { TableDraftState } from './useTableDraft'

const props = defineProps<{
    schema: Schema
    state: TableDraftState
    change: ReturnType<typeof useTableChange>
    selected: string
}>()
const emit = defineEmits<{ undo: []; readAgain: []; duplicate: [] }>()

// The refs of the two composables, read at the top level for the template.
const { draft, isNew, dirty, placed, failure } = props.state
const { review, busy, save, remove, confirm, cancel } = props.change

const table = computed(() => (isNew.value ? undefined : props.schema.tables[props.selected]))
const component = computed(() => table.value?.component ?? '')
const editable = computed(() => !component.value)

const freshName = useFreshProblems(
    () => ({ name: placed.value.name }),
    () => draft.value?.name
)
</script>

<template>
    <div v-if="draft" class="flex flex-col gap-4">
        <DetailHeader
            :title="isNew ? draft.name || t('tables.newTitle') : selected"
            :editable="editable"
            :removable="!isNew"
            :dirty="dirty"
            :saving="busy"
            @save="save"
            @remove="remove"
            @undo="emit('undo')"
        >
            <template #badges>
                <span v-if="dirty" class="badge badge-sm badge-warning">{{
                    t('schema.dirty')
                }}</span>
                <IconLink
                    tone="open"
                    v-if="!isNew"
                    :icon="Rows3"
                    :label="t('tables.data')"
                    :to="{ name: 'records-table', params: { table: draft.was } }"
                />
                <IconLink
                    tone="open"
                    v-if="!isNew"
                    :icon="Share2"
                    :label="t('tables.channels')"
                    :to="{ name: 'channel-table', params: { table: draft.was } }"
                />
                <IconButton
                    tone="create"
                    v-if="!isNew"
                    :icon="Copy"
                    :label="t('tables.duplicate')"
                    :disabled="busy"
                    @click="emit('duplicate')"
                />
            </template>
        </DetailHeader>
        <AlertMessage
            v-if="component"
            type="info"
            :message="t('tables.componentOwned', { name: component })"
        />
        <ChangeAlert :failure="failure" :problems="placed.other" @read-again="emit('readAgain')" />
        <fieldset v-if="editable" class="contents" :disabled="busy">
            <FormInput
                :model-value="draft.name"
                :label="t('tables.name')"
                :errors="freshName('name').flatMap(problemTexts)"
                @update:model-value="renameTable(draft, $event)"
            />
            <TableFields
                :model-value="draft"
                :placed="placed"
                :tables="Object.keys(schema.tables)"
            />
        </fieldset>
        <TableStructure v-else-if="table" :table="table" />
        <LinkedFrom v-if="table" :schema="schema" :name="selected" />
        <ReviewDialog
            :is-open="review !== null"
            :drop="review?.drop ?? false"
            :lost="review?.lost ?? {}"
            :hidden="review?.hidden ?? []"
            :revoked="review?.revoked ?? []"
            :name="review?.name ?? ''"
            :moved="review?.moved"
            :busy="busy"
            @confirm="confirm"
            @cancel="cancel"
        />
    </div>
    <EmptyState v-else :title="t('tables.missingTitle')" :message="t('tables.missingMessage')" />
</template>
