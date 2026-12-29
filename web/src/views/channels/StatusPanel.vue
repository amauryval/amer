<script setup lang="ts">
import type { Access } from '@/components/access'
import SeaMark from '@/components/SeaMark.vue'
import { t } from '@/i18n/text'

// The answer a page of exposure opens on: the mark, and the words that go with it.
defineProps<{ access: Access }>()
</script>

<template>
    <section
        class="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 rounded-box bg-base-200 p-4"
        :aria-label="t('channels.status')"
    >
        <div class="flex min-w-0 grow basis-64 flex-col items-start gap-2">
            <SeaMark :access="access" named large />
            <slot />
        </div>
        <slot name="aside" />
    </section>
</template>
