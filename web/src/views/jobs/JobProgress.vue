<script setup lang="ts">
import { computed } from 'vue'
import type { Run } from '@/api/jobs'
import { formatNumber, formatSize } from '@/i18n/formats'
import { t } from '@/i18n/text'
import { isArchiveWork, jobTitle, stepText } from './jobTexts'

const props = defineProps<{ name: string; run: Run }>()

const amount = computed(() => (isArchiveWork(props.name) ? formatSize : formatNumber))
</script>

<template>
    <div class="flex flex-col gap-1 text-sm">
        <p v-if="run.step" class="wrap-anywhere">{{ stepText(name, run.step) }}</p>
        <template v-if="run.total > 0">
            <progress
                class="progress progress-primary w-full"
                :value="run.done"
                :max="run.total"
                :aria-label="t('jobs.progressOf', { name: jobTitle(name) })"
            />
            <p>
                {{
                    t('jobs.progress', {
                        done: amount(run.done),
                        total: amount(run.total)
                    })
                }}
            </p>
        </template>
        <p v-else-if="run.done > 0">{{ amount(run.done) }}</p>
    </div>
</template>
