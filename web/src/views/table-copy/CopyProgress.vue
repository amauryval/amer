<script setup lang="ts">
import { computed } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import { ArrowRight, Clock, Layers, RotateCcw } from '@lucide/vue'
import type { Run } from '@/api/jobs'
import { TABLE_JOB } from '@/api/tableCopy'
import AlertMessage from '@/components/AlertMessage.vue'
import IconButton from '@/components/IconButton.vue'
import IconLink from '@/components/IconLink.vue'
import LoadingSpinner from '@/components/LoadingSpinner.vue'
import { countText, errorText, t } from '@/i18n/text'
import JobProgress from '@/views/jobs/JobProgress.vue'
import JobStop from '@/views/jobs/JobStop.vue'
import { useJobControl } from '@/views/jobs/useJobControl'
import { listRoute } from '@/views/records/recordRoutes'

// The copy under way or ended. Without a table, it is one this page did not ask.
const props = defineProps<{
    run: Run | null
    table: string | null
    // Back to the choice of the layer, when the file has others.
    another?: RouteLocationRaw
}>()
const emit = defineEmits<{ asked: []; restart: [] }>()

const { busy, failure, stop } = useJobControl(() => emit('asked'))

const ENDS = {
    failed: 'tableCopy.failed',
    canceled: 'tableCopy.canceled',
    interrupted: 'tableCopy.interrupted'
} as const

const ended = computed(() => {
    const state = props.run?.state
    return state && state !== 'running' && state !== 'done' ? ENDS[state] : null
})
</script>

<template>
    <section class="panel flex flex-col gap-3 rounded-box p-3 sm:p-4">
        <template v-if="!run">
            <LoadingSpinner :message="t('tableCopy.asked')" />
        </template>
        <template v-else-if="run.state === 'running'">
            <div class="flex items-center gap-3">
                <h3 class="min-w-0 flex-1 text-base font-semibold">{{ t('tableCopy.running') }}</h3>
                <JobStop
                    :name="TABLE_JOB"
                    :canceling="run.canceling"
                    :busy="busy"
                    @stop="stop(TABLE_JOB)"
                />
            </div>
            <p v-if="table" class="text-sm">
                {{ t('tableCopy.into') }} <span class="ident wrap-anywhere">{{ table }}</span>
            </p>
            <p v-else class="text-sm">{{ t('tableCopy.other') }}</p>
            <JobProgress :name="TABLE_JOB" :run="run" />
            <p class="text-sm text-base-content/65">{{ t('tableCopy.mayLeave') }}</p>
        </template>
        <template v-else-if="run.state === 'done'">
            <h3 class="text-base font-semibold">{{ t('tableCopy.doneTitle') }}</h3>
            <p v-if="table" class="ident wrap-anywhere">{{ table }}</p>
            <div class="text-sm" role="status">
                <p>{{ countText('tableCopy.made', run.done) }}</p>
                <p>{{ countText('tableCopy.leftOut', run.total - run.done) }}</p>
            </div>
            <p class="text-sm">{{ t('tableCopy.nobody') }}</p>
        </template>
        <template v-else-if="ended">
            <AlertMessage type="error" :message="t(ended)" />
            <pre
                v-if="run.error"
                class="ident rounded-md bg-base-200 p-2 text-xs whitespace-pre-wrap wrap-anywhere"
                >{{ run.error }}</pre
            >
        </template>
        <AlertMessage
            v-if="failure"
            type="error"
            :message="errorText(failure.code, failure.params)"
        />
        <div class="flex flex-wrap items-center justify-end gap-2">
            <IconLink
                tone="plain"
                named
                :icon="Clock"
                :label="t('tableCopy.seeJobs')"
                :to="{ name: 'jobs' }"
            />
            <IconButton
                v-if="run?.state !== 'running'"
                tone="plain"
                named
                :icon="RotateCcw"
                :label="t('tableCopy.again')"
                @click="emit('restart')"
            />
            <IconLink
                v-if="run?.state === 'done' && another"
                tone="plain"
                named
                :icon="Layers"
                :label="t('tableCopy.layers.another')"
                :to="another"
            />
            <IconLink
                v-if="run?.state === 'done' && table"
                tone="main"
                named
                :icon="ArrowRight"
                :label="t('tableCopy.open')"
                :to="listRoute(table, {})"
            />
        </div>
    </section>
</template>
