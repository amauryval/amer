<script setup lang="ts">
import { computed } from 'vue'
import type { Run } from '@/api/jobs'
import { formatNumber, formatSize } from '@/i18n/formats'
import { t } from '@/i18n/text'
import { isArchiveWork, stepText } from './jobTexts'

const props = defineProps<{ name: string; run: Run }>()
const progress = computed(() => {
    const { done, total } = props.run
    const amount = isArchiveWork(props.name) ? formatSize : formatNumber
    if (total > 0) return t('jobs.progress', { done: amount(done), total: amount(total) })
    return done > 0 ? amount(done) : ''
})
</script>

<template>
    <div
        v-if="run.summary || run.step || progress || run.error"
        class="flex flex-col gap-1 text-sm"
    >
        <p v-if="run.summary" class="whitespace-pre-wrap wrap-anywhere">{{ run.summary }}</p>
        <p v-if="run.step" class="wrap-anywhere">
            {{ t('jobs.lastStep', { step: stepText(name, run.step) }) }}
        </p>
        <p v-if="progress" class="text-xs text-base-content/65">
            {{ t('jobs.lastProgress', { progress }) }}
        </p>
        <pre
            v-if="run.error"
            class="ident rounded-md bg-base-200 p-2 text-xs whitespace-pre-wrap wrap-anywhere"
            >{{ run.error }}</pre
        >
    </div>
</template>
