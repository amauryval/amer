<script setup lang="ts">
import { computed } from 'vue'
import { Search } from '@lucide/vue'
import { searchChapters } from '@/help/search'
import type { Chapter } from '@/help/types'
import { t } from '@/i18n/text'

// The table of contents, replaced by what a search finds.
const props = defineProps<{ chapters: readonly Chapter[]; current: string }>()
const query = defineModel<string>('query', { required: true })

const searching = computed(() => query.value.trim() !== '')
const hits = computed(() => searchChapters(props.chapters, query.value))

const to = (chapter: string, section?: string) => ({
    name: 'help',
    params: { chapter },
    hash: section ? `#${section}` : ''
})

const LINK =
    'flex min-h-9 flex-col justify-center rounded-field px-2 hover:bg-base-content/8 pointer-coarse:min-h-11'
</script>

<template>
    <div class="flex min-w-0 flex-col gap-2">
        <label class="input input-sm w-full shrink-0">
            <Search class="h-4 w-4 opacity-50" aria-hidden="true" />
            <input
                v-model="query"
                type="search"
                :placeholder="t('help.search')"
                :aria-label="t('help.search')"
            />
        </label>
        <nav v-if="searching" :aria-label="t('help.results')">
            <p v-if="hits.length === 0" class="text-sm text-base-content/65" role="status">
                {{ t('help.none') }}
            </p>
            <ul v-else class="flex flex-col">
                <li v-for="hit in hits" :key="`${hit.chapter.id}/${hit.section.id}`">
                    <RouterLink :class="LINK" :to="to(hit.chapter.id, hit.section.id)">
                        <span class="text-sm">{{ hit.section.title }}</span>
                        <span class="text-xs text-base-content/65">{{ hit.chapter.title }}</span>
                    </RouterLink>
                </li>
            </ul>
        </nav>
        <nav v-else :aria-label="t('help.contents')">
            <ul class="flex flex-col text-sm">
                <li v-for="chapter in chapters" :key="chapter.id">
                    <RouterLink
                        :class="[LINK, { 'font-semibold': chapter.id === current }]"
                        :to="to(chapter.id)"
                        :aria-current="chapter.id === current ? 'page' : undefined"
                        >{{ chapter.title }}</RouterLink
                    >
                    <ul v-if="chapter.id === current" class="ml-3 border-l border-(--rule) pl-1">
                        <li v-for="section in chapter.sections" :key="section.id">
                            <RouterLink :class="LINK" :to="to(chapter.id, section.id)">{{
                                section.title
                            }}</RouterLink>
                        </li>
                    </ul>
                </li>
            </ul>
        </nav>
    </div>
</template>
