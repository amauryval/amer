<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowLeftRight, Plus } from '@lucide/vue'
import type { AmerFile } from '@/api/files'
import { takesContents } from '@/components/fileKinds'
import IconButton from '@/components/IconButton.vue'
import { t } from '@/i18n/text'
import AddLinkDialog from './AddLinkDialog.vue'
import FileDialog from './FileDialog.vue'
import { useChoosable } from './useChoosable'

const props = defineProps<{
    accept: string[] | undefined
    many: boolean
    excluded: string[]
    // The name of the file replaced; without it, a file is added.
    replaced?: string
}>()
const emit = defineEmits<{ choose: [file: AmerFile]; send: [files: File[]] }>()

const adding = ref(false)
const linking = ref(false)
const { choosable } = useChoosable(
    () => props.accept,
    () => props.excluded
)

// With links alone to type, the window would hold one button: it is skipped.
const linkOnly = computed(() => !takesContents(props.accept) && !choosable.value)

const title = computed(() =>
    props.replaced === undefined
        ? t('files.add', {}, props.many ? 2 : 1)
        : t('files.replace', { name: props.replaced })
)
const label = computed(() =>
    props.replaced === undefined && linkOnly.value ? t('files.addLink') : title.value
)

const start = () => {
    if (linkOnly.value) linking.value = true
    else adding.value = true
}

const send = (files: File[]) => {
    adding.value = false
    emit('send', files)
}

const link = () => {
    adding.value = false
    linking.value = true
}

const pick = (file: AmerFile) => {
    emit('choose', file)
    if (!props.many) adding.value = false
}

const addLink = (file: AmerFile) => {
    emit('choose', file)
    linking.value = false
}
</script>

<template>
    <IconButton
        tone="plain"
        :named="replaced === undefined"
        :class="{ 'border border-(--edge)': replaced === undefined }"
        :icon="replaced === undefined ? Plus : ArrowLeftRight"
        :label="label"
        @click="start"
    />
    <FileDialog
        :is-open="adding"
        :title="title"
        :accept="accept"
        :many="many"
        :excluded="excluded"
        :choosable="choosable"
        @choose="pick"
        @send="send"
        @link="link"
        @close="adding = false"
    />
    <AddLinkDialog :is-open="linking" :accept="accept" @added="addLink" @close="linking = false" />
</template>
