<script setup lang="ts">
import { computed, onMounted, useTemplateRef } from 'vue'
import { X } from '@lucide/vue'
import type { Schema } from '@/api/schema'
import DetailHeader from '@/components/DetailHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import TableForm from '@/views/tables/TableForm.vue'
import type { TablePanelState } from './useTablePanel'

const props = defineProps<{ schema: Schema; panel: TablePanelState }>()
const emit = defineEmits<{ readAgain: [] }>()

// The refs of the composables, read at the top level for the template.
const { selected, close, reopen } = props.panel
const { draft, isNew, dirty } = props.panel.state
const { busy, save, remove } = props.panel.change

const title = computed(() => {
    if (!isNew.value) return selected.value
    return draft.value?.name || t('tables.newTitle')
})
const editable = computed(() => isNew.value || !props.schema.tables[selected.value]?.component)

const aside = useTemplateRef<HTMLElement>('aside')
onMounted(() => aside.value?.focus({ preventScroll: true }))
</script>

<template>
    <aside
        ref="aside"
        tabindex="-1"
        class="panel absolute inset-0 z-30 flex flex-col lg:static lg:z-auto lg:w-112 lg:shrink-0"
        :aria-label="title"
    >
        <div class="pane min-h-0 flex-1 overflow-y-auto">
            <template v-if="draft">
                <DetailHeader
                    :title="title"
                    :ident="!isNew"
                    :editable="editable"
                    :fresh="isNew"
                    :removable="!isNew"
                    :dirty="dirty"
                    :saving="busy"
                    @save="save"
                    @remove="remove"
                    @undo="reopen"
                >
                    <template #badges>
                        <span v-if="dirty" class="badge badge-sm badge-warning max-sm:hidden">{{
                            t('schema.dirty')
                        }}</span>
                    </template>
                    <template #close>
                        <IconButton
                            tone="plain"
                            :icon="X"
                            :label="t('diagram.closePanel')"
                            @click="close"
                        />
                    </template>
                </DetailHeader>
                <TableForm
                    :schema="schema"
                    :state="panel.state"
                    :change="panel.change"
                    :selected="selected"
                    @read-again="emit('readAgain')"
                />
            </template>
            <EmptyState
                v-else
                :title="t('tables.missingTitle')"
                :message="t('tables.missingMessage')"
            >
                <IconButton
                    tone="plain"
                    named
                    :icon="X"
                    :label="t('diagram.closePanel')"
                    @click="close"
                />
            </EmptyState>
        </div>
    </aside>
</template>
