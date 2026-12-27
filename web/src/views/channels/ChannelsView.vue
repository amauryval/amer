<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AlertMessage from '@/components/AlertMessage.vue'
import { useSchema } from '@/components/composables/useSchema'
import { useUnsavedGuard } from '@/components/composables/useUnsavedGuard'
import SchemaFrame from '@/components/SchemaFrame.vue'
import TableList from '@/components/TableList.vue'
import { t } from '@/i18n/text'
import FunctionChannel from './FunctionChannel.vue'
import FunctionList from './FunctionList.vue'
import TableChannel from './TableChannel.vue'
import { useFunctionChange, useTableChannelChange } from './useChannelChanges'
import { useFunctionChannel, useTableChannel } from './useChannelDrafts'

const route = useRoute()
const router = useRouter()
const { schema, errorCode, read } = useSchema()
const tableState = useTableChannel(() => schema.value)
const functionState = useFunctionChannel(() => schema.value)

const query = ref('')
const param = (value: unknown) => (typeof value === 'string' ? value : '')
const table = computed(() => param(route.params.table))
const functionName = computed(() => param(route.params.name))

const reopen = () => {
    tableState.open(table.value)
    functionState.open(functionName.value)
}

useUnsavedGuard(computed(() => tableState.dirty.value || functionState.dirty.value))

watch([table, functionName], reopen)
watch(schema, (now, before) => {
    if (now && !before) reopen()
})

const readAgain = async () => {
    await read()
    reopen()
}

const showTable = async (name: string) => tableState.open(name)

const showFunction = async (name: string) => {
    functionState.open(name)
    // A function the program lacks leaves the list once closed.
    if (!schema.value?.functions[name]) await router.replace({ name: 'channels' })
}

const tableChange = useTableChannelChange({ state: tableState, read, reopen, show: showTable })
const functionChange = useFunctionChange({
    state: functionState,
    read,
    reopen,
    show: showFunction
})

const close = () => router.push({ name: 'channels' })

const selectTable = (name: string) =>
    router.push({ name: 'channel-table', params: { table: name } })

const selectFunction = (name: string) => router.push({ name: 'channel-function', params: { name } })
</script>

<template>
    <SchemaFrame
        v-model:query="query"
        :data="schema"
        :error-code="errorCode"
        :has-selection="table !== '' || functionName !== ''"
        :search-placeholder="t('channels.search')"
        :empty-detail-message="t('channels.selectOne')"
        @close="close"
        @retry="readAgain"
    >
        <template #notices="{ data }">
            <AlertMessage
                v-if="data.read_only"
                type="warning"
                :message="t(`schema.${data.read_only}`)"
            />
        </template>
        <template #list="{ data }">
            <TableList
                :schema="data"
                :query="query"
                :selected="table"
                :empty-message="t('channels.emptyTables')"
                @select="selectTable"
            />
            <FunctionList
                :functions="data.functions"
                :query="query"
                :selected="functionName"
                @select="selectFunction"
            />
        </template>
        <template #detail="{ data }">
            <TableChannel
                v-if="table !== ''"
                :schema="data"
                :state="tableState"
                :change="tableChange"
                @undo="reopen"
                @read-again="readAgain"
            />
            <FunctionChannel
                v-else
                :schema="data"
                :state="functionState"
                :change="functionChange"
                @undo="reopen"
                @read-again="readAgain"
            />
        </template>
    </SchemaFrame>
</template>
