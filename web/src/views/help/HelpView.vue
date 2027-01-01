<script setup lang="ts">
import { computed, onMounted, ref, useTemplateRef } from 'vue'
import { useRoute } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import ChunkLoad from '@/components/ChunkLoad.vue'
import ChapterContent from '@/help/ChapterContent.vue'
import { useHelpChapters } from '@/help/useHelpChapters'
import { t } from '@/i18n/text'
import HelpContents from './HelpContents.vue'

const route = useRoute()
const { chapters, failed, load } = useHelpChapters()
const query = ref('')
const contents = useTemplateRef<HTMLElement>('contents')
const backToContents = () => {
    contents.value?.scrollIntoView?.({ block: 'start' })
    contents.value?.querySelector('input')?.focus({ preventScroll: true })
}

const asked = computed(() => (typeof route.params.chapter === 'string' ? route.params.chapter : ''))
// Without one in the address, the first.
const chapter = computed(() =>
    asked.value ? chapters.value?.find(({ id }) => id === asked.value) : chapters.value?.[0]
)
const place = computed(() => ({
    chapter: chapter.value?.id ?? '',
    section: route.hash.slice(1) || null
}))

onMounted(load)
</script>

<template>
    <div class="mx-auto w-full max-w-5xl px-3 py-4 sm:px-6 sm:py-6">
        <ChunkLoad v-if="!chapters" :failed="failed" :message="t('help.failed')" @retry="load" />
        <div v-else class="flex flex-col gap-6 lg:flex-row lg:items-start">
            <div ref="contents" class="lg:contents">
                <HelpContents
                    v-model:query="query"
                    class="lg:sticky lg:top-6 lg:max-h-[calc(100dvh-6.5rem)] lg:w-64 lg:shrink-0 lg:overflow-y-auto"
                    :chapters="chapters"
                    :current="place.chapter"
                />
            </div>
            <div v-if="chapter" class="min-w-0 flex-1 lg:max-w-2xl">
                <ChapterContent :chapter="chapter" :place="place" titled />
                <button type="button" class="btn btn-ghost mt-4 lg:hidden" @click="backToContents">
                    {{ t('help.contents') }}
                </button>
            </div>
            <EmptyState
                v-else
                class="flex-1"
                :title="t('help.missingTitle')"
                :message="t('help.missingMessage')"
            />
        </div>
    </div>
</template>
