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

const over = ref(false)
const accepting = computed(() => takesContents(props.field.accept))

const dragged = (event: DragEvent) => {
    if (!accepting.value || !event.dataTransfer?.types.includes('Files')) return
    event.preventDefault()
    over.value = true
}

// Passing over a child leaves the field too: only what goes outside it counts.
const left = ({ currentTarget, relatedTarget }: DragEvent) => {
    const inside =
        currentTarget instanceof Node &&
        relatedTarget instanceof Node &&
        currentTarget.contains(relatedTarget)
    if (!inside) over.value = false
}

const dropped = (event: DragEvent) => {
    over.value = false
    const files = [...(event.dataTransfer?.files ?? [])]
    if (!accepting.value || files.length === 0) return
    event.preventDefault()
    sendFiles(files)
}
</script>

<template>
    <fieldset
        class="fieldset w-full min-w-0 rounded-md"
        :class="{ 'outline-2 outline-primary outline-dashed': over }"
        @dragover="dragged"
        @dragleave="left"
        @drop="dropped"
    >
        <FormLegend :text="label" />
        <ChosenList
            :items="items"
            :many="many"
            :unlink-label="t('records.unlink', { name: field.name })"
            @change="keep"
        >
            <template #default="{ item }">
                <FileEntry v-if="item.file" :file="item.file" @changed="learn" />
                <span v-else class="block truncate text-sm">{{ item.label }}</span>
            </template>
        </ChosenList>
        <p v-if="items.length > 0" class="text-xs text-base-content/65">
            {{ t('files.privateHint') }}
        </p>
        <FileUploads :uploads="uploads" @stop="stop" />
        <FileAdd
            :accept="field.accept"
            :many="many"
            :excluded="ids"
            @choose="add"
            @send="sendFiles"
        />
        <FieldErrors :errors="[...errors, ...failures, ...refused]" />
    </fieldset>
</template>
