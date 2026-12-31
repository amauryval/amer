<script setup lang="ts">
import { computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useSchema } from '@/components/composables/useSchema'
import { useUnsavedGuard } from '@/components/composables/useUnsavedGuard'
import { t } from '@/i18n/text'
import TableActions from '@/views/tables/TableActions.vue'
import TablesFrame from '@/views/tables/TablesFrame.vue'
import TableChannel from './TableChannel.vue'
import { useTableChannelChange } from './useChannelChanges'
import { useTableChannel } from './useChannelDrafts'

const route = useRoute()
const router = useRouter()
const { schema, errorCode, read } = useSchema()
const state = useTableChannel(() => schema.value)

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

// Another table renamed or dropped changes the schema: only a draft with nothing typed is read again.
const reopenClean = () => {
    if (!state.dirty.value) reopen()
}

// A menu renamed or dropped a table. The one opened is followed, its draft left.
const renamed = async (from: string, to: string) => {
    if (from !== selected.value) return reopenClean()
    state.open(to)
    await router.replace({ name: 'channel-table', params: { table: to } })
}

const dropped = async (name: string) => {
    if (name !== selected.value) return reopenClean()
    state.open('')
    await router.replace({ name: 'channel-tables' })
}

const close = () => router.push({ name: 'channel-tables' })

const select = (name: string) => router.push({ name: 'channel-table', params: { table: name } })
</script>

<template>
    <TablesFrame
        :schema="schema"
        :error-code="errorCode"
        :selected="selected"
        :has-selection="selected !== ''"
        :empty-message="t('tables.emptyMessage')"
        :empty-detail-message="t('tables.selectOne')"
        @select="select"
        @close="close"
        @retry="readAgain"
    >
        <template #detail="{ data }">
            <TableChannel
                :schema="data"
                :state="state"
                :change="change"
                @undo="reopen"
                @read-again="readAgain"
            />
        </template>
    </TablesFrame>
    <TableActions
        :schema="schema"
        :read="read"
        :unsaved="state.dirty.value ? (state.draft.value?.name ?? '') : ''"
        @renamed="renamed"
        @dropped="dropped"
    />
</template>
