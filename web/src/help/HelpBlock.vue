<script setup lang="ts">
import { Info } from '@lucide/vue'
import { t } from '@/i18n/text'
import InlineText from './InlineText.vue'
import type { Block } from './types'

defineProps<{ block: Block }>()
</script>

<template>
    <p v-if="typeof block === 'string'"><InlineText :text="block" /></p>
    <ol v-else-if="'steps' in block" class="flex list-decimal flex-col gap-1 pl-5">
        <li v-for="step in block.steps" :key="step"><InlineText :text="step" /></li>
    </ol>
    <ul v-else-if="'list' in block" class="flex list-disc flex-col gap-1 pl-5">
        <li v-for="item in block.list" :key="item"><InlineText :text="item" /></li>
    </ul>
    <div v-else class="flex gap-2 rounded-field border border-(--rule) bg-base-200 p-3">
        <Info class="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
        <p class="min-w-0">
            <span class="sr-only">{{ t('help.note') }}</span>
            <InlineText :text="block.note" />
        </p>
    </div>
</template>
