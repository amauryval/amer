<script setup lang="ts">
import { computed } from 'vue'
import { Copy } from '@lucide/vue'
import type { Schema } from '@/api/schema'
import BackButton from '@/components/BackButton.vue'
import DetailHeader from '@/components/DetailHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import IconButton from '@/components/IconButton.vue'
import SaveActions from '@/components/SaveActions.vue'
import TableHead from '@/components/TableHead.vue'
import { t } from '@/i18n/text'
import TableForm from './TableForm.vue'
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
const { draft, isNew, dirty } = props.state
const { busy, save, remove } = props.change

const table = computed(() => (isNew.value ? undefined : props.schema.tables[props.selected]))
const component = computed(() => table.value?.component ?? '')
const editable = computed(() => !component.value)
</script>

<template>
    <div v-if="draft">
        <DetailHeader
            v-if="isNew"
            :title="draft.name || t('tables.newTitle')"
            editable
            fresh
            :removable="false"
            :dirty="dirty"
            :saving="busy"
            @save="save"
            @undo="emit('undo')"
        >
            <template #badges>
                <span v-if="dirty" class="badge badge-sm badge-warning max-sm:hidden">{{
                    t('schema.dirty')
                }}</span>
            </template>
        </DetailHeader>
        <TableHead v-else-if="selected" :name="selected" :schema="schema">
            <template #badges>
                <span v-if="dirty" class="badge badge-sm badge-warning max-sm:hidden">{{
                    t('schema.dirty')
                }}</span>
            </template>
            <template #actions>
                <IconButton
                    tone="plain"
                    :class="{ 'max-sm:hidden': dirty }"
                    :icon="Copy"
                    :label="t('tables.duplicate')"
                    :disabled="busy"
                    @click="emit('duplicate')"
                />
                <SaveActions
                    v-if="editable"
                    removable
                    :dirty="dirty"
                    :saving="busy"
                    @save="save"
                    @remove="remove"
                    @undo="emit('undo')"
                />
            </template>
        </TableHead>
        <TableForm
            :schema="schema"
            :state="state"
            :change="change"
            :selected="selected"
            @read-again="emit('readAgain')"
        />
    </div>
    <EmptyState v-else :title="t('tables.missingTitle')" :message="t('tables.missingMessage')">
        <BackButton />
    </EmptyState>
</template>
