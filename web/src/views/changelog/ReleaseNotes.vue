<script setup lang="ts">
import { CircleCheck } from '@lucide/vue'
import { computed, useId } from 'vue'
import type { Release } from '@/changelog/types'
import InlineText from '@/help/InlineText.vue'
import { t } from '@/i18n/text'

const props = defineProps<{ release: Release; installed: boolean }>()

const titleId = useId()

const groups = computed(() =>
    (['added', 'changed', 'fixed'] as const)
        .map((kind) => ({ kind, lines: props.release[kind] }))
        .filter(({ lines }) => lines.length > 0)
)
</script>

<template>
    <section :aria-labelledby="titleId" class="flex flex-col gap-3">
        <header class="flex flex-wrap items-center gap-x-3 gap-y-1 border-b border-(--rule) pb-2">
            <h2 :id="titleId" class="text-xl font-semibold tracking-tight">
                {{
                    release.version
                        ? t('changelog.release', { version: release.version })
                        : t('changelog.upcoming')
                }}
            </h2>
            <time v-if="release.date" :datetime="release.date" class="text-base-content/70">{{
                release.date
            }}</time>
            <span v-if="installed" class="badge gap-1 badge-outline badge-sm">
                <CircleCheck class="h-3 w-3" aria-hidden="true" />
                {{ t('changelog.installed') }}
            </span>
        </header>
        <div v-for="group in groups" :key="group.kind" class="flex flex-col gap-1">
            <h3 class="text-base font-semibold">{{ t(`changelog.${group.kind}`) }}</h3>
            <ul class="list-disc space-y-1 pl-5">
                <li v-for="line in group.lines" :key="line">
                    <InlineText :text="line" />
                </li>
            </ul>
        </div>
        <p v-if="groups.length === 0">{{ t('changelog.nothing') }}</p>
    </section>
</template>
