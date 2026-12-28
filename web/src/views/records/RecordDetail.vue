<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { List, RotateCw } from '@lucide/vue'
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
import { formatDate } from '@/i18n/formats'
import { errorText, problemTexts, t } from '@/i18n/text'
import ConflictDialog from './ConflictDialog.vue'
import { listRoute } from './recordRoutes'
import { labelOf } from './recordText'
import type { DraftValue } from './recordValues'
import RecordInput from './RecordInput.vue'
import type { RecordChange } from './useRecordChange'
import type { RecordForm } from './useRecordForm'

const props = defineProps<{ schema: Schema; form: RecordForm; change: RecordChange }>()
const emit = defineEmits<{ undo: []; retry: [] }>()

const { table, record, fields, draft, included, dirty, placed, failure, opening } = props.form
const { loadError, notice, learn } = props.form
const { busy, save, remove } = props.change
const route = useRoute()

const title = computed(() =>
    record.value ? labelOf(props.schema.tables[table.value], record.value) : t('records.newTitle')
)
const system = computed(() => {
    if (!record.value) return []
    const { created_at: created, updated_at: updated } = record.value
    return [
        { label: t('records.id'), text: idOf(record.value) },
        { label: t('records.createdAt'), text: formatDate(String(created)) },
        { label: t('records.updatedAt'), text: formatDate(String(updated)) }
    ]
})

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
</script>

<template>
    <div v-if="draft" class="flex flex-col gap-4">
        <DetailHeader
            :title="title"
            editable
            :removable="record !== null"
            :dirty="dirty"
            :saving="busy"
            :blocked="sending.length > 0"
            @save="save"
            @remove="remove(title)"
            @undo="emit('undo')"
        >
            <template #badges>
                <span v-if="dirty" class="badge badge-sm badge-warning">{{
                    t('schema.dirty')
                }}</span>
                <IconLink
                    tone="open"
                    :icon="List"
                    :label="t('records.list')"
                    :to="listRoute(table, route.query)"
                />
            </template>
        </DetailHeader>
        <AlertMessage v-if="notice" type="warning" :message="t(`records.${notice}`)" />
        <p v-if="sending.length > 0" class="text-sm" role="status">{{ t('files.waiting') }}</p>
        <ChangeAlert :failure="failure" :problems="placed.other" />
        <dl v-if="system.length > 0" class="grid grid-cols-[auto_1fr] gap-x-3 text-sm">
            <template v-for="line in system" :key="line.label">
                <dt class="text-base-content/65">{{ line.label }}</dt>
                <dd class="min-w-0 break-all">{{ line.text }}</dd>
            </template>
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
        <ConflictDialog :schema="schema" :form="form" :change="change" />
    </div>
    <EmptyState
        v-else-if="loadError === 'not_found'"
        :title="t('records.missingTitle')"
        :message="t('records.missingMessage')"
    />
    <AlertMessage v-else-if="loadError" type="error" :message="errorText(loadError)">
        <IconButton
            tone="open"
            :icon="RotateCw"
            :label="t('common.retry')"
            @click="emit('retry')"
        />
    </AlertMessage>
    <LoadingSpinner v-else :message="t('common.loading')" />
</template>
