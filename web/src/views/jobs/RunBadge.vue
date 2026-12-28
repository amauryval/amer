<script setup lang="ts">
import type { RunState } from '@/api/jobs'
import { t } from '@/i18n/text'
import { RUN_STATES } from './jobTexts'

defineProps<{ state: RunState }>()
</script>

<template>
    <span class="badge badge-sm badge-soft shrink-0" :class="RUN_STATES[state].tone">{{
        t(RUN_STATES[state].key)
    }}</span>
</template>
