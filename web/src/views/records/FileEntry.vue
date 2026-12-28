<script setup lang="ts">
import { computed, nextTick, ref, useTemplateRef } from 'vue'
import { Check, Download, Pencil, X } from '@lucide/vue'
import { contentUrl, type AmerFile } from '@/api/files'
import FormSwitch from '@/components/form/FormSwitch.vue'
import IconButton from '@/components/IconButton.vue'
import { TONE_CLASSES } from '@/components/buttonTone'
import { t } from '@/i18n/text'
import { detailText } from './fileTexts'
import FileThumb from './FileThumb.vue'
import { useFileChange } from './useFileChange'

const props = defineProps<{ file: AmerFile }>()
const emit = defineEmits<{ changed: [file: AmerFile] }>()

const { busy, message, change } = useFileChange(
    () => props.file,
    (file) => emit('changed', file)
)

const address = computed(() => props.file.url ?? contentUrl(props.file))

const renaming = ref(false)
const typed = ref('')
const input = useTemplateRef<HTMLInputElement>('input')

const startRenaming = async () => {
    typed.value = props.file.name
    renaming.value = true
    await nextTick()
    input.value?.focus()
}

const rename = async () => {
    if (typed.value === props.file.name || (await change({ name: typed.value }))) {
        renaming.value = false
    }
}

const setPrivate = (hidden: boolean) => change({ private: hidden })
</script>

<template>
    <div class="flex min-w-0 items-center gap-2">
        <FileThumb :file="file" />
        <div class="flex min-w-0 grow flex-col">
            <div v-if="renaming" class="flex items-center gap-1">
                <input
                    ref="input"
                    v-model="typed"
                    class="input input-sm w-full min-w-0"
                    type="text"
                    autocomplete="off"
                    :aria-label="t('files.newName', { name: file.name })"
                    @keydown.enter.prevent="rename"
                    @keydown.esc.stop.prevent="renaming = false"
                />
                <IconButton
                    tone="save"
                    :icon="Check"
                    :label="t('files.confirmName')"
                    :disabled="busy || typed === ''"
                    @click="rename"
                />
                <IconButton
                    tone="move"
                    :icon="X"
                    :label="t('files.cancelName')"
                    @click="renaming = false"
                />
            </div>
            <div v-else class="flex min-w-0 items-center gap-1">
                <a
                    class="link min-w-0 truncate text-sm link-hover"
                    :href="address"
                    target="_blank"
                    rel="noopener noreferrer"
                    :title="t('files.open', { name: file.name })"
                    >{{ file.name }}</a
                >
                <a
                    v-if="!file.url"
                    class="btn btn-square btn-sm"
                    :class="TONE_CLASSES.open"
                    :href="contentUrl(file, { download: true })"
                    :title="t('files.download', { name: file.name })"
                    :aria-label="t('files.download', { name: file.name })"
                >
                    <Download class="h-4 w-4" aria-hidden="true" />
                </a>
                <IconButton
                    tone="open"
                    :icon="Pencil"
                    :label="t('files.rename', { name: file.name })"
                    @click="startRenaming"
                />
            </div>
            <div class="flex flex-wrap items-center gap-x-3 text-xs text-base-content/65">
                <span class="break-all">{{ detailText(file) }}</span>
                <span v-if="file.private" class="badge badge-sm">{{
                    t('files.privateBadge')
                }}</span>
                <FormSwitch
                    :model-value="file.private"
                    :label="t('files.privateBadge')"
                    :name="t('files.privateOf', { name: file.name })"
                    :disabled="busy"
                    @update:model-value="setPrivate"
                />
            </div>
            <p v-if="message" class="text-xs text-error" role="alert">{{ message }}</p>
        </div>
    </div>
</template>
