<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useSchema } from '@/components/composables/useSchema'
import { useUnsavedGuard } from '@/components/composables/useUnsavedGuard'
import CreateTableLink from '@/components/CreateTableLink.vue'
import SchemaFrame from '@/components/SchemaFrame.vue'
import TableList from '@/components/TableList.vue'
import { t } from '@/i18n/text'
import TableActions from '@/views/tables/TableActions.vue'
import TableChannel from './TableChannel.vue'
import { useTableChannelChange } from './useChannelChanges'
import { useTableChannel } from './useChannelDrafts'

const route = useRoute()
const router = useRouter()
const { schema, errorCode, read } = useSchema()
const state = useTableChannel(() => schema.value)

const query = ref('')
const selected = computed(() => {
    const { table } = route.params
    return typeof table === 'string' ? table : ''
})

const reopen = () => state.open(selected.value)

useUnsavedGuard(state.dirty)

watch(selected, reopen)
watch(schema, (now, before) => {
    if (now && !before) reopen()
})

const readAgain = async () => {
    await read()
    reopen()
}

const show = async (name: string) => state.open(name)

const change = useTableChannelChange({ state, read, reopen, show })

// The menu of the head renamed or dropped the table opened: its draft is left.
const renamed = async (_from: string, to: string) => {
    state.open(to)
    await router.replace({ name: 'channel-table', params: { table: to } })
}

const dropped = async () => {
    state.open('')
    await router.replace({ name: 'channel-tables' })
}

const close = () => router.push({ name: 'channel-tables' })

const select = (name: string) => router.push({ name: 'channel-table', params: { table: name } })
</script>

<template>
    <SchemaFrame
        v-model:query="query"
        :data="schema"
        :error-code="errorCode"
        :has-selection="selected !== ''"
        :search-placeholder="t('tables.search')"
        :empty-detail-message="t('tables.selectOne')"
        @close="close"
        @retry="readAgain"
    >
        <template #create>
            <CreateTableLink />
        </template>
        <template #list="{ data }">
            <TableList
                :schema="data"
                :query="query"
                :selected="selected"
                :empty-message="t('tables.emptyMessage')"
                @select="select"
            />
        </template>
        <template #detail="{ data }">
            <TableChannel
                :schema="data"
                :state="state"
                :change="change"
                @undo="reopen"
                @read-again="readAgain"
            />
        </template>
    </SchemaFrame>
    <TableActions
        :schema="schema"
        :read="read"
        :unsaved="state.dirty.value ? (state.draft.value?.name ?? '') : ''"
        @renamed="renamed"
        @dropped="dropped"
    />
</template>
