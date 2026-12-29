<script setup lang="ts">
import { computed } from 'vue'
import type { Schema } from '@/api/schema'
import AlertMessage from '@/components/AlertMessage.vue'
import ChangeAlert from '@/components/ChangeAlert.vue'
import { useFreshProblems } from '@/components/composables/useFreshProblems'
import FormInput from '@/components/form/FormInput.vue'
import ReviewDialog from '@/components/ReviewDialog.vue'
import { problemTexts, t } from '@/i18n/text'
import { renameTable } from './keyDraft'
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
const emit = defineEmits<{ readAgain: [] }>()

// The refs of the two composables, read at the top level for the template.
const { draft, placed, failure } = props.state
const { review, busy, confirm, cancel } = props.change

const table = computed(() =>
    props.state.isNew.value ? undefined : props.schema.tables[props.selected]
)
const component = computed(() => table.value?.component ?? '')
const editable = computed(() => !component.value)

const freshName = useFreshProblems(
    () => ({ name: placed.value.name }),
    () => draft.value?.name
)
</script>

<template>
    <div v-if="draft" class="flex flex-col gap-4 pt-4">
        <AlertMessage
            v-if="component"
            type="info"
            :message="t('tables.componentOwned', { name: component })"
        />
        <ChangeAlert :failure="failure" :problems="placed.other" @read-again="emit('readAgain')" />
        <fieldset v-if="editable" class="contents" :disabled="busy">
            <FormInput
                class="max-w-sm [&_input]:ident"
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
</template>
