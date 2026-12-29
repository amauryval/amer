<script setup lang="ts">
import { computed } from 'vue'
import { t } from '@/i18n/text'
import type { Access } from './access'

const props = defineProps<{ access: Access; named?: boolean; large?: boolean }>()

const TONES: Record<Access, string> = {
    closed: 'text-error',
    roles: 'text-info',
    public: 'text-success'
}

const word = computed(() => t(`access.${props.access}`))
const hint = computed(() => t(`access.${props.access}Hint`))
</script>

<template>
    <span
        class="inline-flex shrink-0 items-center"
        :class="large ? 'gap-3' : 'gap-1.5'"
        :title="hint"
    >
        <svg
            viewBox="0 0 12 12"
            class="shrink-0"
            :class="[TONES[access], large ? 'h-9 w-9' : 'h-3 w-3']"
            aria-hidden="true"
        >
            <path
                v-if="access === 'closed'"
                d="M2 2h8v8H2Z"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
            />
            <path v-else-if="access === 'roles'" d="M6 0 12 6 6 12 0 6Z" fill="currentColor" />
            <path v-else d="M6 1 11.5 11H.5Z" fill="currentColor" />
        </svg>
        <span :class="named ? (large ? 'text-xl font-semibold' : 'text-xs') : 'sr-only'">{{
            word
        }}</span>
    </span>
</template>
