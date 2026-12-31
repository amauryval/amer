<script setup lang="ts" generic="T">
import { RotateCw } from '@lucide/vue'
import { errorText, t } from '@/i18n/text'
import AlertMessage from './AlertMessage.vue'
import IconButton from './IconButton.vue'
import ListDetailLayout from './ListDetailLayout.vue'
import LoadFailure from './LoadFailure.vue'
import LoadingSpinner from './LoadingSpinner.vue'

// A page made of a list and what is chosen in it, once its data is read.
defineProps<{
    data: T | null
    errorCode: string | null
    hasSelection: boolean
    searchPlaceholder: string
    emptyDetailMessage: string
    // The page shows the `wide` slot over its whole width, in place of the list and its detail.
    wide?: boolean
}>()
const emit = defineEmits<{ close: []; retry: [] }>()

defineSlots<{
    create?: () => unknown
    list?: (props: { data: T }) => unknown
    foot?: () => unknown
    detail?: (props: { data: T }) => unknown
    wide?: (props: { data: T }) => unknown
}>()

const query = defineModel<string>('query', { required: true })
</script>

<template>
    <div class="flex h-full min-h-0 flex-col gap-3 px-3 py-4 sm:px-6">
        <template v-if="data">
            <AlertMessage v-if="errorCode" type="warning" :message="errorText(errorCode)">
                <IconButton
                    tone="plain"
                    named
                    :icon="RotateCw"
                    :label="t('common.retry')"
                    @click="emit('retry')"
                />
            </AlertMessage>
            <div v-if="wide" class="flex min-h-0 flex-1 flex-col">
                <slot name="wide" :data="data" />
            </div>
            <ListDetailLayout
                v-else
                v-model:query="query"
                class="flex-1"
                :has-selection="hasSelection"
                :search-placeholder="searchPlaceholder"
                :empty-detail-message="emptyDetailMessage"
                @close="emit('close')"
            >
                <template #create><slot name="create" /></template>
                <template #list><slot name="list" :data="data" /></template>
                <template #foot><slot name="foot" /></template>
                <template #detail><slot name="detail" :data="data" /></template>
            </ListDetailLayout>
        </template>
        <LoadFailure v-else-if="errorCode" :code="errorCode" @retry="emit('retry')" />
        <LoadingSpinner v-else :message="t('common.loading')" />
    </div>
</template>
