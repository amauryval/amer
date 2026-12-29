<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { FILES_TABLE, readFile, type AmerFile } from '@/api/files'
import type { Included } from '@/api/records'
import type { FieldDefinition } from '@/api/schema'
import { takesContents, takesType } from '@/components/fileKinds'
import FieldErrors from '@/components/form/FieldErrors.vue'
import FormLegend from '@/components/form/FormLegend.vue'
import { problemTexts, t } from '@/i18n/text'
import ChosenList from './ChosenList.vue'
import FileAdd from './FileAdd.vue'
import FileEntry from './FileEntry.vue'
import FileUploads from './FileUploads.vue'
import { fileLabel } from './recordText'
import type { DraftValue } from './recordValues'
import { useFileDrop } from './useFileDrop'
import { useUploads } from './useUploads'

const props = defineProps<{
    field: FieldDefinition
    label: string
    included: Included
    errors: string[]
}>()
const emit = defineEmits<{ learn: [included: Included]; sending: [sending: boolean] }>()
const value = defineModel<DraftValue>({ required: true })

const many = computed(() => props.field.type === 'files')
const ids = computed(() => [value.value].flat().filter((id) => id !== ''))
const items = computed(() =>
    ids.value.map((id) => {
        const record = props.included[FILES_TABLE]?.[id]
        const file = record ? readFile(record) : null
        return { id, label: fileLabel(id, props.included), file }
    })
)

const learn = (file: AmerFile) => emit('learn', { [FILES_TABLE]: { [file.id]: file.record } })

const keep = (kept: string[]) => (value.value = many.value ? kept : (kept[0] ?? ''))

const add = (file: AmerFile) => {
    learn(file)
    if (!ids.value.includes(file.id)) keep(many.value ? [...ids.value, file.id] : [file.id])
}

const refused = ref<string[]>([])

const sent = (file: AmerFile) => {
    if (takesType(props.field.accept, file.type)) return add(file)
    const params = { accept: props.field.accept }
    const texts = problemTexts({ path: props.field.name, code: 'accept', params })
    refused.value = [
        ...refused.value,
        ...texts.map((message) => t('files.failed', { name: file.name, message }))
    ]
}

const { uploads, failures, sending, send, stop } = useUploads(sent)

const sendFiles = (files: File[]) => {
    refused.value = []
    send(many.value ? files : files.slice(0, 1))
}

watch(sending, (now) => emit('sending', now))
onBeforeUnmount(() => emit('sending', false))

const empty = computed(() => items.value.length === 0)
const problems = computed(() => [...props.errors, ...failures.value, ...refused.value])

const boxed = computed(() => !empty.value || uploads.value.length > 0)

const { over, dragged, left, dropped } = useFileDrop(
    () => takesContents(props.field.accept),
    sendFiles
)
</script>

<template>
    <fieldset class="fieldset w-full min-w-0" @dragover="dragged" @dragleave="left" @drop="dropped">
        <FormLegend :text="label" />
        <div
            class="relative min-w-0"
            :class="
                boxed && [
                    'rounded-field border',
                    problems.length > 0 ? 'border-error' : 'border-(--edge)'
                ]
            "
        >
            <ChosenList
                :items="items"
                :many="many"
                spread
                :unlink-label="t('records.unlink', { name: field.name })"
                @change="keep"
            >
                <template #default="{ item }">
                    <FileEntry v-if="item.file" :file="item.file" @changed="learn" />
                    <span v-else class="block min-w-0 grow truncate text-sm">{{ item.label }}</span>
                </template>
                <template v-if="!many" #actions="{ item }">
                    <FileAdd
                        :replaced="item.label"
                        :accept="field.accept"
                        :many="false"
                        :excluded="ids"
                        @choose="add"
                        @send="sendFiles"
                    />
                </template>
            </ChosenList>
            <FileUploads
                :class="{ 'border-t border-(--rule)': !empty }"
                :uploads="uploads"
                @stop="stop"
            />
            <div v-if="many || !boxed" :class="{ 'border-t border-(--rule) px-2 py-1': boxed }">
                <FileAdd
                    :accept="field.accept"
                    :many="many"
                    :excluded="ids"
                    @choose="add"
                    @send="sendFiles"
                />
            </div>
            <FieldErrors :class="boxed ? 'px-3 pb-2' : 'mt-1'" :errors="problems" />
            <div
                v-if="over"
                class="pointer-events-none absolute -inset-px z-30 flex items-center justify-center rounded-field border-2 border-mark bg-[color-mix(in_oklch,var(--mark)_12%,var(--color-base-100))] text-sm font-medium"
            >
                {{ t('files.release') }}
            </div>
        </div>
        <p v-if="!empty" class="text-xs text-base-content/65">{{ t('files.privateHint') }}</p>
    </fieldset>
</template>
