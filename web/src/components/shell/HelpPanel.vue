<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, useTemplateRef, watch } from 'vue'
import { useRoute } from 'vue-router'
import { BookOpen, X } from '@lucide/vue'
import { useDialogFocus } from '@/components/composables/useDialogFocus'
import ChunkLoad from '@/components/ChunkLoad.vue'
import IconButton from '@/components/IconButton.vue'
import IconLink from '@/components/IconLink.vue'
import ChapterContent from '@/help/ChapterContent.vue'
import { useHelpChapters } from '@/help/useHelpChapters'
import { HELP_PANEL_ID, pageChapter, useHelpPanel } from '@/help/useHelpPanel'
import { t } from '@/i18n/text'

// The documentation beside the page, or over it when the screen cannot hold both.
const props = defineProps<{ over: boolean }>()

const route = useRoute()
const { isOpen, place, asked, show, close, dismiss } = useHelpPanel()
const { chapters, failed, load } = useHelpChapters()

const chapter = computed(() => chapters.value?.find(({ id }) => id === place.value.chapter))

watch(() => pageChapter(route), show)

const panel = useTemplateRef<HTMLElement>('panel')
const body = useTemplateRef<HTMLElement>('body')
useDialogFocus(panel, () => isOpen.value && props.over)

watch(asked, async () => {
    void load()
    await nextTick()
    body.value?.focus({ preventScroll: true })
})

// Whoever takes Escape for itself stops it or prevents its default.
const closeOnEscape = (event: KeyboardEvent) => {
    if (event.key !== 'Escape' || !isOpen.value || event.defaultPrevented) return
    event.preventDefault()
    void close()
}

onMounted(() => window.addEventListener('keydown', closeOnEscape))
onBeforeUnmount(() => {
    window.removeEventListener('keydown', closeOnEscape)
    // It does not open by itself at the next sign-in.
    dismiss()
})
</script>

<template>
    <div
        v-if="isOpen && over"
        data-testid="help-backdrop"
        class="fixed inset-0 z-40 bg-black/40"
        @click="close"
    />
    <aside
        v-if="isOpen"
        :id="HELP_PANEL_ID"
        ref="panel"
        :role="over ? 'dialog' : undefined"
        :aria-modal="over ? 'true' : undefined"
        :aria-label="t('help.title')"
        tabindex="-1"
        class="fixed inset-y-0 right-0 z-50 flex w-full flex-col border-l border-(--rule) bg-base-100 sm:w-96 xl:static xl:z-auto xl:shrink-0"
    >
        <div class="flex h-14 shrink-0 items-center gap-1 border-b border-(--rule) px-3">
            <h2 class="min-w-0 flex-1 truncate text-base font-semibold">
                {{ chapter?.title ?? t('help.title') }}
            </h2>
            <IconLink
                tone="plain"
                :icon="BookOpen"
                :label="t('help.toPage')"
                :to="{
                    name: 'help',
                    params: { chapter: place.chapter },
                    hash: place.section ? `#${place.section}` : ''
                }"
                @click="dismiss"
            />
            <IconButton
                tone="plain"
                data-dialog-close
                :icon="X"
                :label="t('help.close')"
                @click="close"
            />
        </div>
        <!-- relative: it holds the hidden texts of its notes, which would make the whole page scroll. -->
        <div
            ref="body"
            data-dialog-first
            tabindex="0"
            class="relative min-h-0 flex-1 overflow-y-auto overscroll-contain p-4"
        >
            <ChapterContent v-if="chapter" :chapter="chapter" :place="place" />
            <ChunkLoad v-else :failed="failed" :message="t('help.failed')" @retry="load" />
        </div>
    </aside>
</template>
