<script setup lang="ts">
import { computed, ref, useTemplateRef } from 'vue'
import { Link, Upload } from '@lucide/vue'
import type { AmerFile } from '@/api/files'
import BaseModal from '@/components/BaseModal.vue'
import { inputAccept, takesContents, takesLinks } from '@/components/fileKinds'
import IconButton from '@/components/IconButton.vue'
import { formatSize } from '@/i18n/formats'
import { acceptText, t } from '@/i18n/text'
import FileLibrary from './FileLibrary.vue'
import { maxFileBytes } from './fileLimit'
import { useFileDrop } from './useFileDrop'

const props = defineProps<{
    isOpen: boolean
    title: string
    accept: string[] | undefined
    many: boolean
    excluded: string[]
    // Whether a file already sent could go in the field.
    choosable: boolean
}>()
const emit = defineEmits<{
    choose: [file: AmerFile]
    send: [files: File[]]
    link: []
    close: []
}>()

const input = useTemplateRef<HTMLInputElement>('input')
const contents = computed(() => takesContents(props.accept))

const maxBytes = ref<number | null>(null)
void maxFileBytes().then((max) => (maxBytes.value = max))
const takes = computed(() => {
    const kinds = acceptText(props.accept)
    if (maxBytes.value === null || !contents.value) return kinds
    return t('files.takesUpTo', { kinds, size: formatSize(maxBytes.value) })
})

const { over, dragged, left, dropped } = useFileDrop(
    () => contents.value,
    (files) => emit('send', files)
)

const onFiles = () => {
    const chosen = [...(input.value?.files ?? [])]
    if (chosen.length > 0) emit('send', chosen)
    if (input.value) input.value.value = ''
}
</script>

<template>
    <BaseModal :is-open="isOpen" :title="title" @close="emit('close')">
        <div
            class="-m-4 flex flex-col gap-3 p-4"
            @dragover="dragged"
            @dragleave="left"
            @drop="dropped"
        >
            <div class="flex flex-col gap-1">
                <div
                    v-if="contents"
                    class="relative flex min-h-28 flex-col items-center justify-center gap-2 rounded-field border border-dashed border-(--edge) p-3 text-center"
                >
                    <span
                        class="flex items-center gap-2 text-sm text-base-content/65 max-sm:hidden pointer-coarse:hidden"
                    >
                        <Upload class="h-5 w-5" aria-hidden="true" />
                        {{ t('files.drop', {}, many ? 2 : 1) }}
                    </span>
                    <IconButton
                        tone="plain"
                        named
                        data-dialog-first
                        class="border border-(--edge)"
                        :icon="Upload"
                        :label="t('files.send', {}, many ? 2 : 1)"
                        @click="input?.click()"
                    />
                    <div
                        v-if="over"
                        class="pointer-events-none absolute -inset-px z-30 flex items-center justify-center rounded-field border-2 border-mark bg-[color-mix(in_oklch,var(--mark)_12%,var(--color-base-100))] text-sm font-medium"
                    >
                        {{ t('files.release') }}
                    </div>
                </div>
                <p class="text-xs text-base-content/65">{{ takes }}</p>
            </div>
            <IconButton
                v-if="takesLinks(accept)"
                tone="plain"
                named
                data-dialog-first
                class="self-start border border-(--edge)"
                :icon="Link"
                :label="t('files.addLink')"
                @click="emit('link')"
            />
            <section v-if="choosable" class="flex flex-col gap-2">
                <h3 class="text-sm font-semibold">{{ t('files.already') }}</h3>
                <FileLibrary
                    :accept="accept"
                    :excluded="excluded"
                    @choose="emit('choose', $event)"
                />
            </section>
        </div>
    </BaseModal>
    <input
        v-if="contents"
        ref="input"
        type="file"
        class="hidden"
        tabindex="-1"
        :multiple="many"
        :accept="inputAccept(accept)"
        @change="onFiles"
    />
</template>
