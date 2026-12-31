<script setup lang="ts">
// What the menu of a table asks: its export, its copy, and its rename or removal made as from its form.
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Check, Undo2 } from '@lucide/vue'
import type { Schema } from '@/api/schema'
import BaseModal from '@/components/BaseModal.vue'
import ChangeAlert from '@/components/ChangeAlert.vue'
import { useConfirm } from '@/components/composables/useConfirm'
import { useFreshProblems } from '@/components/composables/useFreshProblems'
import { useTableActions, type TableAction } from '@/components/composables/useTableActions'
import FormInput from '@/components/form/FormInput.vue'
import IconButton from '@/components/IconButton.vue'
import ReviewDialog from '@/components/ReviewDialog.vue'
import { problemTexts, t } from '@/i18n/text'
import ExportDialog from './ExportDialog.vue'
import { renameTable } from './keyDraft'
import { useTableChange } from './useTableChange'
import { useTableDraft } from './useTableDraft'

const props = defineProps<{
    schema: Schema | null
    read: () => Promise<void>
    // The table whose draft in the page is not saved, '' for none.
    unsaved: string
}>()
const emit = defineEmits<{ renamed: [from: string, to: string]; dropped: [name: string] }>()

const router = useRouter()
const { asked } = useTableActions()
const { confirmDialog } = useConfirm()

// A draft of its own, apart from what the page has opened.
const state = useTableDraft(() => props.schema)
const { draft, placed, failure } = state
const kind = ref<Exclude<TableAction, 'export' | 'duplicate'> | null>(null)
const table = ref('')
const exported = ref('')
const exportedTable = computed(() => props.schema?.tables[exported.value])

const open = () => state.open({ isNew: false, name: table.value })

const close = () => {
    kind.value = null
    state.open(null)
}

const change = useTableChange({
    state,
    schema: () => props.schema,
    read: () => props.read(),
    reopen: () => state.open(null),
    show: async (to) => {
        const from = table.value
        close()
        if (to === null) emit('dropped', from)
        else emit('renamed', from, to)
    }
})
const { review, busy } = change

const take = async (action: TableAction, name: string) => {
    // It changes nothing: a draft of the page stays.
    if (action === 'export') {
        exported.value = name
        return
    }
    if (action === 'duplicate') {
        await router.push({ name: 'tables', query: { create: '1', copy: name } })
        return
    }
    if (name === props.unsaved && !(await confirmDialog(t('confirm.discard')))) return
    table.value = name
    kind.value = action
    open()
    if (action === 'remove') await change.remove()
}

watch(asked, (now) => {
    if (!now) return
    asked.value = null
    void take(now.action, now.table)
})

const freshName = useFreshProblems(
    () => ({ name: placed.value.name }),
    () => draft.value?.name
)
// What is refused about something else than the name typed.
const otherProblems = computed(() => [
    ...placed.value.other,
    ...[...placed.value.fields.values()].flatMap((field) =>
        Object.values(field).flatMap((problems) => problems ?? [])
    ),
    ...[...placed.value.indexes.values()].flat()
])

const unchanged = computed(() => !draft.value?.name || draft.value.name === table.value)
const rename = () => {
    if (!unchanged.value) void change.save()
}

// The name's dialog does not come back between the confirmation and what follows it.
const confirming = ref(false)
const confirm = async () => {
    confirming.value = true
    await change.confirm()
    confirming.value = false
}

const cancel = () => {
    change.cancel()
    close()
}

const readAgain = async () => {
    const typed = draft.value?.name
    await props.read()
    open()
    if (!draft.value) close()
    else if (kind.value === 'remove') await change.remove()
    else if (typed) renameTable(draft.value, typed)
}

const idle = computed(() => review.value === null && !confirming.value)
const refused = computed(() => failure.value !== null || otherProblems.value.length > 0)
</script>

<template>
    <ExportDialog
        v-if="exportedTable"
        :key="exported"
        :table="exported"
        :definition="exportedTable"
        @close="exported = ''"
    />
    <BaseModal
        :is-open="kind === 'rename' && draft !== null && idle"
        :title="t('tables.renameTitle', { name: table })"
        @close="close"
    >
        <form v-if="draft" class="flex flex-col gap-4 text-sm" @submit.prevent="rename">
            <ChangeAlert :failure="failure" :problems="otherProblems" @read-again="readAgain" />
            <FormInput
                class="[&_input]:ident"
                :model-value="draft.name"
                :label="t('tables.name')"
                :errors="freshName('name').flatMap(problemTexts)"
                @update:model-value="renameTable(draft, $event)"
            />
        </form>
        <template #footer>
            <IconButton
                tone="plain"
                named
                :icon="Undo2"
                :label="t('action.cancel')"
                @click="close"
            />
            <IconButton
                tone="main"
                named
                :icon="Check"
                :label="t('tables.rename')"
                :disabled="busy || unchanged"
                @click="rename"
            />
        </template>
    </BaseModal>
    <BaseModal
        :is-open="kind === 'remove' && refused && idle"
        :title="t('tables.removeTitle', { name: table })"
        @close="close"
    >
        <div class="flex flex-col gap-4 text-sm">
            <ChangeAlert :failure="failure" :problems="otherProblems" @read-again="readAgain" />
        </div>
    </BaseModal>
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
</template>
