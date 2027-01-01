<script setup lang="ts">
import { computed } from 'vue'
import type { Schema } from '@/api/schema'
import { accessOfFunction } from '@/components/access'
import ListRow from '@/components/ListRow.vue'
import SeaMark from '@/components/SeaMark.vue'
import { t } from '@/i18n/text'
import { callerOf, callerText } from './functionAccess'

const props = defineProps<{ functions: Schema['functions']; query: string; selected: string }>()
defineEmits<{ select: [name: string] }>()

const rows = computed(() => {
    const wanted = props.query.trim().toLowerCase()
    return Object.entries(props.functions)
        .filter(([name, found]) =>
            [name, found.description ?? ''].some((text) => text.toLowerCase().includes(wanted))
        )
        .sort(([a], [b]) => a.localeCompare(b))
})
</script>

<template>
    <p v-if="rows.length === 0" class="text-sm">{{ t('channels.noMatch') }}</p>
    <ListRow
        v-for="[name, found] in rows"
        :key="name"
        :label="name"
        ident
        :selected="name === selected"
        @select="$emit('select', name)"
    >
        <template #badges>
            <SeaMark :access="accessOfFunction(found)" />
        </template>
        <span v-if="found.description" class="line-clamp-2 text-sm wrap-anywhere">{{
            found.description
        }}</span>
        <span class="flex flex-wrap items-center gap-x-3 text-xs text-base-content/65">
            {{ callerText(callerOf(found)) }}
            <span v-if="found.missing" class="badge badge-sm badge-warning">{{
                t('channels.missing')
            }}</span>
        </span>
    </ListRow>
</template>
