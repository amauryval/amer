<script setup lang="ts">
import { Check } from '@lucide/vue'
import { t } from '@/i18n/text'
import FileCell from './FileCell.vue'
import type { Cell } from './recordCells'

defineProps<{ cell: Cell }>()

const SHOWN_NAMES = 2
</script>

<template>
    <template v-if="cell.kind === 'empty'">
        <span class="text-base-content/35" aria-hidden="true">{{ t('value.none') }}</span>
        <span class="sr-only">{{ t('records.emptyValue') }}</span>
    </template>
    <span
        v-else-if="cell.kind === 'boolean'"
        class="inline-flex items-center gap-1"
        :class="{ 'text-base-content/55': !cell.value }"
    >
        <Check v-if="cell.value" class="h-3.5 w-3.5" aria-hidden="true" />
        {{ t(cell.value ? 'value.yes' : 'value.no') }}
    </span>
    <span
        v-else-if="cell.kind === 'number' || cell.kind === 'date'"
        class="block truncate tabular-nums"
        :title="cell.text"
        >{{ cell.text }}</span
    >
    <span
        v-else-if="cell.kind === 'choice'"
        class="badge max-w-full badge-sm border-(--rule) bg-base-content/6"
        :title="cell.text"
        ><span class="truncate">{{ cell.text }}</span></span
    >
    <span
        v-else-if="cell.kind === 'json'"
        class="block truncate ident text-base-content/75"
        :title="cell.text"
        >{{ cell.text }}</span
    >
    <span v-else-if="cell.kind === 'text'" class="block truncate" :title="cell.text">{{
        cell.text
    }}</span>
    <span
        v-else-if="cell.kind === 'relation'"
        class="flex items-center gap-1"
        :title="cell.names.join(', ')"
    >
        <span
            v-for="(name, position) in cell.names.slice(0, SHOWN_NAMES)"
            :key="position"
            class="min-w-0 truncate rounded-selector border border-(--rule) px-1.5 text-[0.8125rem] leading-5"
            >{{ name }}</span
        >
        <span
            v-if="cell.names.length > SHOWN_NAMES"
            class="text-xs text-base-content/65 tabular-nums"
            >{{ t('records.more', { count: cell.names.length - SHOWN_NAMES }) }}</span
        >
    </span>
    <FileCell v-else-if="cell.kind === 'files'" :files="cell.files" />
</template>
