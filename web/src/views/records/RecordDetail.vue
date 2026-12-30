<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { List, Map as MapIcon, RotateCw } from '@lucide/vue'
import { useRoute } from 'vue-router'
import { idOf } from '@/api/records'
import type { Schema } from '@/api/schema'
import AlertMessage from '@/components/AlertMessage.vue'
import ChangeAlert from '@/components/ChangeAlert.vue'
import { useFreshProblems } from '@/components/composables/useFreshProblems'
import DetailHeader from '@/components/DetailHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import IconButton from '@/components/IconButton.vue'
import IconLink from '@/components/IconLink.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import TableHead from '@/components/TableHead.vue'
import { formatDate } from '@/i18n/formats'
import { countText, errorText, problemTexts, t } from '@/i18n/text'
import ConflictDialog from './ConflictDialog.vue'
import { viewOf } from './mapAddress'
import { listRoute } from './recordRoutes'
import { labelOf } from './recordText'
import type { DraftValue } from './recordValues'
import RecordInput from './RecordInput.vue'
import { useDrawing } from './useDrawing'
import type { RecordChange } from './useRecordChange'
import type { RecordForm } from './useRecordForm'

// The table the address names, known before its record is read.
const props = defineProps<{
    schema: Schema
    table: string
    form: RecordForm
    change: RecordChange
}>()
const emit = defineEmits<{ undo: []; retry: [] }>()

const { record, fields, draft, included, dirty, placed, failure, opening } = props.form
const { loadError, notice, learn, drawn, aroundNotice } = props.form
const { writes } = drawn
const { busy, save, remove } = props.change
const route = useRoute()

const title = computed(() =>
    record.value ? labelOf(props.schema.tables[props.table], record.value) : t('records.newTitle')
)
const system = computed(() => {
    if (!record.value) return []
    const { created_at: created, updated_at: updated } = record.value
    return [
        { label: t('records.id'), text: idOf(record.value), ident: true },
        { label: t('records.createdAt'), text: formatDate(String(created)), ident: false },
        { label: t('records.updatedAt'), text: formatDate(String(updated)), ident: false }
    ]
})

// Where the way back leads.
const onMap = computed(() => viewOf(route.query, props.schema.tables[props.table]) === 'map')

const set = (name: string, value: DraftValue) => {
    if (draft.value) draft.value = { ...draft.value, [name]: value }
}

const sending = ref<string[]>([])
watch(opening, () => (sending.value = []))

const setSending = (name: string, busy: boolean) => {
    const others = sending.value.filter((other) => other !== name)
    sending.value = busy ? [...others, name] : others
}

const fresh = useFreshProblems(
    () => placed.value.fields,
    (name) => draft.value?.[name]
)

// Why a save waits, told beside the form and on its enlarged map.
const { waiting } = useDrawing({
    schema: () => props.schema,
    table: () => props.table,
    form: props.form,
    change: props.change,
    sending: () => sending.value.length > 0,
    problems: () => [...Object.keys(placed.value.fields).flatMap(fresh), ...placed.value.other],
    undo: () => emit('undo')
})
</script>

<template>
    <TableHead :name="table" :schema="schema" />
    <div v-if="draft" class="flex flex-col gap-4 pt-4">
        <DetailHeader
            :title="title"
            editable
            :removable="record !== null"
            :fresh="record === null"
            :dirty="dirty"
            :saving="busy"
            :blocked="waiting.length > 0"
            @save="save"
            @remove="remove(title)"
            @undo="emit('undo')"
        >
            <template #badges>
                <span v-if="dirty" class="badge badge-sm badge-warning">{{
                    t('schema.dirty')
                }}</span>
                <span v-if="writes.length > 0" class="text-sm text-base-content/85" role="status">
                    {{ countText('map.edit.others', writes.length) }}
                </span>
                <IconLink
                    tone="plain"
                    class="max-sm:hidden"
                    :icon="onMap ? MapIcon : List"
                    :label="t(onMap ? 'map.map' : 'records.list')"
                    :to="listRoute(table, route.query)"
                />
            </template>
        </DetailHeader>
        <div class="flex w-full max-w-2xl flex-col gap-4">
            <AlertMessage v-if="notice" type="warning" :message="t(`records.${notice}`)" />
            <AlertMessage v-if="aroundNotice" type="error" :message="aroundNotice" />
            <p v-for="reason in waiting" :key="reason" class="text-sm" role="status">
                {{ reason }}
            </p>
            <ChangeAlert :failure="failure" :problems="placed.other" />
            <dl
                v-if="system.length > 0"
                class="flex flex-wrap gap-x-5 gap-y-1 text-xs text-base-content/65"
            >
                <div v-for="line in system" :key="line.label" class="flex min-w-0 gap-1.5">
                    <dt>{{ line.label }}</dt>
                    <dd
                        class="min-w-0 break-all text-base-content/85 tabular-nums"
                        :class="{ ident: line.ident }"
                    >
                        {{ line.text }}
                    </dd>
                </div>
            </dl>
            <fieldset :key="opening" class="contents" :disabled="busy">
                <RecordInput
                    v-for="field in fields"
                    :key="field.name"
                    :model-value="draft[field.name] ?? ''"
                    :schema="schema"
                    :field="field"
                    :included="included"
                    :errors="fresh(field.name).flatMap(problemTexts)"
                    @update:model-value="set(field.name, $event)"
                    @learn="learn"
                    @sending="setSending(field.name, $event)"
                />
            </fieldset>
        </div>
        <ConflictDialog :schema="schema" :form="form" :change="change" />
    </div>
    <EmptyState
        v-else-if="loadError === 'not_found'"
        :title="t('records.missingTitle')"
        :message="t('records.missingMessage')"
    />
    <AlertMessage v-else-if="loadError" class="mt-4" type="error" :message="errorText(loadError)">
        <IconButton
            tone="plain"
            named
            :icon="RotateCw"
            :label="t('common.retry')"
            @click="emit('retry')"
        />
    </AlertMessage>
    <LoadingSpinner v-else :message="t('common.loading')" />
</template>
