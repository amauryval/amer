<script setup lang="ts">
import { ref, useTemplateRef } from 'vue'
import { FolderOpen, Link, Upload } from '@lucide/vue'
import type { AmerFile } from '@/api/files'
import { inputAccept, takesContents, takesLinks } from '@/components/fileKinds'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import AddLinkDialog from './AddLinkDialog.vue'
import FilePicker from './FilePicker.vue'
import { useChoosable } from './useChoosable'

const props = defineProps<{ accept: string[] | undefined; many: boolean; excluded: string[] }>()
const emit = defineEmits<{ choose: [file: AmerFile]; send: [files: File[]] }>()

const input = useTemplateRef<HTMLInputElement>('input')
const picking = ref(false)
const linking = ref(false)
const { choosable } = useChoosable(
    () => props.accept,
    () => props.excluded
)

const onFiles = () => {
    const chosen = [...(input.value?.files ?? [])]
    if (chosen.length > 0) emit('send', chosen)
    if (input.value) input.value.value = ''
}

const pick = (file: AmerFile) => {
    emit('choose', file)
    if (!props.many) picking.value = false
}

const addLink = (file: AmerFile) => {
    emit('choose', file)
    linking.value = false
}
</script>

<template>
    <div class="flex flex-wrap items-center gap-2">
        <IconButton
            v-if="choosable"
            tone="open"
            :icon="FolderOpen"
            :label="t('files.choose')"
            @click="picking = true"
        />
        <template v-if="takesContents(accept)">
            <IconButton
                tone="create"
                :icon="Upload"
                :label="t('files.send', {}, many ? 2 : 1)"
                @click="input?.click()"
            />
            <input
                ref="input"
                type="file"
                class="hidden"
                tabindex="-1"
                :multiple="many"
                :accept="inputAccept(accept)"
                @change="onFiles"
            />
        </template>
        <IconButton
            v-if="takesLinks(accept)"
            tone="create"
            :icon="Link"
            :label="t('files.addLink')"
            @click="linking = true"
        />
        <span v-if="takesContents(accept)" class="text-xs text-base-content/65">{{
            t('files.drop', {}, many ? 2 : 1)
        }}</span>
        <FilePicker
            :is-open="picking"
            :accept="accept"
            :excluded="excluded"
            @choose="pick"
            @close="picking = false"
        />
        <AddLinkDialog
            :is-open="linking"
            :accept="accept"
            @added="addLink"
            @close="linking = false"
        />
    </div>
</template>
