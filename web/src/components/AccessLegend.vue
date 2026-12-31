<script setup lang="ts">
import { t } from '@/i18n/text'
import SeaMark from './SeaMark.vue'

const ACCESSES = ['closed', 'roles', 'public'] as const
</script>

<template>
    <ul
        class="flex shrink-0 flex-wrap items-center gap-x-4 gap-y-1 px-1 text-base-content/80"
        :aria-label="t('access.legend')"
    >
        <li v-for="access in ACCESSES" :key="access" class="flex">
            <SeaMark :access="access" named />
        </li>
    </ul>
</template>
