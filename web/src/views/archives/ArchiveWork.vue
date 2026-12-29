<script setup lang="ts">
import type { Run } from '@/api/jobs'
import AlertMessage from '@/components/AlertMessage.vue'
import { errorText } from '@/i18n/text'
import JobProgress from '@/views/jobs/JobProgress.vue'
import JobStop from '@/views/jobs/JobStop.vue'
import { jobTitle } from '@/views/jobs/jobTexts'
import { useJobControl } from '@/views/jobs/useJobControl'

defineProps<{ name: string; run: Run }>()
const emit = defineEmits<{ asked: [] }>()

const { busy, failure, stop } = useJobControl(() => emit('asked'))
</script>

<template>
    <section class="glass-panel flex flex-col gap-3 rounded-lg border p-4">
        <div class="flex items-center gap-3">
            <h2 class="min-w-0 flex-1 font-semibold">{{ jobTitle(name) }}</h2>
            <JobStop :name="name" :canceling="run.canceling" :busy="busy" @stop="stop(name)" />
        </div>
        <AlertMessage
            v-if="failure"
            type="error"
            :message="errorText(failure.code, failure.params)"
        />
        <JobProgress :name="name" :run="run" />
    </section>
</template>
