<script setup lang="ts">
import { computed } from 'vue'
import type { Schema } from '@/api/schema'
import AlertMessage from '@/components/AlertMessage.vue'
import DetailHeader from '@/components/DetailHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import FormInput from '@/components/form/FormInput.vue'
import ReviewDialog from '@/components/ReviewDialog.vue'
import { problemTexts, t } from '@/i18n/text'
import TableAlert from './TableAlert.vue'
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
const emit = defineEmits<{ undo: []; readAgain: [] }>()

// The refs of the two composables, read at the top level for the template.
const { draft, isNew, dirty, placed, failure } = props.state
const { review, busy, save, remove, confirm, cancel } = props.change

const table = computed(() => (isNew.value ? undefined : props.schema.tables[props.selected]))
const component = computed(() => table.value?.component ?? '')
const editable = computed(() => !props.schema.read_only && !component.value)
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
                    t('tables.dirty')
                }}</span>
            </template>
        </DetailHeader>
        <AlertMessage
            v-if="component"
            type="info"
            :message="t('tables.componentOwned', { name: component })"
        />
        <TableAlert :failure="failure" :problems="placed.other" @read-again="emit('readAgain')" />
        <fieldset v-if="editable" class="contents" :disabled="busy">
            <FormInput
                v-if="isNew"
                v-model="draft.name"
                :label="t('tables.name')"
                :errors="placed.name.flatMap(problemTexts)"
            />
            <TableFields
                :model-value="draft"
                :placed="placed"
                :tables="Object.keys(schema.tables)"
            />
        </fieldset>
        <TableStructure v-else-if="table" :table="table" />
        <ReviewDialog
            :is-open="review !== null"
            :drop="review !== null && review.definition === null"
            :sql="review?.plan.sql ?? ''"
            :lost="review?.plan.lost ?? {}"
            :hidden="review?.hidden ?? []"
            :name="review?.name ?? ''"
            :busy="busy"
            @confirm="confirm"
            @cancel="cancel"
        />
    </div>
    <EmptyState v-else :title="t('tables.missingTitle')" :message="t('tables.missingMessage')" />
</template>
