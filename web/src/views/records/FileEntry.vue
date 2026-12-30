<script setup lang="ts">
import { nextTick, ref, useTemplateRef } from 'vue'
import { Check, Download, Pencil, X } from '@lucide/vue'
import { contentUrl, type AmerFile } from '@/api/files'
import FormSwitch from '@/components/form/FormSwitch.vue'
import IconButton from '@/components/IconButton.vue'
import { buttonClasses } from '@/components/buttonTone'
import { t } from '@/i18n/text'
import { actionHue } from '@/components/iconHues'
import { detailText } from './fileTexts'
import FileThumb from './FileThumb.vue'
import { useFileChange } from './useFileChange'

// Its parts and its actions stand in the row of the list, the actions at the right.
const props = defineProps<{ file: AmerFile }>()
const emit = defineEmits<{ changed: [file: AmerFile] }>()

const { busy, message, change } = useFileChange(
    () => props.file,
    (file) => emit('changed', file)
)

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
    <div class="contents">
        <FileThumb :file="file" />
        <div class="flex min-w-0 grow basis-40 flex-col">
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
                    tone="plain"
                    :icon="Check"
                    :label="t('files.confirmName')"
                    :disabled="busy || typed === ''"
                    @click="rename"
                />
                <IconButton
                    tone="plain"
                    :icon="X"
                    :label="t('files.cancelName')"
                    @click="renaming = false"
                />
            </div>
            <a
                v-else
                class="link min-w-0 truncate text-sm link-hover pointer-coarse:leading-11"
                :href="file.url"
                target="_blank"
                rel="noopener noreferrer"
                :title="t('files.open', { name: file.name })"
                >{{ file.name }}</a
            >
            <div
                class="flex flex-wrap items-center gap-x-3 text-xs text-base-content/65 pointer-coarse:[&_label]:min-h-11"
            >
                <span class="break-all">{{ detailText(file) }}</span>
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
        <div v-if="!renaming" class="ml-auto flex shrink-0 gap-1">
            <IconButton
                tone="plain"
                :icon="Pencil"
                :label="t('files.rename', { name: file.name })"
                @click="startRenaming"
            />
            <a
                v-if="file.digest !== null"
                :class="buttonClasses('plain')"
                :href="contentUrl(file, { download: true })"
                :title="t('files.download', { name: file.name })"
                :aria-label="t('files.download', { name: file.name })"
            >
                <Download class="h-4.5 w-4.5" :class="actionHue(Download)" aria-hidden="true" />
            </a>
        </div>
    </div>
</template>
