<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useSchema } from '@/components/composables/useSchema'
import { useUnsavedGuard } from '@/components/composables/useUnsavedGuard'
import EmptyState from '@/components/EmptyState.vue'
import SchemaFrame from '@/components/SchemaFrame.vue'
import { t } from '@/i18n/text'
import FunctionChannel from './FunctionChannel.vue'
import FunctionList from './FunctionList.vue'
import { useFunctionChange } from './useChannelChanges'
import { useFunctionChannel } from './useChannelDrafts'

const route = useRoute()
const router = useRouter()
const { schema, errorCode, read } = useSchema()
const state = useFunctionChannel(() => schema.value)

const query = ref('')
const selected = computed(() => {
    const { name } = route.params
    return typeof name === 'string' ? name : ''
})
const none = computed(
    () =>
        !errorCode.value &&
        schema.value !== null &&
        Object.keys(schema.value.functions).length === 0
)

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

const show = async (name: string) => {
    state.open(name)
    // A function the program lacks leaves the list once closed.
    if (!schema.value?.functions[name]) await router.replace({ name: 'channels' })
}

const change = useFunctionChange({ state, read, reopen, show })

const close = () => router.push({ name: 'channels' })

const select = (name: string) => router.push({ name: 'channel-function', params: { name } })
</script>

<template>
    <div v-if="none" class="flex h-full items-center justify-center overflow-y-auto px-3 py-4">
        <EmptyState
            heading="h2"
            :title="t('channels.emptyTitle')"
            :message="t('channels.emptyMessage')"
        />
    </div>
    <SchemaFrame
        v-else
        v-model:query="query"
        :data="schema"
        :error-code="errorCode"
        :has-selection="selected !== ''"
        :search-placeholder="t('channels.search')"
        :empty-detail-message="t('channels.selectOne')"
        @close="close"
        @retry="readAgain"
    >
        <template #list="{ data }">
            <FunctionList
                :functions="data.functions"
                :query="query"
                :selected="selected"
                @select="select"
            />
        </template>
        <template #detail="{ data }">
            <FunctionChannel
                :schema="data"
                :state="state"
                :change="change"
                @undo="reopen"
                @read-again="readAgain"
            />
        </template>
    </SchemaFrame>
</template>
