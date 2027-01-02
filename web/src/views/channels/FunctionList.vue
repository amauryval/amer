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

const groups = computed(() => {
    const wanted = props.query.trim().toLowerCase()
    const rows = Object.entries(props.functions).filter(([name, found]) =>
        [name, found.description ?? '', found.path ?? ''].some((text) =>
            text.toLowerCase().includes(wanted)
        )
    )
    const http = rows
        .filter(([name, found]) => found.path && !found.path.endsWith(`/api/rpc/${name}`))
        .sort(
            ([a, first], [b, second]) =>
                (first.path ?? '').localeCompare(second.path ?? '') || a.localeCompare(b)
        )
    const rpc = rows
        .filter(([name, found]) => found.path?.endsWith(`/api/rpc/${name}`))
        .sort(([a], [b]) => a.localeCompare(b))
    const other = rows.filter(([, found]) => !found.path).sort(([a], [b]) => a.localeCompare(b))
    const groups = [
        { title: 'channels.httpRoutes', rows: http },
        { title: 'channels.rpcCalls', rows: rpc },
        { title: 'channels.otherFunctions', rows: other }
    ] as const
    return groups.filter((group) => group.rows.length > 0)
})
</script>

<template>
    <p v-if="groups.length === 0" class="text-sm">{{ t('channels.noMatch') }}</p>
    <template v-for="group in groups" :key="group.title">
        <h3 class="px-2 py-1 text-xs font-medium text-base-content/65">{{ t(group.title) }}</h3>
        <ListRow
            v-for="[name, found] in group.rows"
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
            <code v-if="found.path" class="block text-xs wrap-anywhere">
                {{ found.method }} {{ found.path }}
            </code>
        </ListRow>
    </template>
</template>
