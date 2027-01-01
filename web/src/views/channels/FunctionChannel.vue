<script setup lang="ts">
import { computed } from 'vue'
import type { Schema } from '@/api/schema'
import { accessOfFunction } from '@/components/access'
import AlertMessage from '@/components/AlertMessage.vue'
import BackButton from '@/components/BackButton.vue'
import ChangeAlert from '@/components/ChangeAlert.vue'
import DetailSection from '@/components/DetailSection.vue'
import DetailHeader from '@/components/DetailHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import ReviewDialog from '@/components/ReviewDialog.vue'
import { t } from '@/i18n/text'
import ChannelAddress from './ChannelAddress.vue'
import { functionCall } from './examples'
import { accessOf, lacksRole } from './functionAccess'
import FunctionCaller from './FunctionCaller.vue'
import FunctionRoles from './FunctionRoles.vue'
import StatusPanel from './StatusPanel.vue'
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

const access = computed(() =>
    draft.value ? accessOfFunction(accessOf(draft.value.caller, draft.value.roles)) : 'closed'
)

const functionInfo = computed(() =>
    draft.value ? props.schema.functions[draft.value.name] : undefined
)

const call = computed(() => {
    const saved = functionInfo.value
    if (!saved?.method || !saved.path || saved.missing) return null
    return functionCall(window.location.origin, saved.method, saved.path)
})
</script>

<template>
    <div v-if="draft" class="flex flex-col gap-4">
        <DetailHeader
            :title="draft.name"
            ident
            editable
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
        <p v-if="functionInfo?.description" class="text-sm whitespace-pre-wrap wrap-anywhere">
            {{ functionInfo.description }}
        </p>
        <AlertMessage v-if="draft.missing" type="warning" :message="t('channels.missingHint')" />
        <ChangeAlert :failure="failure" :problems="placed.other" @read-again="emit('readAgain')" />
        <AlertMessage v-if="lacksRole(draft)" type="warning" :message="t('channels.roleNeeded')" />
        <StatusPanel :access="access">
            <fieldset class="contents" :disabled="busy">
                <FunctionCaller v-model="draft.caller" :missing="draft.missing" />
            </fieldset>
        </StatusPanel>
        <fieldset
            v-if="draft.caller === 'roles'"
            class="min-w-0 border-t border-(--rule) pt-4"
            :disabled="busy || draft.missing"
        >
            <FunctionRoles
                :key="draft.name"
                v-model="draft.roles"
                :schema="schema"
                :name="draft.name"
                :problems="placed.roles"
            />
        </fieldset>
        <DetailSection v-if="call" :title="t('channels.address')">
            <ChannelAddress :call="call" />
        </DetailSection>
        <ReviewDialog
            :is-open="review !== null"
            :drop="false"
            :lost="review?.lost ?? {}"
            :hidden="[]"
            :withdrawn="review?.withdrawn ?? []"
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
    >
        <BackButton />
    </EmptyState>
</template>
