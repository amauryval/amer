<script setup lang="ts">
import { computed } from 'vue'
import { Table2 } from '@lucide/vue'
import type { Schema } from '@/api/schema'
import ChangeAlert from '@/components/ChangeAlert.vue'
import DetailHeader from '@/components/DetailHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import FormSwitch from '@/components/form/FormSwitch.vue'
import IconLink from '@/components/IconLink.vue'
import ReviewDialog from '@/components/ReviewDialog.vue'
import { t } from '@/i18n/text'
import ChannelAddress from './ChannelAddress.vue'
import { publicChoices, sortableField } from './channelDraft'
import { tableCall } from './examples'
import PublicFields from './PublicFields.vue'
import PublicFilter from './PublicFilter.vue'
import RoleRights from './RoleRights.vue'
import type { useTableChannelChange } from './useChannelChanges'
import type { TableChannelState } from './useChannelDrafts'
import VisitorPreview from './VisitorPreview.vue'

const props = defineProps<{
    schema: Schema
    state: TableChannelState
    change: ReturnType<typeof useTableChannelChange>
}>()
const emit = defineEmits<{ undo: []; readAgain: [] }>()

const { draft, dirty, placed, failure } = props.state
const { review, busy, save, confirm, cancel } = props.change

const call = computed(() => {
    if (!draft.value?.table.api) return null
    const { name, table } = draft.value
    return tableCall(window.location.origin, name, sortableField(table))
})

// What the rules typed open, in words.
const sentences = computed(() => {
    if (!draft.value) return []
    const { api, publicRead, where, fields, roles } = draft.value
    if (!api) return [t('channels.apiOff')]
    if (!publicRead) {
        const served = Object.keys(roles).length > 0 ? 'channels.rolesOnly' : 'channels.adminOnly'
        return [t(served)]
    }
    return [
        ...(where.length === 0 ? [t('channels.everyRecord')] : []),
        ...(fields.length === 0 ? [t('channels.onlyId')] : [])
    ]
})
</script>

<template>
    <div v-if="draft" class="flex flex-col gap-4">
        <DetailHeader
            :title="draft.name"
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
                <IconLink
                    tone="open"
                    :icon="Table2"
                    :label="t('channels.table')"
                    :to="{ name: 'table', params: { table: draft.name } }"
                />
            </template>
        </DetailHeader>
        <ChangeAlert :failure="failure" :problems="placed.other" @read-again="emit('readAgain')" />
        <ChannelAddress v-if="call" :call="call" />
        <p v-else class="text-sm">{{ t('channels.notServed') }}</p>
        <fieldset class="contents" :disabled="busy">
            <FormSwitch v-model="draft.api" :label="t('channels.api')" />
            <FormSwitch v-model="draft.publicRead" :label="t('channels.publicRead')" />
            <p v-for="sentence in sentences" :key="sentence" class="text-sm" role="status">
                {{ sentence }}
            </p>
            <template v-if="draft.publicRead">
                <PublicFields
                    v-model="draft.fields"
                    :choices="publicChoices(draft.table)"
                    :problems="placed.fields"
                />
                <PublicFilter v-model="draft.where" :table="draft.table" :problems="placed.where" />
            </template>
        </fieldset>
        <VisitorPreview v-if="draft.publicRead" :state="state" />
        <fieldset class="contents" :disabled="busy">
            <RoleRights
                :key="draft.name"
                v-model="draft.roles"
                :schema="schema"
                :problems="placed.roles"
                :served="draft.api"
            />
            <FormSwitch v-model="draft.realtime" :label="t('channels.realtime')" />
            <p class="text-sm text-base-content/65">{{ t('channels.realtimeHint') }}</p>
            <p v-if="!draft.api" class="text-sm" role="status">{{ t('channels.noEffect') }}</p>
        </fieldset>
        <ReviewDialog
            :is-open="review !== null"
            :drop="false"
            :lost="review?.lost ?? {}"
            :hidden="review?.hidden ?? []"
            :revoked="review?.revoked ?? []"
            :name="review?.name ?? ''"
            :busy="busy"
            @confirm="confirm"
            @cancel="cancel"
        />
    </div>
    <EmptyState v-else :title="t('tables.missingTitle')" :message="t('tables.missingMessage')" />
</template>
