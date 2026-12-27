<script setup lang="ts">
import { computed } from 'vue'
import type { Schema } from '@/api/schema'
import AlertMessage from '@/components/AlertMessage.vue'
import ChangeAlert from '@/components/ChangeAlert.vue'
import DetailHeader from '@/components/DetailHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import FormSwitch from '@/components/form/FormSwitch.vue'
import ReviewDialog from '@/components/ReviewDialog.vue'
import { t } from '@/i18n/text'
import ChannelAddress from './ChannelAddress.vue'
import { functionCall } from './examples'
import type { useFunctionChange } from './useChannelChanges'
import type { FunctionChannelState } from './useChannelDrafts'

const props = defineProps<{
    schema: Schema
    state: FunctionChannelState
    change: ReturnType<typeof useFunctionChange>
}>()
const emit = defineEmits<{ undo: []; readAgain: [] }>()

const { draft, dirty, placed, failure } = props.state
const { review, busy, save, confirm, cancel } = props.change

const editable = computed(() => !props.schema.read_only)

const call = computed(() => {
    const saved = draft.value ? props.schema.functions[draft.value.name] : undefined
    if (!draft.value || !saved?.public || saved.missing) return null
    return functionCall(window.location.origin, draft.value.name)
})

// A function the program lacks is only closed.
const locked = computed(
    () => busy.value || !editable.value || (!!draft.value?.missing && !draft.value.public)
)
</script>

<template>
    <div v-if="draft" class="flex flex-col gap-4">
        <DetailHeader
            :title="draft.name"
            :editable="editable"
            :removable="false"
            :dirty="dirty"
            :saving="busy"
            @save="save"
            @undo="emit('undo')"
        >
            <template #badges>
                <span v-if="dirty" class="badge badge-sm badge-warning">{{
                    t('schema.dirty')
                }}</span>
            </template>
        </DetailHeader>
        <AlertMessage v-if="draft.missing" type="warning" :message="t('channels.missingHint')" />
        <ChangeAlert :failure="failure" :problems="placed" @read-again="emit('readAgain')" />
        <ChannelAddress v-if="call" :call="call" />
        <p v-else class="text-sm">{{ t('channels.notServed') }}</p>
        <FormSwitch
            v-model="draft.public"
            :label="t('channels.publicFunction')"
            :disabled="locked"
        />
        <ReviewDialog
            :is-open="review !== null"
            :drop="false"
            :sql="review?.sql ?? ''"
            :lost="review?.lost ?? {}"
            :hidden="review?.hidden ?? []"
            :name="review?.name ?? ''"
            :busy="busy"
            @confirm="confirm"
            @cancel="cancel"
        />
    </div>
    <EmptyState
        v-else
        :title="t('channels.missingFunctionTitle')"
        :message="t('channels.missingFunctionMessage')"
    />
</template>
