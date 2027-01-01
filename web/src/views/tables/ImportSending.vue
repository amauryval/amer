<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, useTemplateRef } from 'vue'
import { RotateCw, Upload } from '@lucide/vue'
import { getSettings } from '@/api/settings'
import { DATA_EXTENSIONS } from '@/api/dataFiles'
import type { AmerFile } from '@/api/files'
import { LAYER_EXTENSIONS } from '@/api/layers'
import AlertMessage from '@/components/AlertMessage.vue'
import IconButton from '@/components/IconButton.vue'
import { formatSize } from '@/i18n/formats'
import { t } from '@/i18n/text'
import DropOverlay from '@/views/records/DropOverlay.vue'
import { maxFileBytes } from '@/views/records/fileLimit'
import FileUploads from '@/views/records/FileUploads.vue'
import { useFileDrop } from '@/views/records/useFileDrop'
import { useUploads } from '@/views/records/useUploads'
import { isImportable, refusalOfChoice } from './importChoice'

// The sending of the file to import; it is stopped when this goes.
const emit = defineEmits<{ sent: [file: AmerFile] }>()

const input = useTemplateRef<HTMLInputElement>('input')
const chosen = shallowRef<File | null>(null)
const refused = ref('')

const refusalOf = (name: string, message: string) => t('files.failed', { name, message })

const { uploads, failures, sending, send, stop } = useUploads((file) => {
    if (isImportable(file)) emit('sent', file)
    else refused.value = refusalOf(file.name, t('tableCopy.import.wrongKind'))
})

const sendFile = (file: File) => {
    chosen.value = file
    refused.value = ''
    send([file])
}

const choose = ([file]: File[]) => {
    if (!file || sending.value) return
    const reason = refusalOfChoice(file)
    if (!reason) return sendFile(file)
    chosen.value = null
    refused.value = refusalOf(file.name, reason)
}

const problems = computed(() => (refused.value ? [refused.value] : failures.value))
// A file of another kind would be refused again.
const retried = computed(() => (refused.value || sending.value ? null : chosen.value))

const controller = new AbortController()
const unheldDays = ref<number | null>(null)
onMounted(() => {
    void getSettings(controller.signal)
        .then((settings) => {
            unheldDays.value = settings.unheld_days ?? null
        })
        .catch(() => undefined)
})
onBeforeUnmount(() => controller.abort())

const maxBytes = ref<number | null>(null)
void maxFileBytes().then((max) => (maxBytes.value = max))
const takes = computed(() => {
    const kinds = t('tableCopy.import.kinds')
    if (maxBytes.value === null) return kinds
    return t('files.takesUpTo', { kinds, size: formatSize(maxBytes.value) })
})

const { over, dragged, left, dropped } = useFileDrop(() => !sending.value, choose)

const onFiles = () => {
    choose([...(input.value?.files ?? [])])
    if (input.value) input.value.value = ''
}
</script>

<template>
    <div class="-m-4 flex flex-col gap-3 p-4" @dragover="dragged" @dragleave="left" @drop="dropped">
        <p class="text-sm">
            {{
                unheldDays === null
                    ? t('tableCopy.import.alone')
                    : t('tableCopy.import.retention', { count: unheldDays }, unheldDays)
            }}
        </p>
        <div class="flex flex-col gap-1">
            <div v-if="sending" class="rounded-field border border-(--edge)">
                <FileUploads :uploads="uploads" @stop="stop" />
            </div>
            <div
                v-else
                class="relative flex min-h-28 flex-col items-center justify-center gap-2 rounded-field border border-dashed border-(--edge) p-3 text-center"
            >
                <span
                    class="flex items-center gap-2 text-sm text-base-content/65 max-sm:hidden pointer-coarse:hidden"
                >
                    <Upload class="h-5 w-5" aria-hidden="true" />
                    {{ t('files.drop', {}, 1) }}
                </span>
                <IconButton
                    tone="plain"
                    named
                    data-dialog-first
                    class="border border-(--edge)"
                    :icon="Upload"
                    :label="t('files.send', {}, 1)"
                    @click="input?.click()"
                />
                <DropOverlay v-if="over" />
            </div>
            <p class="text-xs text-base-content/65">{{ takes }}</p>
        </div>
        <AlertMessage
            v-for="problem in problems"
            :key="problem"
            type="error"
            class="wrap-anywhere"
            :message="problem"
        >
            <IconButton
                v-if="retried"
                tone="plain"
                named
                :icon="RotateCw"
                :label="t('common.retry')"
                @click="sendFile(retried)"
            />
        </AlertMessage>
        <input
            ref="input"
            type="file"
            class="hidden"
            tabindex="-1"
            :accept="[...DATA_EXTENSIONS, ...LAYER_EXTENSIONS].join(',')"
            @change="onFiles"
        />
    </div>
</template>
