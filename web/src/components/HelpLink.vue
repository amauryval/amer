<script setup lang="ts">
import { CircleQuestionMark } from '@lucide/vue'
import type { HelpTopic } from '@/help/topic'
import { HELP_PANEL_ID, useHelpPanel } from '@/help/useHelpPanel'
import { t } from '@/i18n/text'
import IconButton from './IconButton.vue'

// Beside a title: the documentation at the paragraph about it. `label` is that title.
const props = defineProps<{ topic: HelpTopic; label: string; named?: boolean }>()

const { isOpen, open } = useHelpPanel()

const show = (event: MouseEvent) => {
    const [chapter = '', section = null] = props.topic.split('/')
    open(chapter, section, event.currentTarget)
}
</script>

<template>
    <IconButton
        tone="plain"
        :named="named"
        class="shrink-0"
        :icon="CircleQuestionMark"
        :label="t('help.about', { title: label })"
        :aria-controls="isOpen ? HELP_PANEL_ID : undefined"
        @click="show"
    />
</template>
