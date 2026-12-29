<script setup lang="ts">
import { computed } from 'vue'
import { Copy, Plus } from '@lucide/vue'
import { apiAddress, MAIN_API, wholeUrl, type Api } from '@/api/apis'
import { useCopy } from '@/components/composables/useCopy'
import IconButton from '@/components/IconButton.vue'
import ListRow from '@/components/ListRow.vue'
import { countText, t } from '@/i18n/text'
import { apiLabel, lastUseText } from './apiTexts'

// `served` counts the tables of the main API.
const props = defineProps<{
    apis: Api[]
    served: number
    query: string
    api: string
    // A new API is being typed: its form holds the main action.
    creating: boolean
}>()
defineEmits<{ select: [api: string]; create: [] }>()
const copy = useCopy()

const rows = computed(() => {
    const wanted = props.query.trim().toLowerCase()
    return props.apis
        .filter(({ name }) => apiLabel(name).toLowerCase().includes(wanted))
        .map((api) => ({ ...api, tableCount: api.tables?.length ?? props.served }))
})
</script>

<template>
    <IconButton
        :tone="api === '' && !creating ? 'main' : 'plain'"
        named
        class="shrink-0"
        :class="{ 'border border-(--edge)': api !== '' || creating }"
        :icon="Plus"
        :label="t('apis.create')"
        @click="$emit('create')"
    />
    <p v-if="rows.length === 0" class="text-sm">{{ t('apis.noMatch') }}</p>
    <div
        v-for="row in rows"
        :key="row.name"
        class="panel flex shrink-0 items-center gap-1 rounded-box pr-1"
    >
        <ListRow
            class="min-w-0 flex-1"
            :ident="row.name !== MAIN_API"
            :label="apiLabel(row.name)"
            :selected="row.name === api"
            @select="$emit('select', row.name)"
        >
            <template #badges>
                <span class="badge badge-sm badge-info ident">{{ row.current }}</span>
            </template>
            <span class="ident text-xs break-all">{{ apiAddress(row.name, row.current) }}</span>
            <span class="flex flex-wrap gap-x-3 text-xs text-base-content/65">
                <span>{{ countText('apis.tableCount', row.tableCount) }}</span>
                <span v-if="row.versions.length > 0">{{
                    countText('apis.formerCount', row.versions.length)
                }}</span>
                <span>{{ lastUseText({ last_used_at: row.current_used_at }) }}</span>
            </span>
        </ListRow>
        <IconButton
            tone="plain"
            :icon="Copy"
            :label="t('apis.copyAddress', { name: apiLabel(row.name) })"
            @click="copy(wholeUrl(apiAddress(row.name, row.current)))"
        />
    </div>
</template>
