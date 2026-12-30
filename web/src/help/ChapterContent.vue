<script setup lang="ts">
import { nextTick, onMounted, useTemplateRef, watch } from 'vue'
import HelpBlock from './HelpBlock.vue'
import type { Chapter } from './types'
import type { HelpPlace } from './useHelpPanel'

// A chapter, its paragraph asked marked and brought into view. On its page, `titled` shows the
// title of the chapter and gives each paragraph its address.
const props = defineProps<{ chapter: Chapter; place: HelpPlace; titled?: boolean }>()

const root = useTemplateRef<HTMLElement>('root')

const reveal = async () => {
    await nextTick()
    const sections = [...(root.value?.querySelectorAll<HTMLElement>('[data-section]') ?? [])]
    const marked = sections.find((one) => one.dataset.section === props.place.section)
    ;(marked ?? root.value)?.scrollIntoView?.({ block: 'start' })
}

watch(() => [props.chapter.id, props.place], reveal)

// Arriving on a chapter alone leaves the page where it is.
onMounted(() => {
    if (props.place.section) void reveal()
})
</script>

<template>
    <article ref="root" class="flex min-w-0 scroll-mt-4 flex-col gap-5 text-sm wrap-break-word">
        <h2 v-if="titled" class="text-xl font-semibold tracking-tight">{{ chapter.title }}</h2>
        <section
            v-for="section in chapter.sections"
            :key="section.id"
            :data-section="section.id"
            class="flex scroll-mt-4 flex-col gap-2 border-l-2 pl-3"
            :class="
                section.id === place.section
                    ? 'border-mark bg-base-content/5 py-2 pr-2'
                    : 'border-transparent'
            "
            :aria-current="section.id === place.section ? 'true' : undefined"
        >
            <h3 class="text-base font-semibold">
                <RouterLink
                    v-if="titled"
                    class="hover:underline"
                    :to="{
                        name: 'help',
                        params: { chapter: chapter.id },
                        hash: `#${section.id}`
                    }"
                    >{{ section.title }}</RouterLink
                >
                <template v-else>{{ section.title }}</template>
            </h3>
            <HelpBlock v-for="(block, position) in section.blocks" :key="position" :block="block" />
        </section>
    </article>
</template>
